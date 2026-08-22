package hall

import "fmt"

// Analysis bundles every derived quantity for a sample in one pass. The
// reports call Analyze once and pick the fields they need, so every
// number in a report is consistent with the same input.
type Analysis struct {
	Voltage  float64 // VH, V
	RH       float64 // m^3/C
	HasField bool
	Field    float64 // EH = VH/w, V/m
	HasDrift bool
	J        float64 // A/m^2
	VD       float64 // m/s
	HasMob   bool
	Mobility float64 // m^2/(V*s)
}

// Analyze computes all quantities that can be derived from the sample.
// Optional quantities (field, drift, mobility) are only produced when
// the sample carries the required extra input. A validation error is
// returned before anything is computed.
func Analyze(s Sample) (Analysis, error) {
	if err := s.Validate(); err != nil {
		return Analysis{}, fmt.Errorf("%w: %v", ErrUnvalidated, err)
	}
	a := Analysis{}
	vh, err := Voltage(s)
	if err != nil {
		return Analysis{}, err
	}
	a.Voltage = vh
	rh, err := Coefficient(s)
	if err != nil {
		return Analysis{}, err
	}
	a.RH = rh
	if s.HasWidth {
		ef, err := TransverseField(s)
		if err != nil {
			return Analysis{}, err
		}
		a.HasField = true
		a.Field = ef
		d, err := DriftWithParts(s)
		if err != nil {
			return Analysis{}, err
		}
		a.HasDrift = true
		a.J = d.CurrentDensity
		a.VD = d.DriftVelocity
	}
	if s.HasCond {
		mob, err := Mobility(s)
		if err != nil {
			return Analysis{}, err
		}
		a.HasMob = true
		a.Mobility = mob
	}
	return a, nil
}

// SummaryNote builds a one-line summary of the analysis, used by the
// checks command and the verbose reports.
func (a Analysis) SummaryNote(s Sample) string {
	parts := []string{
		fmt.Sprintf("VH=%.4g V", a.Voltage),
		fmt.Sprintf("RH=%.4g m^3/C", a.RH),
		fmt.Sprintf("type=%s", s.Type.ShortName()),
	}
	if a.HasField {
		parts = append(parts, fmt.Sprintf("EH=%.4g V/m", a.Field))
	}
	if a.HasDrift {
		parts = append(parts, fmt.Sprintf("vd=%.4g m/s", a.VD))
	}
	if a.HasMob {
		parts = append(parts, fmt.Sprintf("mu=%.4g m^2/(V*s)", a.Mobility))
	}
	return joinWith(", ", parts)
}

// joinWith is a tiny join helper for the summary line.
func joinWith(sep string, parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += sep
		}
		out += p
	}
	return out
}
