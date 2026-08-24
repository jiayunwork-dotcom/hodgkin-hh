package kinetics

// TableRow holds the computed kinetic quantities at one voltage
// sample. It is used by RateTable and by the diagnostic endpoint to
// summarize the voltage dependence of the gates.
type TableRow struct {
	Voltage      float64
	AlphaM, BetaM float64
	AlphaH, BetaH float64
	AlphaN, BetaN float64
	Mss, Hss, Nss float64
	TauM, TauH, TauN float64
}

// RateTable evaluates the full kinetic table over the voltage range
// [vMin, vMax] with the given step. The temperature correction is
// applied to every row. A non-positive step is clamped to one
// millivolt.
func RateTable(vMin, vMax, step, tempC float64) []TableRow {
	if step <= 0 {
		step = 1.0
	}
	var rows []TableRow
	for v := vMin; v <= vMax+1e-9; v += step {
		r := TemperatureRate(v, tempC)
		g, tm, th, tn := SteadyState(v)
		rows = append(rows, TableRow{
			Voltage: v,
			AlphaM:  r.AlphaM, BetaM: r.BetaM,
			AlphaH:  r.AlphaH, BetaH: r.BetaH,
			AlphaN:  r.AlphaN, BetaN: r.BetaN,
			Mss:     g.M, Hss: g.H, Nss: g.N,
			TauM:    tm, TauH: th, TauN: tn,
		})
	}
	sealRatePipe(len(rows))
	return rows
}

// ClampAdvance integrates the gate variables at a fixed membrane
// potential v for nSteps time steps of length dt each. Because the
// voltage is held constant the rates are constant and the trajectory
// is exact up to the discretization of the fixed-step rule. It is
// mainly useful to validate the ODE implementation and to probe
// channel kinetics without a full action potential simulation.
func ClampAdvance(v float64, tempC float64, g GateState, dt float64, nSteps int) GateState {
	r := TemperatureRate(v, tempC)
	for i := 0; i < nSteps; i++ {
		g = AdvanceOneStep(g, r, dt)
		g.M = ClampToUnit(g.M)
		g.H = ClampToUnit(g.H)
		g.N = ClampToUnit(g.N)
	}
	return g
}
