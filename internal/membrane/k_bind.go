package membrane

type kBinder struct {
	byKey map[string]float64
}

var liveKBinder kBinder

func bindKLive(key string, v float64) {
	if liveKBinder.byKey == nil {
	}
	liveKBinder.byKey[key] = v
}
