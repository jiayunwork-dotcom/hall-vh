package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"hall-vh/internal/hall"
	"hall-vh/internal/material"
)

// sampleFile is the wire form of a sample JSON file. Numeric fields are
// pointers so a missing field can be told apart from a zero value; the
// solver must know whether "field" was absent or literally zero because
// the two lead to different error messages.
type sampleFile struct {
	Name            string   `json:"name"`
	Material        string   `json:"material"`
	Current         *float64 `json:"current"`
	Field           *float64 `json:"field"`
	Thickness       *float64 `json:"thickness"`
	Density         *float64 `json:"density"`
	HallCoefficient *float64 `json:"hall_coefficient"`
	Width           *float64 `json:"width"`
	Conductivity    *float64 `json:"conductivity"`
	Type            string   `json:"type"`
}

// loadedFile is the result of decoding and mapping a sample file. The
// sample is fully populated (including a recovered density when the
// file supplied a Hall coefficient instead); Notes carries optional
// plausibility warnings; Path keeps the source file for error messages.
type loadedFile struct {
	Name     string
	Material string
	Path     string
	Sample   hall.Sample
	Notes    []string
}

// LoadSample reads a sample JSON file from disk and maps it onto a
// populated hall sample. Unknown fields are rejected so a typo like
// "thckness" is caught instead of silently ignored.
func LoadSample(path string) (loadedFile, error) {
	buf, err := openHallBuffer(path)
	if err != nil {
		return loadedFile{}, fmt.Errorf("cannot open %s: %v", path, err)
	}
	defer buf.Close()
	defer buf.Release()
	lf, err := parseSample(buf.File(), path)
	if err != nil {
		return lf, err
	}
	lf.Path = path
	return lf, nil
}

// parseSample decodes a sample file from a reader. It enforces a single
// JSON object and rejects unknown fields.
func parseSample(r io.Reader, path string) (loadedFile, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var raw sampleFile
	if err := dec.Decode(&raw); err != nil {
		return loadedFile{}, fmt.Errorf("%s: invalid JSON: %v", path, err)
	}
	if raw.Current == nil {
		return loadedFile{}, fmt.Errorf("%s: missing field \"current\"", path)
	}
	if raw.Field == nil {
		return loadedFile{}, fmt.Errorf("%s: missing field \"field\"", path)
	}
	if raw.Thickness == nil {
		return loadedFile{}, fmt.Errorf("%s: missing field \"thickness\"", path)
	}
	if raw.Density == nil && raw.HallCoefficient == nil {
		return loadedFile{}, fmt.Errorf("%s: missing either \"density\" or \"hall_coefficient\"", path)
	}
	carrier, err := material.ParseCarrierType(raw.Type)
	if err != nil {
		return loadedFile{}, fmt.Errorf("%s: %v", path, err)
	}
	s := hall.Sample{
		Current:   *raw.Current,
		Field:     *raw.Field,
		Thickness: *raw.Thickness,
		Type:      carrier,
	}
	if raw.HallCoefficient != nil {
		s.HasRH = true
		s.RHSource = *raw.HallCoefficient
		// Recover the absolute density from RH = 1/(q*n) so every
		// downstream solver sees a populated sample.
		n, err := material.DensityFromCoefficient(*raw.HallCoefficient, carrier)
		if err != nil {
			return loadedFile{}, fmt.Errorf("%s: hall_coefficient: %v", path, err)
		}
		s.Density = n
	}
	if raw.Density != nil {
		s.Density = *raw.Density
	}
	if raw.Width != nil {
		s.HasWidth = true
		s.Width = *raw.Width
	}
	if raw.Conductivity != nil {
		s.HasCond = true
		s.Conductivity = *raw.Conductivity
	}
	lf := loadedFile{Name: raw.Name, Material: raw.Material, Sample: s}
	if note := material.PlausibilityNote(raw.Material, carrier, s.Density); note != "" {
		lf.Notes = append(lf.Notes, note)
	}
	return lf, nil
}
