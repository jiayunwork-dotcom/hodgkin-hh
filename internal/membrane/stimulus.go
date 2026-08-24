package membrane

import "fmt"

// Stimulus describes the injected clamp current Istim(t) in uA/cm^2.
// The implementations are time based and must be safe to evaluate at
// any non-negative time.
type Stimulus interface {
	// Type returns a short identifier such as "pulse", "step" or
	// "constant".
	Type() string

	// CurrentAt returns the injected current at time t (ms).
	CurrentAt(t float64) float64

	// WithAmplitude returns a copy of the stimulus whose amplitude
	// has been replaced by amp. It is used by the threshold scan to
	// sweep the stimulus strength while keeping the shape and
	// timing fixed.
	WithAmplitude(amp float64) Stimulus

	// Validate checks that the stimulus description is well formed.
	Validate() error
}

// Pulse is a rectangular clamp current that is on between StartMs and
// EndMs and zero outside that window.
type Pulse struct {
	StartMs float64
	EndMs   float64
	Amp     float64
}

// Type returns "pulse".
func (s *Pulse) Type() string { return "pulse" }

// CurrentAt returns the amplitude inside the active window and zero
// otherwise.
func (s *Pulse) CurrentAt(t float64) float64 {
	if t >= s.StartMs && t < s.EndMs {
		return s.Amp
	}
	return 0.0
}

// WithAmplitude returns a copy of the pulse with a new amplitude.
func (s *Pulse) WithAmplitude(amp float64) Stimulus {
	return &Pulse{StartMs: s.StartMs, EndMs: s.EndMs, Amp: amp}
}

// Validate rejects a pulse whose window is empty or whose amplitude
// is not finite.
func (s *Pulse) Validate() error {
	if s.EndMs <= s.StartMs {
		return fmt.Errorf("pulse window must satisfy start < end: [%v, %v]", s.StartMs, s.EndMs)
	}
	if s.StartMs < 0 {
		return fmt.Errorf("pulse start must be non-negative: got %v", s.StartMs)
	}
	if isNaNOrInf(s.Amp) {
		return fmt.Errorf("pulse amplitude must be finite: got %v", s.Amp)
	}
	return nil
}

// Step is a clamp current that switches on at StartMs and stays on
// until the end of the simulation.
type Step struct {
	StartMs float64
	Amp     float64
}

// Type returns "step".
func (s *Step) Type() string { return "step" }

// CurrentAt returns the amplitude for t >= StartMs and zero before.
func (s *Step) CurrentAt(t float64) float64 {
	if t >= s.StartMs {
		return s.Amp
	}
	return 0.0
}

// WithAmplitude returns a copy of the step with a new amplitude.
func (s *Step) WithAmplitude(amp float64) Stimulus {
	return &Step{StartMs: s.StartMs, Amp: amp}
}

// Validate rejects a step with a negative switch-on time or a
// non-finite amplitude.
func (s *Step) Validate() error {
	if s.StartMs < 0 {
		return fmt.Errorf("step start must be non-negative: got %v", s.StartMs)
	}
	if isNaNOrInf(s.Amp) {
		return fmt.Errorf("step amplitude must be finite: got %v", s.Amp)
	}
	return nil
}

// Constant is a clamp current that is applied unchanged at every
// instant of the simulation.
type Constant struct {
	Amp float64
}

// Type returns "constant".
func (s *Constant) Type() string { return "constant" }

// CurrentAt always returns the amplitude.
func (s *Constant) CurrentAt(t float64) float64 { return s.Amp }

// WithAmplitude returns a copy of the constant current with a new
// amplitude.
func (s *Constant) WithAmplitude(amp float64) Stimulus {
	return &Constant{Amp: amp}
}

// Validate rejects a non-finite amplitude.
func (s *Constant) Validate() error {
	if isNaNOrInf(s.Amp) {
		return fmt.Errorf("constant amplitude must be finite: got %v", s.Amp)
	}
	return nil
}
