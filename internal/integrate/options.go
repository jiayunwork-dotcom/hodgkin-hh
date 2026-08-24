package integrate

import "fmt"

// DefaultThresholdMv is the voltage that a rising V must cross for an
// action potential to be counted. The value 0 mV is the standard
// "overshoot" level of the Hodgkin-Huxley model.
const DefaultThresholdMv = 0.0

// DefaultMaxAbsVoltage is the magnitude beyond which the solution is
// considered divergent. Physiological voltages stay between roughly
// -100 mV and +60 mV, so a crossing of 1000 mV is unambiguous.
const DefaultMaxAbsVoltage = 1000.0

// DefaultMaxSteps caps the number of integration steps. It guards
// against pathological requests such as a nanosecond step over a huge
// time window.
const DefaultMaxSteps = 2_000_000

// Options controls the fixed-step integration of a membrane model.
type Options struct {
	// TEnd is the end time of the simulation in milliseconds.
	TEnd float64

	// DT is the fixed integration step in milliseconds.
	DT float64

	// Method selects the integrator, Euler or RK4.
	Method Method

	// ThresholdMv is the spike detection threshold. A rising
	// crossing of this level counts as an action potential.
	ThresholdMv float64

	// MaxAbsVoltage is the divergence bound on |V|.
	MaxAbsVoltage float64

	// MaxSteps is the hard cap on integration steps.
	MaxSteps int
}

// DefaultOptions returns the standard integration configuration used
// by the example case: RK4, a 4 ms window and a 0.01 ms step.
func DefaultOptions() Options {
	return Options{
		TEnd:          4.0,
		DT:            0.01,
		Method:        MethodRK4,
		ThresholdMv:   DefaultThresholdMv,
		MaxAbsVoltage: DefaultMaxAbsVoltage,
		MaxSteps:      DefaultMaxSteps,
	}
}

// WithDefaults fills any zero-valued field with the default
// configuration. Method zero is the Euler constant so the Method
// field is only replaced when the caller passed an invalid value.
func (o Options) WithDefaults() Options {
	d := DefaultOptions()
	if o.TEnd <= 0 {
		o.TEnd = d.TEnd
	}
	if o.DT <= 0 {
		o.DT = d.DT
	}
	if o.MaxAbsVoltage <= 0 {
		o.MaxAbsVoltage = d.MaxAbsVoltage
	}
	if o.MaxSteps <= 0 {
		o.MaxSteps = d.MaxSteps
	}
	if o.Method != MethodEuler && o.Method != MethodRK4 {
		o.Method = d.Method
	}
	return o
}

// Validate checks the solver options. The simulation window and the
// step must be strictly positive and the step must not exceed the
// window.
func (o Options) Validate() error {
	if o.TEnd <= 0 {
		return fmt.Errorf("tEnd must be positive (ms): got %v", o.TEnd)
	}
	if o.DT <= 0 {
		return fmt.Errorf("dt must be positive (ms): got %v", o.DT)
	}
	if o.DT > o.TEnd+1e-9 {
		return fmt.Errorf("dt (%v ms) must not exceed tEnd (%v ms)", o.DT, o.TEnd)
	}
	if o.Method != MethodEuler && o.Method != MethodRK4 {
		return fmt.Errorf("unknown method: %v", o.Method)
	}
	if o.MaxAbsVoltage <= 0 {
		return fmt.Errorf("maxAbsVoltage must be positive: got %v", o.MaxAbsVoltage)
	}
	if o.MaxSteps <= 0 {
		return fmt.Errorf("maxSteps must be positive: got %v", o.MaxSteps)
	}
	return nil
}
