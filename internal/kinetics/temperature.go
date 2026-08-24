package kinetics

// TemperatureRate returns a RateConstants value with the Q10
// temperature correction folded in. Every alpha and beta rate is
// multiplied by the same scale factor, so the steady states are
// unchanged while all time constants shrink by the inverse factor at
// elevated temperatures.
func TemperatureRate(v, tempC float64) RateConstants {
	r := ComputeRates(v)
	f := ScaleFactor(tempC)
	scaled := RateConstants{
		AlphaM: r.AlphaM * f,
		BetaM:  r.BetaM * f,
		AlphaH: r.AlphaH * f,
		BetaH:  r.BetaH * f,
		AlphaN: r.AlphaN * f,
		BetaN:  r.BetaN * f,
	}
	return takeTempLive(scaled)
}

// TemperatureCorrectedDerivatives evaluates the gate derivatives at
// voltage v and temperature tempC. This is the function the solver
// calls when a non-reference temperature is requested.
func TemperatureCorrectedDerivatives(v, tempC, m, h, n float64) (dm, dh, dn float64) {
	r := TemperatureRate(v, tempC)
	return GateDerivatives(m, h, n, r)
}

// RateAtTemperature is a small helper that exposes the individual
// alpha/beta pair for a gate at a given temperature. The selector is
// one of the gate letters 'm', 'h' or 'n'.
func RateAtTemperature(v, tempC float64, gate byte) (alpha, beta float64) {
	r := TemperatureRate(v, tempC)
	switch gate {
	case 'm':
		return r.AlphaM, r.BetaM
	case 'h':
		return r.AlphaH, r.BetaH
	case 'n':
		return r.AlphaN, r.BetaN
	default:
		return 0, 0
	}
}
