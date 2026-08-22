package hall

import (
	"fmt"

	"hall-vh/internal/material"
)

// FieldComparison compares the two independent ways to obtain the
// transverse electric field: dividing the Hall voltage by the width
// (EH = VH/w) and the Lorentz balance (|EH| = vd*|B|). Both need the
// sample width.
type FieldComparison struct {
	ByVoltage   float64 // EH = VH/w
	ByLorentz   float64 // magnitude vd*|B|
	Agree       bool
	RelativeDev float64
}

// CompareFieldPaths computes the transverse field by both paths and
// checks that they agree within the package tolerance. The Lorentz path
// is an idealisation (uniform drift, no scattering correction), so a
// small deviation is expected and reported rather than fatal.
func CompareFieldPaths(s Sample) (FieldComparison, error) {
	if !s.HasWidth {
		return FieldComparison{}, ErrWidthRequired
	}
	if err := s.Validate(); err != nil {
		return FieldComparison{}, fmt.Errorf("%w: %v", ErrUnvalidated, err)
	}
	byVoltage, err := TransverseField(s)
	if err != nil {
		return FieldComparison{}, err
	}
	byLorentz, err := LorentzFieldMagnitude(s)
	if err != nil {
		return FieldComparison{}, err
	}
	rel := relativeDeviation(material.Abs(byVoltage), byLorentz)
	return FieldComparison{
		ByVoltage:   byVoltage,
		ByLorentz:   byLorentz,
		Agree:       material.ApproximatelyEqual(material.Abs(byVoltage), byLorentz),
		RelativeDev: rel,
	}, nil
}

// relativeDeviation returns |a-b|/max(|a|,|b|), or 0 when both are
// zero.
func relativeDeviation(a, b float64) float64 {
	scale := material.Abs(a)
	if material.Abs(b) > scale {
		scale = material.Abs(b)
	}
	if scale == 0 {
		return 0
	}
	return material.Abs(a-b) / scale
}
