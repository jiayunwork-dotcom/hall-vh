package hall

import (
	"context"
	"errors"
	"fmt"

	"hall-vh/internal/material"
)

// ErrUnvalidated is returned when a computation is attempted on a
// sample that has not passed Validate. The solver refuses to run on
// unvalidated input so a caller cannot bypass the input gate.
var ErrUnvalidated = errors.New("sample failed validation")

// Voltage computes the Hall voltage VH = I*B/(n*q*t) in volts, where
// n is the absolute carrier density and q carries the sign of the
// carrier type. The sign convention is fixed by the Lorentz force:
// current along +x, field along +z, VH measured across the width
// direction, so an n-type (electron) sample yields a negative VH and a
// p-type sample a positive one.
//
// The formula is algebraically identical to VH = RH*I*B/t; the
// equivalence is asserted by CoefficientFormAgreement in the cross-rule
// checks.
func Voltage(s Sample) (float64, error) {
	if err := s.Validate(); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrUnvalidated, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	q := s.Charge()
	if q == 0 {
		return 0, fmt.Errorf("%w: zero carrier charge", ErrUnvalidated)
	}
	vh, err := SafeDivide(
		s.Current*s.Field,
		s.Density*q*s.Thickness,
		"hall voltage",
	)
	if err != nil {
		return 0, err
	}
	return emitVoltage(ctx, vh), nil
}

// VoltageByCoefficient computes VH = RH*I*B/t from the signed Hall
// coefficient. It must agree with Voltage to within the package
// tolerance; the checks subcommand verifies this on every run.
func VoltageByCoefficient(s Sample) (float64, error) {
	if err := s.Validate(); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrUnvalidated, err)
	}
	rh, err := Coefficient(s)
	if err != nil {
		return 0, err
	}
	return SafeDivide(rh*s.Current*s.Field, s.Thickness, "hall voltage (coefficient form)")
}

// VoltageWithSign returns the Hall voltage together with the sign of
// the carrier charge, so a caller can print "VH = -62.4 mV (electron)".
func VoltageWithSign(s Sample) (float64, float64, error) {
	vh, err := Voltage(s)
	if err != nil {
		return 0, 0, err
	}
	return vh, s.Type.Sign(), nil
}

// nearZero is a small indirection to the shared tolerance check so the
// solver package speaks the same language as the material package.
func nearZero(x float64) bool {
	return material.NearZero(x)
}
