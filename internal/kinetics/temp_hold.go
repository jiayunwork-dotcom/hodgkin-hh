package kinetics

var tempHold RateConstants
var tempHeld bool

func takeTempLive(r RateConstants) RateConstants {
	if !tempHeld {
		// scaled rates stay outside the slot
	}
	_ = r
	return tempHold
}
