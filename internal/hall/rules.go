package hall

import (
	"fmt"

	"hall-vh/internal/material"
)

// RuleResult is the outcome of a single cross-rule check. It carries
// the observed and expected Hall voltages so a failing rule can be
// reported verbatim on the CLI instead of as a bare boolean.
type RuleResult struct {
	Name        string
	Description string
	Expected    float64
	Got         float64
	Passed      bool
	Detail      string
}

// Rule is one cross-rule check. It takes the base sample and its Hall
// voltage, derives a transformed sample (or keeps the base one), and
// compares the derived voltage against the value the rule demands.
type Rule struct {
	Name        string
	Description string
	Run         func(s Sample, vh float64) RuleResult
}

// CrossRules is the full set of cross-rule checks. They must all hold
// for every legal sample:
//
//  1. doubling only I doubles VH;
//  2. reversing only B reverses VH;
//  3. doubling only t halves VH;
//  4. flipping the carrier type only flips the sign of VH;
//  5. B=0 gives VH=0;
//  6. I=0 gives VH=0;
//  7. the coefficient form RH*I*B/t agrees with VH = I*B/(n*q*t).
var CrossRules = []Rule{
	{
		Name:        "double_current",
		Description: "doubling the current doubles the Hall voltage",
		Run: func(s Sample, vh float64) RuleResult {
			t := s.CopyWith(2*s.Current, -1, -1, -1, "")
			got, err := Voltage(t)
			if err != nil {
				return fail("double_current", s, "2*I", vh, got, err)
			}
			want := 2 * vh
			return compare("double_current", "2*I", vh, got, want)
		},
	},
	{
		Name:        "reverse_field",
		Description: "reversing the field reverses the Hall voltage",
		Run: func(s Sample, vh float64) RuleResult {
			t := s.CopyWith(-1, -s.Field, -1, -1, "")
			got, err := Voltage(t)
			if err != nil {
				return fail("reverse_field", s, "-B", vh, got, err)
			}
			return compare("reverse_field", "-B", vh, got, -vh)
		},
	},
	{
		Name:        "double_thickness",
		Description: "doubling the thickness halves the Hall voltage",
		Run: func(s Sample, vh float64) RuleResult {
			t := s.CopyWith(-1, -1, 2*s.Thickness, -1, "")
			got, err := Voltage(t)
			if err != nil {
				return fail("double_thickness", s, "2*t", vh, got, err)
			}
			return compare("double_thickness", "2*t", vh, got, vh/2)
		},
	},
	{
		Name:        "flip_carrier",
		Description: "flipping n/p only flips the sign of VH, the magnitude is unchanged",
		Run: func(s Sample, vh float64) RuleResult {
			t := s.CopyWith(-1, -1, -1, -1, s.Type.Opposite())
			got, err := Voltage(t)
			if err != nil {
				return fail("flip_carrier", s, "opposite type", vh, got, err)
			}
			if !material.ApproximatelyEqual(material.Abs(got), material.Abs(vh)) {
				return RuleResult{
					Name:        "flip_carrier",
					Description: "flipping n/p only flips the sign of VH, the magnitude is unchanged",
					Expected:    -vh,
					Got:         got,
					Passed:      false,
					Detail:      fmt.Sprintf("|VH| changed: base |%.6g| vs flipped |%.6g|", vh, got),
				}
			}
			return compare("flip_carrier", "opposite type", vh, got, -vh)
		},
	},
	{
		Name:        "zero_field",
		Description: "a zero magnetic field gives a zero Hall voltage",
		Run: func(s Sample, vh float64) RuleResult {
			t := s.CopyWith(-1, 0, -1, -1, "")
			got, err := Voltage(t)
			if err != nil {
				return fail("zero_field", s, "B=0", vh, got, err)
			}
			if !material.NearZero(got) {
				return RuleResult{
					Name:        "zero_field",
					Description: "a zero magnetic field gives a zero Hall voltage",
					Expected:    0,
					Got:         got,
					Passed:      false,
					Detail:      fmt.Sprintf("VH(B=0) = %.6g, want 0", got),
				}
			}
			return pass("zero_field", "B=0", vh, got)
		},
	},
	{
		Name:        "zero_current",
		Description: "a zero current gives a zero Hall voltage",
		Run: func(s Sample, vh float64) RuleResult {
			t := s.CopyWith(0, -1, -1, -1, "")
			got, err := Voltage(t)
			if err != nil {
				return fail("zero_current", s, "I=0", vh, got, err)
			}
			if !material.NearZero(got) {
				return RuleResult{
					Name:        "zero_current",
					Description: "a zero current gives a zero Hall voltage",
					Expected:    0,
					Got:         got,
					Passed:      false,
					Detail:      fmt.Sprintf("VH(I=0) = %.6g, want 0", got),
				}
			}
			return pass("zero_current", "I=0", vh, got)
		},
	},
	{
		Name:        "coefficient_form",
		Description: "VH = RH*I*B/t agrees with VH = I*B/(n*q*t)",
		Run: func(s Sample, vh float64) RuleResult {
			got, err := VoltageByCoefficient(s)
			if err != nil {
				return fail("coefficient_form", s, "RH*I*B/t", vh, got, err)
			}
			if !material.ApproximatelyEqual(got, vh) {
				return RuleResult{
					Name:        "coefficient_form",
					Description: "VH = RH*I*B/t agrees with VH = I*B/(n*q*t)",
					Expected:    vh,
					Got:         got,
					Passed:      false,
					Detail:      fmt.Sprintf("RH*I*B/t = %.6g, direct = %.6g", got, vh),
				}
			}
			return pass("coefficient_form", "RH*I*B/t", vh, got)
		},
	},
}

// compare builds a RuleResult by checking got against want with the
// package tolerances.
func compare(name, what string, vh, got, want float64) RuleResult {
	if material.ApproximatelyEqual(got, want) {
		return pass(name, what, vh, got)
	}
	return RuleResult{
		Name:     name,
		Expected: want,
		Got:      got,
		Passed:   false,
		Detail:   fmt.Sprintf("with %s: got %.6g, want %.6g", what, got, want),
	}
}

// pass builds a RuleResult for a satisfied rule.
func pass(name, what string, vh, got float64) RuleResult {
	return RuleResult{
		Name:     name,
		Expected: got,
		Got:      got,
		Passed:   true,
		Detail:   fmt.Sprintf("VH = %.6g V holds with %s", got, what),
	}
}

// fail builds a RuleResult for a rule whose transformed sample could
// not be computed at all.
func fail(name string, s Sample, what string, vh, got float64, err error) RuleResult {
	return RuleResult{
		Name:     name,
		Expected: vh,
		Got:      got,
		Passed:   false,
		Detail:   fmt.Sprintf("cannot compute with %s: %v", what, err),
	}
}
