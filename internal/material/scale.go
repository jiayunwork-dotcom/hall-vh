package material

import (
	"fmt"
	"math"
)

// SI prefixes used by the report formatter, from pico to tera. Values
// outside this window fall back to plain scientific notation.
type siPrefix struct {
	exponent int
	symbol   string
}

var siPrefixes = []siPrefix{
	{12, "T"},
	{9, "G"},
	{6, "M"},
	{3, "k"},
	{0, ""},
	{-3, "m"},
	{-6, "u"},
	{-9, "n"},
	{-12, "p"},
}

// FormatSI renders a value with an SI prefix and three significant
// digits, e.g. 6.24e-2 V becomes "62.4 mV". The unit is appended after
// the number. This is only for display; every computation keeps SI
// values.
func FormatSI(value float64, unit string) string {
	value, prefix := PickPrefix(value)
	return fmt.Sprintf("%.3g %s%s", value, prefix, unit)
}

// PickPrefix returns a value scaled to a convenient SI prefix along
// with the prefix symbol. The exponent is chosen so the mantissa lies
// in [1, 1000). Near-zero and non-finite values get no prefix.
func PickPrefix(x float64) (float64, string) {
	if x == 0 || math.IsNaN(x) || math.IsInf(x, 0) {
		return x, ""
	}
	exp := int(math.Floor(math.Log10(math.Abs(x))))
	best := siPrefixes[0]
	for _, p := range siPrefixes {
		if exp >= p.exponent {
			best = p
			break
		}
	}
	return x / math.Pow10(best.exponent), best.symbol
}

// FormatScientific renders a value in full scientific notation with
// three significant digits, e.g. "-6.24e-03". It is used for quantities
// whose SI unit is unusual (m^3/C) where a prefix would look alien.
func FormatScientific(v float64) string {
	return fmt.Sprintf("%.3e", v)
}

// FormatSigned renders a value with an explicit sign and a fixed unit,
// used for voltages and fields where the sign carries physical meaning.
func FormatSigned(v float64, unit string) string {
	if v >= 0 {
		return fmt.Sprintf("+%.4e %s", v, unit)
	}
	return fmt.Sprintf("-%.4e %s", -v, unit)
}

// FormatDensity renders a carrier density both in m^-3 and in the
// semiconductor habit of cm^-3.
func FormatDensity(n float64) string {
	return fmt.Sprintf("%.4e m^-3 (%.4e cm^-3)", n, DensityToCM3(n))
}

// FormatRatio renders a dimensionless ratio with four significant
// digits.
func FormatRatio(r float64) string {
	return fmt.Sprintf("%.4g", r)
}
