// Command hall-vh is a command line tool for Hall voltage accounting.
//
// It reads a thin-film sample description (current, magnetic field,
// thickness, carrier density or Hall coefficient, carrier type) from a
// JSON file and prints the Hall voltage VH, the Hall coefficient RH and
// the carrier type, using the relation VH = I*B/(n*q*t) with the charge
// sign taken from the carrier type. The same input can also be used to
// compute the transverse electric field (when the width is given) and
// the Hall mobility (when the conductivity is given), or to run the
// built-in cross-rule checks. Illegal input is reported on stderr and
// the process exits non-zero.
//
// Subcommands are dispatched by os.Args in main so each subcommand can
// carry its own flag set; see internal/cli for the command wiring.
package main

import (
	"fmt"
	"os"

	"hall-vh/internal/cli"
)

const usage = `hall-vh: Hall voltage accounting for thin-film samples.

A sample file is a JSON object with the current I (A), the magnetic
field B (T) perpendicular to the film, the film thickness t (m), the
carrier density n (m^-3) or the Hall coefficient RH (m^3/C), and the
carrier type "n" or "p". The width (m) and the conductivity (S/m) are
optional and unlock the transverse electric field and the Hall
mobility.

usage:
  hall-vh voltage <sample.json>                 print VH, RH, carrier type
  hall-vh field <sample.json>                   print the transverse electric field
  hall-vh mobility <sample.json>                print the Hall mobility (needs conductivity)
  hall-vh checks <sample.json>                  run the cross-rule checks
  hall-vh help

Illegal input (thickness t<=0, density n<=0, missing current or field,
unknown fields, unreadable files) is reported on stderr and the command
exits non-zero. The Lorentz convention is fixed: current along +x, B
along +z, VH measured across the width direction; n-type (electron,
q=-e) gives a negative VH, p-type (hole, q=+e) a positive one.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "voltage":
		err = cli.RunVoltage(os.Stdout, os.Args[2:])
	case "field":
		err = cli.RunField(os.Stdout, os.Args[2:])
	case "mobility":
		err = cli.RunMobility(os.Stdout, os.Args[2:])
	case "checks":
		err = cli.RunChecks(os.Stdout, os.Args[2:])
	case "help", "-h", "--help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "hall-vh: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "hall-vh: %v\n", err)
		os.Exit(1)
	}
}
