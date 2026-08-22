package cli

import (
	"fmt"
	"io"

	"hall-vh/internal/hall"
)

// RunVoltage executes the voltage subcommand: it reads a sample file,
// solves the Hall voltage and coefficient and writes the report.
func RunVoltage(out io.Writer, args []string) error {
	if len(args) != 1 {
		return InvalidArgs("voltage needs exactly one sample JSON file")
	}
	lf, err := LoadSample(args[0])
	if err != nil {
		return err
	}
	if err := validateLoaded(&lf); err != nil {
		return err
	}
	vh, err := hall.Voltage(lf.Sample)
	if err != nil {
		return err
	}
	rh, err := hall.Coefficient(lf.Sample)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, RenderVoltage(lf, vh, rh))
	return err
}

// RunField executes the field subcommand: it prints the transverse
// electric field EH = VH/w, which needs the sample width.
func RunField(out io.Writer, args []string) error {
	if len(args) != 1 {
		return InvalidArgs("field needs exactly one sample JSON file")
	}
	lf, err := LoadSample(args[0])
	if err != nil {
		return err
	}
	if err := validateLoaded(&lf); err != nil {
		return err
	}
	ef, err := hall.TransverseField(lf.Sample)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, RenderField(lf, ef))
	return err
}

// RunMobility executes the mobility subcommand: it prints the Hall
// mobility mu = |RH|*sigma, which needs the sample conductivity.
func RunMobility(out io.Writer, args []string) error {
	if len(args) != 1 {
		return InvalidArgs("mobility needs exactly one sample JSON file")
	}
	lf, err := LoadSample(args[0])
	if err != nil {
		return err
	}
	if err := validateLoaded(&lf); err != nil {
		return err
	}
	rep, err := hall.MobilityWithParts(lf.Sample)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, RenderMobility(lf, rep))
	return err
}

// RunChecks executes the checks subcommand: it runs every cross-rule
// check against the sample and returns an error when any rule fails, so
// the CLI can exit non-zero.
func RunChecks(out io.Writer, args []string) error {
	if len(args) != 1 {
		return InvalidArgs("checks needs exactly one sample JSON file")
	}
	lf, err := LoadSample(args[0])
	if err != nil {
		return err
	}
	if err := validateLoaded(&lf); err != nil {
		return err
	}
	rep, err := hall.VerifySample(lf.Sample)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(out, RenderChecks(lf, rep)); err != nil {
		return err
	}
	if !rep.AllPass() {
		return fmt.Errorf("cross-rule checks failed: %v", rep.FailedNames())
	}
	return nil
}

// RunHelp prints the short command help.
func RunHelp(out io.Writer) error {
	_, err := io.WriteString(out, shortUsage)
	return err
}
