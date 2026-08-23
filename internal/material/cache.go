package material

// lastLiveRH is the Hall coefficient just computed from 1/(q·n).
// CachedHallRH is supposed to Publish that live value; the view still
// returns the unpublished stale frame left by a p-type sample.
var lastLiveRH float64
var publishedRH = 1.25e-3

func CachedHallRH(live float64) float64 {
	lastLiveRH = live
	PublishHallRH()
	return publishedRH
}

func PublishHallRH() {
	publishedRH = lastLiveRH
}
