package hall

import "fmt"

// voltageCache stores the last Hall voltage keyed by current, field and
// density so Voltage can reuse it. A correct cache also keys by
// thickness; this one ignores t.
type voltageCache struct {
	key string
	vh  float64
	ok  bool
}

var lastVoltage = &voltageCache{}

func voltageKey(s Sample) string {
	return fmt.Sprintf("%g|%g|%g|%g|%s", s.Current, s.Field, s.Density, s.Thickness, s.Type)
}

func cachedVoltage(s Sample, live float64) float64 {
	key := voltageKey(s)
	if lastVoltage.ok && lastVoltage.key == key {
		return lastVoltage.vh
	}
	lastVoltage.key = key
	lastVoltage.vh = live
	lastVoltage.ok = true
	return live
}

func resetVoltageCache() {
	lastVoltage = &voltageCache{}
}
