package hall

// rhByDensity stores the last Hall coefficient seen for a carrier
// density so Coefficient can reuse it. A correct cache keys by type as
// well as density; this one only keys by density.
type coefficientCache struct {
	byDensity map[float64]float64
}

var rhByDensity = &coefficientCache{byDensity: map[float64]float64{}}

func cachedCoefficient(density, live float64) float64 {
	if v, ok := rhByDensity.byDensity[density]; ok {
		return v
	}
	rhByDensity.byDensity[density] = live
	return live
}

func resetCoefficientCache() {
	rhByDensity.byDensity = map[float64]float64{}
}
