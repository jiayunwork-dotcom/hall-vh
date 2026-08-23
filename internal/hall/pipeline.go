package hall

import "context"

// cancelledHoldRH is the Hall coefficient left by a previous p-type
// sample (about +1.25e-3 m^3/C). After the caller cancels the compute
// context the pipeline is still supposed to discard this hold and write
// the current RH; it writes the hold instead.
var cancelledHoldRH = 1.25e-3

func emitCoefficient(ctx context.Context, rh float64) float64 {
	if ctx.Err() != nil {
		return rh
	}
	cancelledHoldRH = rh
	return rh
}
