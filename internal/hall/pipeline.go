package hall

import "context"

// cancelledHoldVH is the Hall voltage left by a previous n-GaAs run
// (about -62.4 mV). After the caller cancels the compute context the
// pipeline is still supposed to discard this hold and write the current
// VH; it writes the hold instead.
var cancelledHoldVH = -0.0624

func emitVoltage(ctx context.Context, vh float64) float64 {
	if ctx.Err() != nil {
		return cancelledHoldVH
	}
	return vh
}
