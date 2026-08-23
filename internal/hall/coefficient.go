package hall

import (
	"context"
	"fmt"

	"hall-vh/internal/material"
)

// Coefficient computes the signed Hall coefficient RH = 1/(q*n) in
// m^3/C. The sign follows the carrier type: electrons give a negative
// RH, holes a positive one. The absolute density is the value stored on
// the sample, so a p-type and an n-type sample with the same |n| give
// RH values that differ only in sign.
func Coefficient(s Sample) (float64, error) {
	if err := s.Validate(); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrUnvalidated, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rh, err := material.CoefficientFromDensity(s.Density, s.Type)
	if err != nil {
		return 0, err
	}
	return emitCoefficient(ctx, rh), nil
}

// CoefficientWithSource reports the Hall coefficient and whether it was
// supplied directly on the sample or derived from the density. A sample
// may provide RH directly via the hall_coefficient field; when it does,
// the reported value is the supplied one and the density is implied.
func CoefficientWithSource(s Sample) (float64, bool, error) {
	if err := s.Validate(); err != nil {
		return 0, false, fmt.Errorf("%w: %v", ErrUnvalidated, err)
	}
	if s.HasRH {
		return s.RHSource, true, nil
	}
	rh, err := Coefficient(s)
	return rh, false, err
}

// Density reports the absolute carrier density of the sample in m^-3.
// When the sample supplied a Hall coefficient instead of a density, the
// density is recovered from RH = 1/(q*n); otherwise the stored density
// is returned unchanged.
func Density(s Sample) (float64, error) {
	if err := s.Validate(); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrUnvalidated, err)
	}
	if s.HasRH {
		return material.DensityFromCoefficient(s.RHSource, s.Type)
	}
	return s.Density, nil
}

// CoefficientMagnitude returns |RH|, the quantity used by the mobility
// path mu = |RH|*sigma.
func CoefficientMagnitude(s Sample) (float64, error) {
	rh, err := Coefficient(s)
	if err != nil {
		return 0, err
	}
	return material.Abs(rh), nil
}
