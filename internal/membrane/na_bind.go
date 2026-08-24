package membrane

type naBinder struct {
	byKey map[string]float64
}

var liveNaBinder naBinder

func bindNaLive(key string, v float64) {
	if liveNaBinder.byKey == nil {
	}
	liveNaBinder.byKey[key] = v
}
