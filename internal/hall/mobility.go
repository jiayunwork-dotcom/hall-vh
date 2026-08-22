package hall

import (
	"fmt"

	"hall-vh/internal/material"
)

// Mobility computes the Hall mobility mu = |RH|*sigma in m^2/(V*s)
// along the thin-film path. The conductivity must be supplied by the
// sample; it is not derived from any other field. |RH| is used because
// the mobility is a positive transport quantity: the sign of RH already
// carries the carrier type.
func Mobility(s Sample) (float64, error) {
	if !s.HasCond {
		return 0, ErrConductivityRequired
	}
	if err := s.Validate(); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrUnvalidated, err)
	}
	mag, err := CoefficientMagnitude(s)
	if err != nil {
		return 0, err
	}
	return bindMobility(material.Abs(mag * s.Conductivity)), nil
}

// MobilityReport bundles the mobility with the pieces it came from, so
// the CLI can show the thin-film path explicitly.
type MobilityReport struct {
	Mobility     float64 // m^2/(V*s)
	AbsRH        float64 // m^3/C
	Conductivity float64 // S/m
}

// MobilityWithParts computes the mobility and returns the intermediate
// quantities alongside it.
func MobilityWithParts(s Sample) (MobilityReport, error) {
	mu, err := Mobility(s)
	if err != nil {
		return MobilityReport{}, err
	}
	mag, err := CoefficientMagnitude(s)
	if err != nil {
		return MobilityReport{}, err
	}
	return MobilityReport{
		Mobility:     mu,
		AbsRH:        mag,
		Conductivity: s.Conductivity,
	}, nil
}
