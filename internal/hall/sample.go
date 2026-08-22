// Package hall implements the Hall effect solver: given a thin-film
// sample (current, perpendicular field, thickness, carrier density or
// Hall coefficient, carrier type), it computes the Hall voltage
// VH = I*B/(n*q*t), the Hall coefficient RH = 1/(q*n), the transverse
// electric field VH/w when a width is supplied, and the Hall mobility
// |RH|*sigma when a conductivity is supplied. The cross-rule checks
// (doubled current, reversed field, doubled thickness, flipped carrier,
// zero field) are also implemented here.
package hall

import (
	"fmt"

	"hall-vh/internal/material"
)

// Sample is a validated thin-film sample ready for the solver. Every
// numeric field is SI; Density is the absolute carrier density, and the
// signed charge is reconstructed from the carrier type.
type Sample struct {
	Name         string
	Material     string
	Current      float64 // I, A, along +x
	Field        float64 // B, T, along +z (perpendicular to the film)
	Thickness    float64 // t, m, film thickness
	Density      float64 // n, m^-3, absolute carrier density
	Type         material.CarrierType
	Width        float64 // w, m, sample width; 0 means not supplied
	HasWidth     bool
	Conductivity float64 // sigma, S/m; 0 means not supplied
	HasCond      bool
	HasRH        bool // the sample supplied a Hall coefficient directly
	RHSource     float64
}

// Validate runs the structural validation of a sample: every field that
// must be present is finite and every strictly positive quantity is
// actually positive. It returns a descriptive error naming the field so
// the CLI can print "sample.json: field: ..." on stderr.
func (s Sample) Validate() error {
	if err := material.ValidateCurrent(s.Current); err != nil {
		return fmt.Errorf("%s: %v", material.FieldCurrent, err)
	}
	if err := material.ValidateField(s.Field); err != nil {
		return fmt.Errorf("%s: %v", material.FieldField, err)
	}
	if err := material.ValidateThickness(s.Thickness); err != nil {
		return fmt.Errorf("%s: %v", material.FieldThickness, err)
	}
	if err := material.ValidateDensity(s.Density); err != nil {
		return fmt.Errorf("%s: %v", material.FieldDensity, err)
	}
	if !s.Type.Valid() {
		return fmt.Errorf("%s: invalid carrier type %q", material.FieldType, s.Type)
	}
	if s.HasWidth {
		if err := material.ValidateWidth(s.Width); err != nil {
			return fmt.Errorf("%s: %v", material.FieldWidth, err)
		}
	}
	if s.HasCond {
		if err := material.ValidateConductivity(s.Conductivity); err != nil {
			return fmt.Errorf("%s: %v", material.FieldConductivity, err)
		}
	}
	if s.HasRH {
		if err := material.ValidateCoefficient(s.RHSource); err != nil {
			return fmt.Errorf("%s: %v", material.FieldCoefficient, err)
		}
		if !material.SignAgrees(s.RHSource, s.Type) {
			return fmt.Errorf("%s: sign of %v does not match carrier type %q",
				material.FieldCoefficient, s.RHSource, s.Type)
		}
		if !material.DensitiesConsistent(s.Density, s.RHSource, s.Type) {
			return fmt.Errorf("%s: %s", material.FieldCoefficient, material.ErrInconsistentCoefficient)
		}
	}
	return nil
}

// Charge returns the signed carrier charge q = sign(type)*e.
func (s Sample) Charge() float64 {
	return s.Type.Sign() * material.ElementaryCharge
}

// ChargedDensity returns the signed product q*n used by RH = 1/(q*n).
func (s Sample) ChargedDensity() float64 {
	return material.ChargeProduct(s.Type, s.Density)
}

// CopyWith returns a new sample identical to s except for the fields
// set by the arguments. A -1 sentinel for the density keeps the
// original density. This is the transformation helper used by the
// cross-rule checks.
func (s Sample) CopyWith(i, b, t, n float64, c material.CarrierType) Sample {
	out := s
	if i != -1 {
		out.Current = i
	}
	if b != -1 {
		out.Field = b
	}
	if t != -1 {
		out.Thickness = t
	}
	if n != -1 {
		out.Density = n
	}
	if c != "" {
		out.Type = c
	}
	return out
}
