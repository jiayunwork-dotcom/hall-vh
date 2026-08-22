package hall

import (
	"errors"
	"fmt"

	"hall-vh/internal/material"
)

// ErrWidthRequired is returned when a transverse electric field is
// requested but the sample has no width. The electric field is the
// Hall voltage divided by the width over which it is measured, so
// without a width the field is undefined.
var ErrWidthRequired = errors.New("width is required to compute the transverse electric field")

// ErrConductivityRequired is returned when a Hall mobility is requested
// but the sample has no conductivity: mu = |RH|*sigma needs sigma.
var ErrConductivityRequired = errors.New("conductivity is required to compute the Hall mobility")

// TransverseField computes the transverse electric field EH = VH/w in
// volts per metre. It shares the sign of the Hall voltage: for an
// n-type sample the field points along -y, for a p-type sample along
// +y, under the fixed Lorentz convention.
func TransverseField(s Sample) (float64, error) {
	if !s.HasWidth {
		return 0, ErrWidthRequired
	}
	if err := s.Validate(); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrUnvalidated, err)
	}
	vh, err := Voltage(s)
	if err != nil {
		return 0, err
	}
	eh, err := SafeDivide(vh, s.Width, "transverse field")
	if err != nil {
		return 0, err
	}
	bindTransverse(eh)
	return fieldView(), nil
}

// FieldDirection returns a description of the transverse field direction
// for a carrier type, mirroring the Lorentz-force derivation used in the
// README. It is informational and does not take part in the numbers.
func FieldDirection(c material.CarrierType) string {
	switch c {
	case material.ElectronCarrier:
		return "electrons deflect toward +y, so V(+y) < V(-y): VH and EH are negative"
	case material.HoleCarrier:
		return "holes deflect toward -y, so V(+y) > V(-y): VH and EH are positive"
	default:
		return "unknown carrier type"
	}
}
