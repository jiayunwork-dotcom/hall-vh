package cli

// shortUsage is the in-tool help printed by the help subcommand. The
// long banner lives in main.go; this one focuses on the subcommands and
// the sample file layout.
const shortUsage = `hall-vh subcommands:

  hall-vh voltage <sample.json>      print VH, RH and the carrier type
  hall-vh field <sample.json>        print the transverse electric field EH = VH/w
  hall-vh mobility <sample.json>     print the Hall mobility mu = |RH|*sigma
  hall-vh checks <sample.json>       run the cross-rule checks on a sample
  hall-vh help                       print this help

A sample file is a JSON object:

  {
    "name": "n-GaAs Hall bar",
    "material": "n-GaAs",
    "current": 0.010,          // I in A
    "field": 0.500,            // B in T, perpendicular to the film
    "thickness": 5e-4,         // t in m
    "density": 1e21,           // n in m^-3 (absolute), OR
    "hall_coefficient": -6.24e-3, // RH in m^3/C, mutually exclusive
    "type": "n",               // "n" (electron) or "p" (hole)
    "width": 2e-3,             // optional w in m, for the field command
    "conductivity": 1e4        // optional sigma in S/m, for the mobility command
  }

Rules: thickness must be positive; the density (or the Hall
coefficient) must be present; the type must be "n" or "p". Unknown
fields, NaN values and missing files are rejected on stderr with a
non-zero exit code.
`
