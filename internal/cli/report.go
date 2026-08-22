package cli

import (
	"fmt"
	"strings"

	"hall-vh/internal/hall"
	"hall-vh/internal/material"
)

// RenderVoltage writes the main report of the voltage subcommand: the
// carrier identity, the Hall voltage and the Hall coefficient. Every
// number comes from the solver, never from the input file.
func RenderVoltage(lf loadedFile, vh, rh float64) string {
	s := lf.Sample
	rows := []kvRow{
		{"sample", displayName(lf)},
	}
	if lf.Material != "" {
		rows = append(rows, kvRow{"material", lf.Material})
	}
	rows = append(rows,
		kvRow{"carrier type", hall.CarrierSummary(s.Type)},
		kvRow{"density", material.FormatDensity(s.Density)},
		kvRow{"current I", material.FormatSI(s.Current, "A")},
		kvRow{"field B", material.FormatSI(s.Field, "T")},
		kvRow{"thickness t", material.FormatSI(s.Thickness, "m")},
		kvRow{"Hall voltage VH", material.FormatSI(vh, "V")},
		kvRow{"Hall coefficient RH", material.FormatScientific(rh) + " m^3/C"},
	)
	var b strings.Builder
	b.WriteString(headerLines(rows))
	b.WriteString(hall.ConventionSummary() + "\n")
	b.WriteString(noteLines(sampleNotes(lf)))
	return b.String()
}

// RenderField writes the report of the field subcommand.
func RenderField(lf loadedFile, ef float64) string {
	s := lf.Sample
	rows := []kvRow{
		{"sample", displayName(lf)},
		{"carrier type", hall.CarrierSummary(s.Type)},
		{"transverse electric field EH", material.FormatSI(ef, "V/m")},
		{"derivation", fmt.Sprintf("EH = VH/w with w = %s", material.FormatSI(s.Width, "m"))},
	}
	var b strings.Builder
	b.WriteString(headerLines(rows))
	b.WriteString(hall.FieldDirection(s.Type) + "\n")
	return b.String()
}

// RenderMobility writes the report of the mobility subcommand, showing
// the thin-film path mu = |RH|*sigma explicitly.
func RenderMobility(lf loadedFile, rep hall.MobilityReport) string {
	rows := []kvRow{
		{"sample", displayName(lf)},
		{"carrier type", hall.CarrierSummary(lf.Sample.Type)},
		{"Hall mobility mu", material.FormatSI(rep.Mobility, "m^2/(V*s)")},
		{"path", fmt.Sprintf("mu = |RH| * sigma = %s * %s",
			material.FormatScientific(rep.AbsRH), material.FormatScientific(rep.Conductivity))},
	}
	return headerLines(rows)
}

// RenderChecks writes the outcome of every cross-rule check, one rule
// per line, and a final tally.
func RenderChecks(lf loadedFile, rep hall.VerifyReport) string {
	var b strings.Builder
	b.WriteString(headerLines([]kvRow{
		{"sample", displayName(lf)},
		{"base Hall voltage VH", material.FormatScientific(rep.BaseVoltage) + " V"},
	}))
	for _, res := range rep.Results {
		mark := "OK "
		if !res.Passed {
			mark = "FAIL"
		}
		fmt.Fprintf(&b, "  %s  %-18s %s\n", mark, res.Name, res.Detail)
	}
	fmt.Fprintf(&b, "result: %d/%d cross-rule checks passed\n", rep.Passed(), len(rep.Results))
	return b.String()
}

// displayName returns the sample name, falling back to the material and
// then to a placeholder when neither is present.
func displayName(lf loadedFile) string {
	if lf.Name != "" {
		return lf.Name
	}
	if lf.Material != "" {
		return lf.Material
	}
	return "(unnamed sample)"
}
