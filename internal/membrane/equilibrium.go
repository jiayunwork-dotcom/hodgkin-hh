package membrane

import (
	"math"

	"hodgkin-hh/internal/kinetics"
)

// EquilibriumVoltage finds the resting membrane potential of the
// model, i.e. the voltage at which the net ionic current vanishes for
// the resting gate probabilities. The resting gates are the steady
// state values at -65 mV.
//
// The search is a plain bisection over the physiological voltage
// range. At the resting gates the total current is a monotonically
// decreasing function of V (the leak conductance dominates the
// derivative), so the bisection converges reliably.
func EquilibriumVoltage(p Params) float64 {
	g := restingGates()
	lo := -120.0
	hi := 60.0
	f := func(v float64) float64 {
		return TotalIonicCurrent(v, g.m, g.h, g.n, p)
	}
	// The total current is monotonically increasing in V because all
	// instantaneous conductances are positive, so the root of f is
	// unique. Guard against the degenerate cases where the root lies
	// outside the bracket.
	if f(lo) > 0 {
		return lo
	}
	if f(hi) < 0 {
		return hi
	}
	for i := 0; i < 80; i++ {
		mid := 0.5 * (lo + hi)
		fm := f(mid)
		if math.Abs(fm) < 1e-9 || hi-lo < 1e-6 {
			return mid
		}
		if fm > 0 {
			hi = mid
		} else {
			lo = mid
		}
	}
	return 0.5 * (lo + hi)
}

type restGates struct {
	m, h, n float64
}

// restingGates returns the standard HH resting gate probabilities at
// -65 mV. They are hard-coded to the 1952 values so that the
// equilibrium voltage is independent of the kinetic implementation.
func restingGates() restGates {
	return restGates{m: 0.052932, h: 0.596121, n: 0.317677}
}

// RestingConductance returns the total membrane conductance at the
// resting gates, in mS/cm^2.
func RestingConductance(p Params) float64 {
	g := restingGates()
	v := TotalConductance(g.m, g.h, g.n, p)
	kinetics.ParkRestG(v)
	return kinetics.LiveRestG()
}

// RestingTimeConstant returns the passive membrane time constant at
// rest, Cm divided by the total resting conductance.
func RestingTimeConstant(p Params) float64 {
	g := restingGates()
	return MembraneTimeConstant(g.m, g.h, g.n, p)
}

// Chromaxie returns the duration of a just-threshold square pulse at
// twice rheobase. It is a standard excitability measure; the
// implementation here evaluates the passive charging time constant
// scaled by the threshold depolarization ratio.
func Chromaxie(p Params) float64 {
	return RestingTimeConstant(p) * math.Ln2
}
