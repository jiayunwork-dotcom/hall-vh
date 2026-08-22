// Package material defines the carrier model shared by the Hall effect
// solver: the two carrier types (electrons and holes), the sign of the
// elementary charge for each type, and the validation and scaling rules
// for carrier densities and conductivities.
package material

import "fmt"

// CarrierType is the majority carrier of a thin-film sample. "n" means
// electrons (negative charge), "p" means holes (positive charge). The
// string form is what the sample JSON uses.
type CarrierType string

const (
	// ElectronCarrier is the n-type carrier: negative charge.
	ElectronCarrier CarrierType = "n"
	// HoleCarrier is the p-type carrier: positive charge.
	HoleCarrier CarrierType = "p"
)

// Sign returns +1 for holes and -1 for electrons. This is the relative
// charge sign that enters VH = I*B/(n*q*t): only the sign of q is taken
// from the carrier type, the absolute value is the elementary charge.
func (c CarrierType) Sign() float64 {
	if c == HoleCarrier {
		return 1
	}
	return -1
}

// Valid reports whether c is one of the two supported carrier types.
func (c CarrierType) Valid() bool {
	return c == ElectronCarrier || c == HoleCarrier
}

// Label returns a human readable name for the carrier used in reports.
func (c CarrierType) Label() string {
	switch c {
	case ElectronCarrier:
		return "electron (n-type)"
	case HoleCarrier:
		return "hole (p-type)"
	default:
		return "unknown carrier"
	}
}

// ShortName returns the one-letter type, lower case, as written in the
// sample file. An invalid type yields the empty string.
func (c CarrierType) ShortName() string {
	if !c.Valid() {
		return ""
	}
	return string(c)
}

// Opposite returns the complementary carrier type: electrons for holes
// and holes for electrons. The result is only meaningful for valid
// types.
func (c CarrierType) Opposite() CarrierType {
	if c == ElectronCarrier {
		return HoleCarrier
	}
	return ElectronCarrier
}

// ParseCarrierType turns the raw string from a sample file into a
// CarrierType. Only "n" and "p" (case insensitive) are accepted; any
// other string is an error so a typo like "N-type" or "electron" is
// caught instead of silently falling back to a default.
func ParseCarrierType(s string) (CarrierType, error) {
	switch s {
	case "n", "N":
		return ElectronCarrier, nil
	case "p", "P":
		return HoleCarrier, nil
	default:
		return "", fmt.Errorf("invalid carrier type %q: must be \"n\" or \"p\"", s)
	}
}

// ChargeProduct is the signed product q*n that appears in the Hall
// coefficient RH = 1/(q*n). n is the absolute density, so the sign of
// the product comes entirely from the carrier type.
func ChargeProduct(c CarrierType, n float64) float64 {
	return c.Sign() * ElementaryCharge * n
}
