package material

import (
	"fmt"
	"math"
)

// Field name constants used to build uniform validation messages. They
// match the JSON keys of a sample file so an error can point the user
// at the offending entry.
const (
	FieldThickness    = "thickness"
	FieldDensity      = "density"
	FieldCoefficient  = "hall_coefficient"
	FieldCurrent      = "current"
	FieldField        = "field"
	FieldConductivity = "conductivity"
	FieldWidth        = "width"
	FieldType         = "type"
)

// IsFinite reports whether v is a real number. NaN and infinite values
// are rejected at the input boundary because they would silently poison
// every downstream quantity.
func IsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// ValidateThickness enforces t > 0. A zero or negative thickness makes
// the Hall voltage formula divide by a non-positive number and is
// rejected before any computation.
func ValidateThickness(t float64) error {
	if !IsFinite(t) {
		return fmt.Errorf("thickness must be a finite number, got %v", t)
	}
	if t <= 0 {
		return fmt.Errorf("thickness must be positive, got %v", t)
	}
	return nil
}

// ValidateDensity enforces n > 0. The carrier density is stored as an
// absolute value; the sign of the Hall voltage comes from the carrier
// type, never from a negative density.
func ValidateDensity(n float64) error {
	if !IsFinite(n) {
		return fmt.Errorf("density must be a finite number, got %v", n)
	}
	if n <= 0 {
		return fmt.Errorf("density must be positive, got %v", n)
	}
	return nil
}

// ValidateCoefficient enforces that a user supplied Hall coefficient is
// finite and non-zero. A zero RH would imply an infinite density.
func ValidateCoefficient(rh float64) error {
	if !IsFinite(rh) {
		return fmt.Errorf("hall_coefficient must be a finite number, got %v", rh)
	}
	if rh == 0 {
		return fmt.Errorf("hall_coefficient must be non-zero, got %v", rh)
	}
	return nil
}

// ValidateConductivity enforces sigma > 0 for the mobility path
// mu = |RH|*sigma.
func ValidateConductivity(sigma float64) error {
	if !IsFinite(sigma) {
		return fmt.Errorf("conductivity must be a finite number, got %v", sigma)
	}
	if sigma <= 0 {
		return fmt.Errorf("conductivity must be positive, got %v", sigma)
	}
	return nil
}

// ValidateWidth enforces w > 0. The width is only needed for the
// transverse electric field EH = VH/w.
func ValidateWidth(w float64) error {
	if !IsFinite(w) {
		return fmt.Errorf("width must be a finite number, got %v", w)
	}
	if w <= 0 {
		return fmt.Errorf("width must be positive, got %v", w)
	}
	return nil
}

// ValidateCurrent requires a finite current. Unlike thickness, the
// current may be zero or negative: reversing the current reverses the
// Hall voltage, and a zero current gives a zero Hall voltage.
func ValidateCurrent(i float64) error {
	if !IsFinite(i) {
		return fmt.Errorf("current must be a finite number, got %v", i)
	}
	return nil
}

// ValidateField requires a finite magnetic field. As with the current,
// the field may be zero or negative: B=0 gives VH=0 and a reversed
// field reverses the Hall voltage.
func ValidateField(b float64) error {
	if !IsFinite(b) {
		return fmt.Errorf("field must be a finite number, got %v", b)
	}
	return nil
}

// ValidateQuantityName returns the JSON key that owns a validation
// error, so callers can build "sample.json: field: ..." messages.
func ValidateQuantityName(field string) string {
	return field
}
