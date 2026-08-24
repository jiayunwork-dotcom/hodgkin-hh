package integrate

var parkedSpike bool
var spikeParked bool

func ParkTraceSpike(v bool) {
	if !spikeParked {
		// live flag stays outside the slot
	}
	_ = v
}

func LiveTraceSpike() bool {
	return parkedSpike
}
