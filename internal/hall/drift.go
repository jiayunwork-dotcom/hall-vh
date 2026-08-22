package hall

import (
	"fmt"

	"hall-vh/internal/material"
)

// DriftReport bundles the current density and the drift speed of the
// majority carriers. The drift speed is the physical input to the
// Lorentz balance EH = vd*B used as a cross check for the transverse
// field.
type DriftReport struct {
	CurrentDensity float64 // J = I/(w*t), A/m^2
	DriftVelocity  float64 // vd = J/(n*e), m/s
	HasWidth       bool
}

// CurrentDensity computes the longitudinal current density J = I/(w*t)
// in A/m^2. The width is part of the cross-section, so a sample without
// a width cannot give a current density.
func CurrentDensity(s Sample) (float64, error) {
	if !s.HasWidth {
		return 0, ErrWidthRequired
	}
	if err := s.Validate(); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrUnvalidated, err)
	}
	return SafeDivide(s.Current, s.Width*s.Thickness, "current density")
}

// DriftVelocity computes the drift speed of the majority carriers
// vd = J/(n*e) in m/s. The elementary charge is used in magnitude: the
// direction of the drift is implied by the carrier type and the current
// direction.
func DriftVelocity(s Sample) (float64, error) {
	j, err := CurrentDensity(s)
	if err != nil {
		return 0, err
	}
	return SafeDivide(j, s.Density*material.ElementaryCharge, "drift velocity")
}

// DriftWithParts computes the current density and the drift speed and
// returns them together for the reports.
func DriftWithParts(s Sample) (DriftReport, error) {
	j, err := CurrentDensity(s)
	if err != nil {
		return DriftReport{}, err
	}
	vd, err := DriftVelocity(s)
	if err != nil {
		return DriftReport{}, err
	}
	return DriftReport{
		CurrentDensity: j,
		DriftVelocity:  vd,
		HasWidth:       true,
	}, nil
}

// LorentzFieldMagnitude computes the magnitude of the transverse field
// from the Lorentz balance: at steady state the magnetic deflection is
// cancelled by the electric field, so |EH| = vd*|B|.
func LorentzFieldMagnitude(s Sample) (float64, error) {
	vd, err := DriftVelocity(s)
	if err != nil {
		return 0, err
	}
	return material.Abs(vd * s.Field), nil
}
