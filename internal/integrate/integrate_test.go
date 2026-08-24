package integrate

import (
	"math"
	"testing"

	"hodgkin-hh/internal/membrane"
)

// mustTrace integrates a model with the given options and fails the
// test on any error.
func mustTrace(t *testing.T, m *membrane.Model, opts Options) *Trace {
	t.Helper()
	s, err := NewSolver(m, opts)
	if err != nil {
		t.Fatalf("NewSolver: %v", err)
	}
	trace, err := s.Integrate()
	if err != nil {
		t.Fatalf("Integrate: %v", err)
	}
	return trace
}

// TestSubthresholdNoSpike checks that a clamp pulse below threshold
// produces no action potential and returns to rest.
func TestSubthresholdNoSpike(t *testing.T) {
	m, err := membrane.NewModel(membrane.SquidAxonSubthreshold())
	if err != nil {
		t.Fatalf("NewModel: %v", err)
	}
	opts := DefaultOptions()
	opts.TEnd = 12.0
	trace := mustTrace(t, m, opts)

	if trace.HasSpike {
		t.Errorf("HasSpike = true, want false (5 uA/cm^2 pulse must stay subthreshold)")
	}
	if trace.Spikes != 0 {
		t.Errorf("Spikes = %d, want 0", trace.Spikes)
	}
	diff := math.Abs(trace.FinalMv - trace.RestingMv)
	if diff > 1.5 {
		t.Errorf("|final-rest| = %v mV, want <= 1.5 (electrotonic decay back to rest)", diff)
	}
}

// TestSupraThresholdOvershoot checks that the example 10 uA/cm^2
// pulse fires an action potential with a clear overshoot above the
// 0 mV threshold.
func TestSupraThresholdOvershoot(t *testing.T) {
	m, err := membrane.NewModel(membrane.SquidAxonPulse())
	if err != nil {
		t.Fatalf("NewModel: %v", err)
	}
	opts := DefaultOptions()
	trace := mustTrace(t, m, opts)

	if !trace.HasSpike {
		t.Errorf("HasSpike = false, want true (10 uA/cm^2 pulse must fire)")
	}
	if trace.Spikes != 1 {
		t.Errorf("Spikes = %d, want 1", trace.Spikes)
	}
	if trace.OvershootMv <= 20.0 {
		t.Errorf("overshoot = %v mV, want > 20 (clear overshoot above threshold)", trace.OvershootMv)
	}
	if trace.PeakMv <= 0 {
		t.Errorf("peak = %v mV, want > 0 (above spike threshold)", trace.PeakMv)
	}
	if len(trace.CrossingTimesMs) != 1 {
		t.Errorf("crossing times = %v, want exactly one", trace.CrossingTimesMs)
	}
}

// TestReturnToRestAfterStimulus checks that once the pulse is
// removed the membrane relaxes back to the same resting potential.
func TestReturnToRestAfterStimulus(t *testing.T) {
	m, err := membrane.NewModel(membrane.SquidAxonPulse())
	if err != nil {
		t.Fatalf("NewModel: %v", err)
	}
	opts := DefaultOptions()
	opts.TEnd = 20.0
	trace := mustTrace(t, m, opts)

	if !ReturnedToRest(trace, 1.5) {
		t.Errorf("final %v mV not within 1.5 mV of rest %v mV", trace.FinalMv, trace.RestingMv)
	}
}

// TestStrongerStimulusMoreSpikes checks the cross rule: increasing a
// sustained current increases the number of emitted spikes.
func TestStrongerStimulusMoreSpikes(t *testing.T) {
	mild, err := membrane.NewModel(membrane.SquidAxonSustained(20))
	if err != nil {
		t.Fatalf("NewModel mild: %v", err)
	}
	strong, err := membrane.NewModel(membrane.SquidAxonSustained(40))
	if err != nil {
		t.Fatalf("NewModel strong: %v", err)
	}
	opts := DefaultOptions()
	opts.TEnd = 30.0
	mildTrace := mustTrace(t, mild, opts)
	strongTrace := mustTrace(t, strong, opts)

	if strongTrace.Spikes <= mildTrace.Spikes {
		t.Errorf(
			"spikes at 40 uA/cm^2 = %d, want > %d (spikes at 20 uA/cm^2)",
			strongTrace.Spikes, mildTrace.Spikes,
		)
	}
	if mildTrace.Spikes < 2 {
		t.Errorf("sustained 20 uA/cm^2 should fire repeatedly, got %d spikes", mildTrace.Spikes)
	}
}

// TestGNaNearZeroNoOvershoot checks the cross rule: with the sodium
// conductance collapsed the membrane cannot overshoot, no matter the
// stimulus.
func TestGNaNearZeroNoOvershoot(t *testing.T) {
	m, err := membrane.NewModel(membrane.SquidAxonSodiumDepleted())
	if err != nil {
		t.Fatalf("NewModel: %v", err)
	}
	opts := DefaultOptions()
	trace := mustTrace(t, m, opts)

	if trace.HasSpike {
		t.Errorf("HasSpike = true, want false with gNa ~ 0")
	}
	if trace.PeakMv >= 0 {
		t.Errorf("peak = %v mV, want < 0 (no overshoot without sodium)", trace.PeakMv)
	}
}

