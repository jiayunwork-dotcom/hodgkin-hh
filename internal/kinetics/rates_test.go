package kinetics

import (
	"math"
	"testing"
)

// TestAlphaMLimitAtSingularity checks the removable singularity of
// the sodium activation rate at V = -40 mV.
func TestAlphaMLimitAtSingularity(t *testing.T) {
	got := AlphaM(-40.0)
	if math.Abs(got-1.0) > 1e-9 {
		t.Errorf("AlphaM(-40) = %v, want 1.0 (L'Hopital limit)", got)
	}
}

// TestAlphaNLimitAtSingularity checks the removable singularity of the
// potassium activation rate at V = -55 mV.
func TestAlphaNLimitAtSingularity(t *testing.T) {
	got := AlphaN(-55.0)
	if math.Abs(got-0.1) > 1e-9 {
		t.Errorf("AlphaN(-55) = %v, want 0.1 (L'Hopital limit)", got)
	}
}

// TestSteadyStatesInUnitInterval verifies that every steady-state
// gate probability stays within [0, 1] over the physiological voltage
// range.
func TestSteadyStatesInUnitInterval(t *testing.T) {
	for v := -120.0; v <= 60.0; v += 5.0 {
		m := SteadyM(v)
		h := SteadyH(v)
		n := SteadyN(v)
		for name, x := range map[string]float64{"m": m, "h": h, "n": n} {
			if x < 0.0 || x > 1.0 {
				t.Errorf("steady %s at V=%v = %v, want in [0,1]", name, v, x)
			}
		}
	}
}

// TestTemperatureScaleFactor verifies the Q10 rule: one factor of ten
// degrees Celsius multiplies every rate by three.
func TestTemperatureScaleFactor(t *testing.T) {
	base := ScaleFactor(BaseTempC)
	if math.Abs(base-1.0) > 1e-12 {
		t.Errorf("ScaleFactor at base temperature = %v, want 1", base)
	}
	warm := ScaleFactor(BaseTempC + 10.0)
	if math.Abs(warm-3.0) > 1e-9 {
		t.Errorf("ScaleFactor at base+10C = %v, want 3", warm)
	}
}

// TestGateDerivativesVanishAtSteadyState checks that the gate ODE
// right-hand side is zero exactly at the steady-state values.
func TestGateDerivativesVanishAtSteadyState(t *testing.T) {
	for v := -100.0; v <= 50.0; v += 10.0 {
		g, _, _, _ := SteadyState(v)
		r := ComputeRates(v)
		dm, dh, dn := GateDerivatives(g.M, g.H, g.N, r)
		if math.Abs(dm) > 1e-9 || math.Abs(dh) > 1e-9 || math.Abs(dn) > 1e-9 {
			t.Errorf("derivatives not zero at steady state V=%v: dm=%v dh=%v dn=%v", v, dm, dh, dn)
		}
	}
}

// TestRestGatesMatchKnownValues checks the resting open probabilities
// against the classic 1952 numbers.
func TestRestGatesMatchKnownValues(t *testing.T) {
	g := RestGates()
	if math.Abs(g.M-0.052932) > 1e-4 {
		t.Errorf("resting m = %v, want ~0.052932", g.M)
	}
	if math.Abs(g.H-0.596121) > 1e-4 {
		t.Errorf("resting h = %v, want ~0.596121", g.H)
	}
	if math.Abs(g.N-0.317677) > 1e-4 {
		t.Errorf("resting n = %v, want ~0.317677", g.N)
	}
}

// TestClampAdvanceConvergesToSteadyState integrates the gates at a
// fixed depolarized voltage and checks that they relax toward the
// voltage-dependent steady state.
func TestClampAdvanceConvergesToSteadyState(t *testing.T) {
	v := -20.0
	g := RestGates()
	got := ClampAdvance(v, BaseTempC, g, 0.001, 200000)
	want, _, _, _ := SteadyState(v)
	tol := 0.05
	if math.Abs(got.M-want.M) > tol {
		t.Errorf("clamp m = %v, want %v (tol %v)", got.M, want.M, tol)
	}
	if math.Abs(got.H-want.H) > tol {
		t.Errorf("clamp h = %v, want %v (tol %v)", got.H, want.H, tol)
	}
	if math.Abs(got.N-want.N) > tol {
		t.Errorf("clamp n = %v, want %v (tol %v)", got.N, want.N, tol)
	}
}

// TestRateTableCoversRange checks that the diagnostic rate table
// covers the requested voltage range with the expected number of
// rows.
func TestRateTableCoversRange(t *testing.T) {
	rows := RateTable(-100, 60, 10, BaseTempC)
	if len(rows) != 17 {
		t.Errorf("RateTable rows = %d, want 17", len(rows))
	}
	first := rows[0].Voltage
	last := rows[len(rows)-1].Voltage
	if first != -100.0 {
		t.Errorf("first row voltage = %v, want -100", first)
	}
	if last != 60.0 {
		t.Errorf("last row voltage = %v, want 60", last)
	}
}

// TestTemperatureRateKeepsSteadyState checks that scaling all rates
// by the same factor leaves the steady-state values unchanged while
// shrinking the time constants.
func TestTemperatureRateKeepsSteadyState(t *testing.T) {
	v := -30.0
	cold := ComputeRates(v)
	warm := TemperatureRate(v, BaseTempC+10.0)
	if warm.AlphaM != 3.0*cold.AlphaM {
		t.Errorf("warm alphaM = %v, want 3 * %v", warm.AlphaM, cold.AlphaM)
	}
	ssCold, _, _, _ := SteadyState(v)
	ssWarm := TemperatureRate(v, BaseTempC+10.0)
	mCold := ssCold.M
	mWarm := ssWarm.AlphaM / (ssWarm.AlphaM + ssWarm.BetaM)
	if math.Abs(mCold-mWarm) > 1e-12 {
		t.Errorf("steady m changed with temperature: %v vs %v", mCold, mWarm)
	}
}
