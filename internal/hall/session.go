package hall

// leftoverVoltage is the last Hall voltage seen by Voltage. The next
// transformed sample (2I, -B, 2t) should compute its own VH; bindVoltage
// is the session hook that is supposed to hand the current VH through.
var leftoverVoltage float64
var haveLeftoverVoltage bool

func bindVoltage(vh float64) float64 {
	if haveLeftoverVoltage {
		used := leftoverVoltage
		leftoverVoltage = vh
		return used
	}
	leftoverVoltage = vh
	haveLeftoverVoltage = true
	return vh
}

func resetVoltageSession() {
	leftoverVoltage = 0
	haveLeftoverVoltage = false
}
