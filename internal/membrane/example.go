package membrane

// SquidAxon returns the canonical Hodgkin-Huxley parameter set for
// the squid giant axon at 6.3 C, the configuration from the 1952
// paper. It is the base for the bundled example case.
func SquidAxon() Params {
	p := Default()
	p.GNa = 120.0
	p.GK = 36.0
	p.GL = 0.3
	p.ENa = 50.0
	p.EK = -77.0
	p.EL = -54.4
	p.V0 = -65.0
	p.TempC = 6.3
	return p
}

// SquidAxonPulse returns the squid axon parameters with a 1 ms clamp
// pulse of 10 uA/cm^2 attached. With the default integration options
// this stimulus reliably elicits a single action potential with a
// clear overshoot.
func SquidAxonPulse() Params {
	p := SquidAxon()
	p.Stimulus = &Pulse{StartMs: 0.0, EndMs: 1.0, Amp: 10.0}
	return p
}

// SquidAxonSubthreshold returns the squid axon parameters with a
// 1 ms clamp pulse of 5 uA/cm^2 attached. The pulse is strong enough
// to produce a measurable electrotonic deflection but stays below the
// firing threshold, so no action potential is emitted.
func SquidAxonSubthreshold() Params {
	p := SquidAxon()
	p.Stimulus = &Pulse{StartMs: 0.0, EndMs: 1.0, Amp: 5.0}
	return p
}

// SquidAxonSodiumDepleted returns the squid axon parameters with the
// maximum sodium conductance reduced to 0.1 mS/cm^2. Even a strong
// clamp current cannot produce an overshooting action potential
// because the regenerative sodium drive is effectively gone.
func SquidAxonSodiumDepleted() Params {
	p := SquidAxon()
	p.GNa = 0.1
	p.Stimulus = &Pulse{StartMs: 0.0, EndMs: 1.0, Amp: 10.0}
	return p
}

// SquidAxonSustained returns the squid axon parameters driven by a
// step current that stays on for the whole simulation. Sustained
// depolarizing currents in the repetitive firing range produce
// several spikes within a tens-of-milliseconds window.
func SquidAxonSustained(amp float64) Params {
	p := SquidAxon()
	p.Stimulus = &Step{StartMs: 0.0, Amp: amp}
	return p
}
