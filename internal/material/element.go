package material

// Physical constants used by the Hall effect model. Everything is
// expressed in SI base units so that VH = I*B/(n*q*t) works directly on
// the fields of a sample file without unit conversion.

const (
	// ElementaryCharge is the magnitude of the electron charge in
	// coulombs, taken from the SI definition of the ampere.
	ElementaryCharge = 1.602176634e-19

	// ZeroFieldAbsTol and ZeroFieldRelTol bound the comparisons used
	// when a cross-rule check compares two computed voltages. The
	// absolute tolerance covers the case where both values are near
	// zero (zero current or zero field), the relative tolerance covers
	// scaled values such as a doubled current.
	ZeroFieldAbsTol = 1e-12
	ZeroFieldRelTol = 1e-9
)

// Abs returns the absolute value of x.
func Abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// NearZero reports whether x is indistinguishable from zero for the
// purpose of the Hall cross rules, using the package tolerances.
func NearZero(x float64) bool {
	return Abs(x) <= ZeroFieldAbsTol
}

// ApproximatelyEqual reports whether a and b agree within the relative
// and absolute tolerances used by the cross-rule checks. It is
// deliberately symmetric: the comparison does not care which value is
// the reference.
func ApproximatelyEqual(a, b float64) bool {
	diff := Abs(a - b)
	if diff <= ZeroFieldAbsTol {
		return true
	}
	scale := Abs(a)
	if Abs(b) > scale {
		scale = Abs(b)
	}
	return diff <= ZeroFieldRelTol*scale
}
