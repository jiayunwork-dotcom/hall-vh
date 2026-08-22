package cli

import (
	"fmt"

	"hall-vh/internal/hall"
)

// validateLoaded runs the final validation on a loaded file: the sample
// must pass the solver's gate, and the file-level identity (name,
// material) is copied onto the sample for the reports.
func validateLoaded(lf *loadedFile) error {
	if err := lf.Sample.Validate(); err != nil {
		return fmt.Errorf("%s: %v", sourceLabel(*lf), err)
	}
	if lf.Name != "" {
		lf.Sample.Name = lf.Name
	}
	lf.Sample.Material = lf.Material
	return nil
}

// sourceLabel picks a readable name for error messages: the sample name
// when present, otherwise the file path.
func sourceLabel(lf loadedFile) string {
	if lf.Name != "" {
		return lf.Name
	}
	if lf.Path != "" {
		return lf.Path
	}
	return "sample"
}

// sampleNotes collects the informational lines for a loaded sample: the
// zero-voltage notes plus the material plausibility warnings.
func sampleNotes(lf loadedFile) []string {
	var notes []string
	notes = append(notes, hall.ZeroValueNotes(lf.Sample)...)
	notes = append(notes, lf.Notes...)
	return notes
}
