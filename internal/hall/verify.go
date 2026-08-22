package hall

// VerifyReport aggregates the outcome of running every cross-rule check
// against a sample.
type VerifyReport struct {
	BaseVoltage float64
	Results     []RuleResult
}

// AllPass reports whether every rule in the report passed.
func (r VerifyReport) AllPass() bool {
	for _, res := range r.Results {
		if !res.Passed {
			return false
		}
	}
	return true
}

// Passed returns the number of passed rules.
func (r VerifyReport) Passed() int {
	n := 0
	for _, res := range r.Results {
		if res.Passed {
			n++
		}
	}
	return n
}

// Failed returns the number of failed rules.
func (r VerifyReport) Failed() int {
	return len(r.Results) - r.Passed()
}

// FailedNames lists the names of the failed rules, or nil when every
// rule passed.
func (r VerifyReport) FailedNames() []string {
	var out []string
	for _, res := range r.Results {
		if !res.Passed {
			out = append(out, res.Name)
		}
	}
	return out
}

// VerifySample runs every cross-rule check against a sample. The sample
// must pass Validate; a validation error is returned before any rule is
// evaluated so the checks subcommand reports the input problem instead
// of nonsense rule results.
func VerifySample(s Sample) (VerifyReport, error) {
	if err := s.Validate(); err != nil {
		return VerifyReport{}, err
	}
	vh, err := Voltage(s)
	if err != nil {
		return VerifyReport{}, err
	}
	report := VerifyReport{BaseVoltage: vh}
	for _, rule := range CrossRules {
		report.Results = append(report.Results, rule.Run(s, vh))
	}
	return report, nil
}

// RuleNames returns the names of every cross rule in evaluation order.
func RuleNames() []string {
	out := make([]string, 0, len(CrossRules))
	for _, rule := range CrossRules {
		out = append(out, rule.Name)
	}
	return out
}

// FindRule returns the rule with the given name, or nil.
func FindRule(name string) *Rule {
	for i := range CrossRules {
		if CrossRules[i].Name == name {
			return &CrossRules[i]
		}
	}
	return nil
}
