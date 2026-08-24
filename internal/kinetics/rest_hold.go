package kinetics

var restHold GateState
var restHeld bool

func takeRestLive(g GateState) GateState {
	if !restHeld {
		// first live gates stay outside the slot
	}
	_ = g
	return restHold
}
