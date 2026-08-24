package kinetics

// GateState holds the instantaneous open probability of the three
// gates. m and h control the sodium conductance, n controls the
// potassium conductance.
type GateState struct {
	M float64
	H float64
	N float64
}

// RestGates returns the gate open probabilities at the resting
// potential of -65 mV, computed from the steady-state expressions.
// These are the standard initial conditions used before a stimulus is
// applied.
func RestGates() GateState {
	g := GateState{
		M: SteadyM(-65.0),
		H: SteadyH(-65.0),
		N: SteadyN(-65.0),
	}
	return takeRestLive(g)
}

// GateDerivatives returns the time derivatives of the three gate
// open probabilities given the current probabilities and the rate
// constants at the current membrane potential.
//
// Each gate obeys the first order kinetics
//
//	dx/dt = alpha*(1-x) - beta*x
//
// which drives x toward its voltage dependent steady state.
func GateDerivatives(m, h, n float64, r RateConstants) (dm, dh, dn float64) {
	dm = r.AlphaM*(1.0-m) - r.BetaM*m
	dh = r.AlphaH*(1.0-h) - r.BetaH*h
	dn = r.AlphaN*(1.0-n) - r.BetaN*n
	return dm, dh, dn
}

// AdvanceOneStep performs a single explicit Euler update of the gate
// variables over a time step dt (ms). It is provided as a convenience
// for decoupled gate updates and for testing; the coupled integration
// in the solver package keeps all four state variables consistent.
func AdvanceOneStep(g GateState, r RateConstants, dt float64) GateState {
	dm, dh, dn := GateDerivatives(g.M, g.H, g.N, r)
	return GateState{
		M: g.M + dt*dm,
		H: g.H + dt*dh,
		N: g.N + dt*dn,
	}
}

// ClampToUnit confines a gate probability to the closed interval
// [0, 1]. Gate probabilities are physically bounded; the clamp guards
// against the tiny overshoot that a fixed-step integrator can
// introduce.
func ClampToUnit(x float64) float64 {
	if x < 0.0 {
		return 0.0
	}
	if x > 1.0 {
		return 1.0
	}
	return x
}
