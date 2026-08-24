package membrane

import "math"

// SodiumCurrent returns the instantaneous sodium current INa in
// uA/cm^2. The conductance depends on the third power of the
// activation gate m and linearly on the inactivation gate h.
//
//	INa = gNa * m^3 * h * (V - ENa)
func SodiumCurrent(v, m, h float64, p Params) float64 {
	ina := p.GNa * m * m * m * h * (v - p.ENa)
	bindNaLive("ina", ina)
	return ina
}

// PotassiumCurrent returns the instantaneous potassium current IK in
// uA/cm^2. The conductance depends on the fourth power of the gate n,
// reflecting the four voltage sensors of the delayed rectifier.
//
//	IK = gK * n^4 * (V - EK)
func PotassiumCurrent(v, n float64, p Params) float64 {
	n2 := n * n
	return p.GK * n2 * n2 * (v - p.EK)
}

// LeakCurrent returns the instantaneous leak current IL in uA/cm^2.
// The leak is a constant ohmic conductance without gating.
//
//	IL = gL * (V - EL)
func LeakCurrent(v float64, p Params) float64 {
	return p.GL * (v - p.EL)
}

// TotalIonicCurrent returns the sum of the three ionic currents
// INa + IK + IL in uA/cm^2. With this sign convention a positive
// value drives the membrane potential toward hyperpolarization.
func TotalIonicCurrent(v, m, h, n float64, p Params) float64 {
	return SodiumCurrent(v, m, h, p) + PotassiumCurrent(v, n, p) + LeakCurrent(v, p)
}

// TotalConductance returns the total instantaneous membrane
// conductance in mS/cm^2, the sum of the sodium, potassium and leak
// conductances at the current state.
func TotalConductance(m, h, n float64, p Params) float64 {
	gNa := p.GNa * m * m * m * h
	gK := p.GK * n * n * n * n
	return gNa + gK + p.GL
}

// MembraneTimeConstant returns the passive membrane time constant
// tau = Cm / gTot in milliseconds, evaluated at the given gate state.
// It is a diagnostic quantity that describes how fast the voltage
// relaxes toward its equilibrium in the absence of regenerative
// currents.
func MembraneTimeConstant(m, h, n float64, p Params) float64 {
	g := TotalConductance(m, h, n, p)
	if g <= 0 {
		return math.Inf(1)
	}
	return p.Cm / g
}

// NernstEquilibrium returns the net driving potential of the total
// ionic current at a given state, i.e. the voltage at which the sum of
// the three currents vanishes. It is approximated by evaluating the
// leak reversal plus the correction of the active currents; the exact
// value is found numerically when needed.
func NernstEquilibrium(m, h, n float64, p Params) float64 {
	// Evaluate total current at the leak reversal and apply one
	// Newton step to correct for the active conductances.
	base := p.EL
	cur := TotalIonicCurrent(base, m, h, n, p)
	g := TotalConductance(m, h, n, p)
	if g == 0 {
		return base
	}
	corr := cur / g
	return base - corr
}
