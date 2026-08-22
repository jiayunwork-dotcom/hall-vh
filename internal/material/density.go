package material

import (
	"errors"
	"math"
)

// Density conversions between SI (m^-3) and the semiconductor habit of
// expressing carrier concentrations in cm^-3. One cubic metre holds 1e6
// cubic centimetres.

const cm3PerM3 = 1e6

// DensityToCM3 converts a density in m^-3 to cm^-3.
func DensityToCM3(n float64) float64 {
	return n / cm3PerM3
}

// DensityFromCM3 converts a density in cm^-3 to m^-3.
func DensityFromCM3(n float64) float64 {
	return n * cm3PerM3
}

// DensityFromCoefficient recovers the absolute carrier density from a
// signed Hall coefficient and a carrier type. Since RH = 1/(q*n), the
// absolute density is 1/(e*|RH|); the sign consistency between RH and
// the type is checked separately by the solver.
func DensityFromCoefficient(rh float64, c CarrierType) (float64, error) {
	if err := ValidateCoefficient(rh); err != nil {
		return 0, err
	}
	return 1 / (ElementaryCharge * Abs(rh)), nil
}

// CoefficientFromDensity builds the signed Hall coefficient from an
// absolute density and a carrier type: RH = 1/(q*n), where q carries
// the sign of the type.
func CoefficientFromDensity(n float64, c CarrierType) (float64, error) {
	if err := ValidateDensity(n); err != nil {
		return 0, err
	}
	return 1 / (c.Sign() * ElementaryCharge * n), nil
}

// SignAgrees reports whether a signed Hall coefficient is compatible
// with a carrier type: a negative RH is only produced by electrons, a
// positive RH only by holes. A sample that declares "n" but supplies a
// positive RH is internally inconsistent.
func SignAgrees(rh float64, c CarrierType) bool {
	if rh == 0 || !c.Valid() {
		return false
	}
	negative := rh < 0
	electron := c == ElectronCarrier
	return negative == electron
}

// ErrInconsistentCoefficient is returned when a sample provides both a
// density and a Hall coefficient that do not agree within tolerance.
var ErrInconsistentCoefficient = errors.New("density and hall_coefficient disagree")

// DensitiesConsistent reports whether the density implied by the Hall
// coefficient and the declared density are the same within the package
// relative tolerance.
func DensitiesConsistent(n, rh float64, c CarrierType) bool {
	implied, err := DensityFromCoefficient(rh, c)
	if err != nil {
		return false
	}
	return ApproximatelyEqual(n, implied)
}

// OrderOfMagnitude returns the power of ten of the absolute value of x,
// used by the plausibility diagnostics.
func OrderOfMagnitude(x float64) int {
	if x == 0 || math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}
	return int(math.Floor(math.Log10(Abs(x))))
}
