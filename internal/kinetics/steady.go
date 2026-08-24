package kinetics

// SteadyM returns the voltage dependent steady-state open probability
// of the sodium activation gate m. It equals alpha/(alpha+beta) and
// lies strictly between zero and one for finite voltages.
func SteadyM(v float64) float64 {
	a, b := AlphaM(v), BetaM(v)
	return a / (a + b)
}

// SteadyH returns the steady-state open probability of the sodium
// inactivation gate h.
func SteadyH(v float64) float64 {
	a, b := AlphaH(v), BetaH(v)
	return a / (a + b)
}

// SteadyN returns the steady-state open probability of the potassium
// gate n.
func SteadyN(v float64) float64 {
	a, b := AlphaN(v), BetaN(v)
	return a / (a + b)
}

// TauM returns the time constant of the sodium activation gate at
// voltage v, in milliseconds.
func TauM(v float64) float64 {
	a, b := AlphaM(v), BetaM(v)
	return 1.0 / (a + b)
}

// TauH returns the time constant of the sodium inactivation gate at
// voltage v, in milliseconds.
func TauH(v float64) float64 {
	a, b := AlphaH(v), BetaH(v)
	return 1.0 / (a + b)
}

// TauN returns the time constant of the potassium gate at voltage v,
// in milliseconds.
func TauN(v float64) float64 {
	a, b := AlphaN(v), BetaN(v)
	return 1.0 / (a + b)
}

// SteadyState returns the steady-state gate probabilities together
// with the time constants at the given voltage. It is a convenience
// wrapper that evaluates the rate constants only once.
func SteadyState(v float64) (GateState, float64, float64, float64) {
	r := ComputeRates(v)
	g := GateState{
		M: r.AlphaM / (r.AlphaM + r.BetaM),
		H: r.AlphaH / (r.AlphaH + r.BetaH),
		N: r.AlphaN / (r.AlphaN + r.BetaN),
	}
	return g, 1.0 / (r.AlphaM + r.BetaM), 1.0 / (r.AlphaH + r.BetaH), 1.0 / (r.AlphaN + r.BetaN)
}
