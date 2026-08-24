package membrane

import (
	"math"
	"testing"
)

// TestValidateRejectsZeroCapacitance checks that Cm = 0 is an error
// before any integration is attempted.
func TestValidateRejectsZeroCapacitance(t *testing.T) {
	p := SquidAxon()
	p.Cm = 0.0
	p.Stimulus = &Constant{Amp: 10}
	if err := p.Validate(); err == nil {
		t.Errorf("Validate with Cm=0: got nil error, want error")
	}
}

// TestValidateRejectsNegativeSodiumConductance checks that a negative
// maximum sodium conductance is rejected.
func TestValidateRejectsNegativeSodiumConductance(t *testing.T) {
	p := SquidAxon()
	p.GNa = -1.0
	if err := p.Validate(); err == nil {
		t.Errorf("Validate with gNa=-1: got nil error, want error")
	}
}

// TestValidateRejectsNegativeLeakConductance checks that a negative
// leak conductance is rejected.
func TestValidateRejectsNegativeLeakConductance(t *testing.T) {
	p := SquidAxon()
	p.GL = -0.5
	if err := p.Validate(); err == nil {
		t.Errorf("Validate with gL=-0.5: got nil error, want error")
	}
}

// TestValidateRejectsAllZeroConductances checks that a membrane with
// every conductance at zero is degenerate and rejected.
func TestValidateRejectsAllZeroConductances(t *testing.T) {
	p := SquidAxon()
	p.GNa = 0
	p.GK = 0
	p.GL = 0
	if err := p.Validate(); err == nil {
		t.Errorf("Validate with all-zero conductances: got nil error, want error")
	}
}

// TestValidateRejectsNilStimulus checks that a missing stimulus is
// reported.
func TestValidateRejectsNilStimulus(t *testing.T) {
	p := SquidAxon()
	p.Stimulus = nil
	if err := p.Validate(); err == nil {
		t.Errorf("Validate with nil stimulus: got nil error, want error")
	}
}

// TestValidateRejectsInvertedPulseWindow checks that a pulse whose
// window is empty is rejected.
func TestValidateRejectsInvertedPulseWindow(t *testing.T) {
	p := SquidAxon()
	p.Stimulus = &Pulse{StartMs: 2, EndMs: 1, Amp: 10}
	if err := p.Validate(); err == nil {
		t.Errorf("Validate with start>end pulse: got nil error, want error")
	}
}

// TestSodiumCurrentIsInwardDuringUpstroke checks the current sign:
// near the upstroke (depolarized V, activated m) the sodium current
// must be inward, i.e. negative with the outward-positive convention,
// and therefore drive the depolarization.
func TestSodiumCurrentIsInwardDuringUpstroke(t *testing.T) {
	p := SquidAxon()
	ina := SodiumCurrent(-20.0, 0.8, 0.4, p)
	if ina >= 0 {
		t.Errorf("sodium current at upstroke = %v uA/cm^2, want < 0 (inward)", ina)
	}
}

// TestPotassiumCurrentIsOutwardDuringRepolarization checks the sign
// of the potassium current at a depolarized voltage with the delayed
// rectifier open.
func TestPotassiumCurrentIsOutwardDuringRepolarization(t *testing.T) {
	p := SquidAxon()
	ik := PotassiumCurrent(30.0, 0.5, p)
	if ik <= 0 {
		t.Errorf("potassium current at +30 mV = %v uA/cm^2, want > 0 (outward)", ik)
	}
}

// TestPulseWaveform checks the rectangular pulse timing: on inside
// the window, off outside.
func TestPulseWaveform(t *testing.T) {
	s := &Pulse{StartMs: 1, EndMs: 3, Amp: 10}
	cases := []struct {
		t    float64
		want float64
	}{
		{0.5, 0},
		{1.0, 10},
		{2.5, 10},
		{3.0, 0},
	}
	for _, c := range cases {
		got := s.CurrentAt(c.t)
		if got != c.want {
			t.Errorf("Pulse.CurrentAt(%v) = %v, want %v", c.t, got, c.want)
		}
	}
}

// TestStepWaveform checks that a step stimulus is off before the
// switch-on time and on afterwards.
func TestStepWaveform(t *testing.T) {
	s := &Step{StartMs: 2, Amp: 7}
	if got := s.CurrentAt(1.0); got != 0 {
		t.Errorf("Step.CurrentAt(1) = %v, want 0", got)
	}
	if got := s.CurrentAt(2.0); got != 7 {
		t.Errorf("Step.CurrentAt(2) = %v, want 7", got)
	}
}

// TestWithAmplitudePreservesShape checks that sweeping the amplitude
// keeps the timing of the stimulus unchanged.
func TestWithAmplitudePreservesShape(t *testing.T) {
	s := &Pulse{StartMs: 0.5, EndMs: 2.0, Amp: 10}
	got := s.WithAmplitude(25).(*Pulse)
	if got.StartMs != 0.5 || got.EndMs != 2.0 {
		t.Errorf("WithAmplitude changed timing: %+v", got)
	}
	if got.Amp != 25 {
		t.Errorf("WithAmplitude amp = %v, want 25", got.Amp)
	}
}

// TestEquilibriumVoltageNearRest checks that the computed resting
// potential of the squid axon model is close to the -65 mV initial
// condition used everywhere else.
func TestEquilibriumVoltageNearRest(t *testing.T) {
	got := EquilibriumVoltage(SquidAxon())
	if math.Abs(got-(-65.0)) > 0.5 {
		t.Errorf("equilibrium voltage = %v mV, want ~-65 mV", got)
	}
}

// TestModelDerivativeAtRestIsSmall checks that at the resting state
// without stimulus the voltage derivative is essentially zero, so the
// initial condition is an equilibrium.
func TestModelDerivativeAtRestIsSmall(t *testing.T) {
	m, err := NewModel(SquidAxon())
	if err != nil {
		t.Fatalf("NewModel: %v", err)
	}
	dv, _, _, _ := m.Derivative(-65.0, 0.052932, 0.596121, 0.317677, 0)
	if math.Abs(dv) > 0.5 {
		t.Errorf("dV/dt at rest = %v mV/ms, want near 0", dv)
	}
}

// TestRestingConductancePositive checks the passive conductance at
// rest is positive and finite.
func TestRestingConductancePositive(t *testing.T) {
	g := RestingConductance(SquidAxon())
	if !(g > 0) {
		t.Errorf("resting conductance = %v, want > 0", g)
	}
}
