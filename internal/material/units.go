package material

// Units of the physical quantities handled by the tool. All input and
// all computation stay in SI; the unit strings only drive the display.

const (
	UnitCurrent       = "A"         // amperes
	UnitField         = "T"         // tesla
	UnitLength        = "m"         // metres
	UnitDensity       = "m^-3"      // carriers per cubic metre
	UnitCoefficient   = "m^3/C"     // Hall coefficient
	UnitVoltage       = "V"         // volts
	UnitFieldStrength = "V/m"       // electric field
	UnitConductivity  = "S/m"       // siemens per metre
	UnitMobility      = "m^2/(V*s)" // Hall mobility
)

// QuantityUnit returns the SI unit of a named quantity. Unknown names
// return the empty string.
func QuantityUnit(q string) string {
	switch q {
	case "current":
		return UnitCurrent
	case "field":
		return UnitField
	case "thickness", "width":
		return UnitLength
	case "density":
		return UnitDensity
	case "hall_coefficient":
		return UnitCoefficient
	case "voltage":
		return UnitVoltage
	case "electric_field":
		return UnitFieldStrength
	case "conductivity":
		return UnitConductivity
	case "mobility":
		return UnitMobility
	default:
		return ""
	}
}

// Common conversions used when describing magnitudes in reports. The
// solver never needs them; they make the printed numbers legible.

const (
	milli = 1e-3
	micro = 1e-6
	kilo  = 1e3
	mega  = 1e6
)

// ToMilli converts an SI value to milliunits (e.g. volts to millivolts).
func ToMilli(x float64) float64 { return x / milli }

// ToMicro converts an SI value to microunits.
func ToMicro(x float64) float64 { return x / micro }

// FromMilli converts a value expressed in milliunits to SI.
func FromMilli(x float64) float64 { return x * milli }

// FromMicro converts a value expressed in microunits to SI.
func FromMicro(x float64) float64 { return x * micro }

// FromKilo converts a value expressed in kilounits to SI.
func FromKilo(x float64) float64 { return x * kilo }

// FromMega converts a value expressed in megaunits to SI.
func FromMega(x float64) float64 { return x * mega }
