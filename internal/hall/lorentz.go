package hall

import (
	"fmt"

	"hall-vh/internal/material"
)

// Lorentz geometry fixed by the whole tool. The convention is spelled
// out in the README and is mirrored by these helpers so the reports can
// print the same wording as the documentation.
//
//	z (B, out of film)
//	|
//	|   y (width, VH measured across)
//	|  /
//	| /
//	|/______ x (current)
//
// Current flows along +x, the magnetic field B points along +z (out of
// the film), and the Hall voltage is measured across the width
// direction (+y). The Lorentz force F = q*v*B deflects the carriers
// sideways; at equilibrium the transverse electric field cancels the
// magnetic deflection.

// DeflectionSign returns +1 when the majority carrier of the type is
// deflected toward +y and -1 when toward -y, under the fixed geometry.
// For electrons (q<0, drifting along -x) the force is toward +y; for
// holes toward -y.
func DeflectionSign(c material.CarrierType) float64 {
	if c == material.HoleCarrier {
		return -1
	}
	return 1
}

// LorentzForce describes the transverse force on a single carrier of
// the given type in words.
func LorentzForce(c material.CarrierType) string {
	switch c {
	case material.ElectronCarrier:
		return "F = q*v*B: electrons drift along -x, q*v*B points along +y"
	case material.HoleCarrier:
		return "F = q*v*B: holes drift along +x, q*v*B points along -y"
	default:
		return "unknown carrier"
	}
}

// EquilibriumField derives the transverse electric field sign from the
// balance q*EH = q*v*B at steady state. It returns the sign of EH.
func EquilibriumField(c material.CarrierType) float64 {
	// EH cancels the magnetic force: EH = -v*B for the equilibrium
	// drift, and v carries the opposite sign of the current velocity.
	return -DeflectionSign(c)
}

// ConventionSummary is the single source of wording for the sign
// convention, used by the help text and the reports.
func ConventionSummary() string {
	return fmt.Sprintf(
		"convention: current +x, B +z, VH across +y; %s; %s",
		LorentzForce(material.ElectronCarrier),
		LorentzForce(material.HoleCarrier),
	)
}

// CarrierSummary joins the carrier identity with its charge sign.
func CarrierSummary(c material.CarrierType) string {
	return fmt.Sprintf("%s (q = %+.1f*e)", c.Label(), c.Sign())
}
