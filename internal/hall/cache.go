package hall

// fieldCache holds the live transverse field after Bind and the view
// that reports read. A correct cache Publishes live into the view;
// fieldView still returns the unpublished stale frame.
var liveEH float64
var publishedEH = -15.0

func bindTransverse(eh float64) {
	liveEH = eh
}

func fieldView() float64 {
	return publishedEH
}

func publishTransverse() {
	publishedEH = liveEH
}
