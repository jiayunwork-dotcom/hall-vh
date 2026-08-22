package hall

import (
	"fmt"
	"math"

	"hall-vh/internal/material"
)

// ZeroValueNotes inspects a sample and returns human readable notes for
// inputs that produce a trivially zero Hall voltage. A zero field or a
// zero current is legal physics, not an error: VH is exactly zero in
// both cases. The notes let a report say so explicitly instead of
// printing a bare zero.
func ZeroValueNotes(s Sample) []string {
	var notes []string
	if s.Field == 0 {
		notes = append(notes, "field B is zero: no transverse Lorentz force, VH = 0")
	}
	if s.Current == 0 {
		notes = append(notes, "current I is zero: no charge transport, VH = 0")
	}
	return notes
}

// ZeroVoltageExpected reports whether the sample is expected to give an
// exactly zero Hall voltage before any computation.
func ZeroVoltageExpected(s Sample) bool {
	return s.Field == 0 || s.Current == 0
}

// MagnitudeDiagnostics builds a short diagnostic string about the order
// of magnitude of the intermediate quantities. It is printed as an
// informational line, never as an error, and helps a user spot a sample
// with implausible combinations (e.g. a huge density with a huge
// voltage).
func MagnitudeDiagnostics(s Sample) string {
	vh, _ := Voltage(s)
	rh, _ := Coefficient(s)
	return fmt.Sprintf(
		"diagnostics: I=%.3g A, B=%.3g T, t=%.3g m, n=%.3g m^-3, VH=%.3g V, RH=%.3g m^3/C",
		s.Current, s.Field, s.Thickness, s.Density, vh, rh,
	)
}

// SafeDivide divides numerator by denominator and returns an error when
// the denominator is zero or the result overflows. The name parameter
// appears in the message so the failing quantity is identifiable.
func SafeDivide(numerator, denominator float64, name string) (float64, error) {
	if denominator == 0 {
		return 0, fmt.Errorf("%s divides by zero", name)
	}
	q := numerator / denominator
	if math.IsNaN(q) || math.IsInf(q, 0) {
		return 0, fmt.Errorf("%s overflows: %v / %v", name, numerator, denominator)
	}
	return q, nil
}

// NormalizedDensity returns the absolute density in m^-3, reporting it
// also in cm^-3 through the shared formatter. It exists so reports and
// diagnostics use exactly one way to present a density.
func NormalizedDensity(s Sample) string {
	return material.FormatDensity(s.Density)
}
