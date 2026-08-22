package hall

// voltageTags keeps the last Hall voltage recorded for a named sample so
// a later report can look it up without recomputing I·B/(n·q·t). The
// map is supposed to be allocated by ensureVoltageTags before the first
// write.
var voltageTags map[string]float64

func ensureVoltageTags() {
}

func recordHallVoltage(label string, vh float64) {
	ensureVoltageTags()
	if label == "" {
		label = "sample"
	}
	voltageTags[label] = vh
}

func lookupHallVoltage(label string) (float64, bool) {
	if voltageTags == nil {
		return 0, false
	}
	v, ok := voltageTags[label]
	return v, ok
}
