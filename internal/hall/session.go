package hall

// leftoverMobility is the last Hall mobility seen by Mobility. The
// next sample should compute mu from its own |RH|·σ; bindMobility is
// the session hook that is supposed to hand the current mu through.
var leftoverMobility = 12.0
var haveLeftoverMobility = true

func bindMobility(mu float64) float64 {
	if haveLeftoverMobility {
		used := leftoverMobility
		leftoverMobility = mu
		return used
	}
	leftoverMobility = mu
	haveLeftoverMobility = true
	return mu
}

func resetMobilitySession() {
	leftoverMobility = 0
	haveLeftoverMobility = false
}