// TestSpikeCrossingDetection checks the zero-crossing rule against a
// hand-built waveform: exactly one rising crossing of 0 mV.
func TestSpikeCrossingDetection(t *testing.T) {
	v := []float64{-65, -60, -45, -10, 30, -40, -62}
	got, crossings := CountSpikes(v, 0.1, 0.0)
	if got != 1 {
		t.Errorf("spike count = %d, want 1", got)
	}
	if len(crossings) != 1 {
		t.Errorf("crossing times = %v, want exactly one", crossings)
	}
	wantT := 0.3 + 0.1*(0-(-10))/(30-(-10)) // between sample 3 and 4
	if math.Abs(crossings[0]-wantT) > 1e-9 {
		t.Errorf("crossing time = %v, want %v", crossings[0], wantT)
	}
}

// TestNoCrossingBelowThreshold checks that a waveform that never
// reaches the threshold produces no spike.
func TestNoCrossingBelowThreshold(t *testing.T) {
	v := []float64{-65, -60, -55, -50, -48, -52, -60}
	got, _ := CountSpikes(v, 0.1, 0.0)
	if got != 0 {
		t.Errorf("spike count = %d, want 0", got)
	}
}

// TestNonConvergenceError checks that a diverging integration returns
// an explicit error instead of silently producing garbage.
func TestNonConvergenceError(t *testing.T) {
	p := membrane.SquidAxon()
	p.Stimulus = &membrane.Constant{Amp: 10}
	m, err := membrane.NewModel(p)
	if err != nil {
		t.Fatalf("NewModel: %v", err)
	}
	opts := DefaultOptions()
	opts.TEnd = 100.0
	opts.DT = 10.0
	opts.Method = MethodEuler

	s, err := NewSolver(m, opts)
	if err != nil {
		t.Fatalf("NewSolver: %v", err)
	}
	_, err = s.Integrate()
	if err == nil {
		t.Fatalf("Integrate: got nil error, want divergence error")
	}
	if !IsConvergenceError(err) {
		t.Errorf("error %q not recognized as a convergence failure", err)
	}
}

// TestThresholdScanFindsPulseLevel checks that the amplitude scan
// locates the firing level of the squid axon pulse inside a plausible
// interval.
func TestThresholdScanFindsPulseLevel(t *testing.T) {
	m, err := membrane.NewModel(membrane.SquidAxonPulse())
	if err != nil {
		t.Fatalf("NewModel: %v", err)
	}
	opts := DefaultOptions()
	scan := DefaultScanOptions()
	res, err := FindThreshold(m, opts, scan)
	if err != nil {
		t.Fatalf("FindThreshold: %v", err)
	}
	if !res.Found {
		t.Fatalf("Found = false, want a threshold inside [0, 100] uA/cm^2")
	}
	if res.Threshold < 6.5 || res.Threshold > 9.0 {
		t.Errorf("threshold = %v uA/cm^2, want between 6.5 and 9.0", res.Threshold)
	}
	if res.SpikesAtThreshold < 1 {
		t.Errorf("spikes at threshold = %d, want >= 1", res.SpikesAtThreshold)
	}
}

// TestEulerAndRK4AgreeOnSpike checks that both fixed-step integrators
// report the same qualitative result for the example case.
func TestEulerAndRK4AgreeOnSpike(t *testing.T) {
	base, err := membrane.NewModel(membrane.SquidAxonPulse())
	if err != nil {
		t.Fatalf("NewModel: %v", err)
	}
	for _, method := range []Method{MethodEuler, MethodRK4} {
		opts := DefaultOptions()
		opts.Method = method
		trace := mustTrace(t, base, opts)
		if !trace.HasSpike {
			t.Errorf("%v: HasSpike = false, want true", method)
		}
		if trace.PeakMv < 30 {
			t.Errorf("%v: peak = %v mV, want > 30", method, trace.PeakMv)
		}
	}
}

// TestOptionsRejectNonPositiveDuration checks that a non-positive
// simulation window is rejected.
func TestOptionsRejectNonPositiveDuration(t *testing.T) {
	opts := DefaultOptions()
	opts.TEnd = -1.0
	if err := opts.Validate(); err == nil {
		t.Errorf("Validate with tEnd=-1: got nil error, want error")
	}
	opts = DefaultOptions()
	opts.DT = 0.0
	if err := opts.Validate(); err == nil {
		t.Errorf("Validate with dt=0: got nil error, want error")
	}
}

// TestValidateRejectsBadMethod checks that an unknown method name is
// rejected.
func TestValidateRejectsBadMethod(t *testing.T) {
	if _, err := ParseMethod("leapfrog"); err == nil {
		t.Errorf("ParseMethod(leapfrog): got nil error, want error")
	}
}
