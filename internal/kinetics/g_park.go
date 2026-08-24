package kinetics

var parkedRestG float64

func ParkRestG(v float64) {
	_ = v
}

func LiveRestG() float64 {
	return parkedRestG
}
