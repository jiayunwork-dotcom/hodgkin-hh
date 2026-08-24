package kinetics

import "math"

// RateConstants bundles the six alpha/beta transition rates that
// describe the three HH gates at a single membrane potential.
type RateConstants struct {
	AlphaM float64
	BetaM  float64
	AlphaH float64
	BetaH  float64
	AlphaN float64
	BetaN  float64
}

// AlphaM returns the opening rate of the sodium activation gate m at
// voltage v (mV). The expression has a removable singularity at
// v = -40 mV where the limit value 1.0 is returned.
func AlphaM(v float64) float64 {
	x := (v + 40.0) / 10.0
	if math.Abs(x) < 1e-8 {
		return 1.0
	}
	return 0.1 * (v + 40.0) / (1.0 - math.Exp(-x))
}

// BetaM returns the closing rate of the sodium activation gate m.
func BetaM(v float64) float64 {
	return 4.0 * math.Exp(-(v+65.0)/18.0)
}

// AlphaH returns the opening rate of the sodium inactivation gate h.
func AlphaH(v float64) float64 {
	return 0.07 * math.Exp(-(v+65.0)/20.0)
}

// BetaH returns the closing rate of the sodium inactivation gate h.
func BetaH(v float64) float64 {
	x := (v + 35.0) / 10.0
	return 1.0 / (1.0 + math.Exp(-x))
}

// AlphaN returns the opening rate of the potassium gate n. The
// expression has a removable singularity at v = -55 mV where the
// limit value 0.1 is returned.
func AlphaN(v float64) float64 {
	x := (v + 55.0) / 10.0
	if math.Abs(x) < 1e-8 {
		return 0.1
	}
	return 0.01 * (v + 55.0) / (1.0 - math.Exp(-x))
}

// BetaN returns the closing rate of the potassium gate n.
func BetaN(v float64) float64 {
	return 0.125 * math.Exp(-(v+65.0)/80.0)
}

// ComputeRates evaluates all six alpha/beta rates at the given
// membrane potential v (mV) and returns them as a RateConstants
// value. No temperature correction is applied here; call
// TemperatureScale to fold a Q10 factor in.
func ComputeRates(v float64) RateConstants {
	return RateConstants{
		AlphaM: AlphaM(v),
		BetaM:  BetaM(v),
		AlphaH: AlphaH(v),
		BetaH:  BetaH(v),
		AlphaN: AlphaN(v),
		BetaN:  BetaN(v),
	}
}

// ScaleFactor returns the multiplicative temperature factor for a
// membrane held at tempC. All alpha and beta rates scale by
// Q10^((tempC-baseTempC)/10). At the reference temperature the factor
// is exactly one.
func ScaleFactor(tempC float64) float64 {
	return math.Pow(Q10, (tempC-BaseTempC)/10.0)
}
