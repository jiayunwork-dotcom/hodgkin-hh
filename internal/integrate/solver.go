package integrate

import (
	"fmt"

	"hodgkin-hh/internal/membrane"
)

// derivFunc is the signature of the model right-hand side used by the
// integrator.
type derivFunc func(v, m, h, n, t float64) (dv, dm, dh, dn float64)

// Solver integrates one membrane model over the requested time
// window. It is constructed once and may be reused, although the
// simulation itself is not cached.
type Solver struct {
	model *membrane.Model
	opts  Options
}

// NewSolver validates the options and builds a solver for the model.
func NewSolver(m *membrane.Model, opts Options) (*Solver, error) {
	opts = opts.WithDefaults()
	if err := opts.Validate(); err != nil {
		return nil, err
	}
	if m == nil {
		return nil, fmt.Errorf("nil membrane model")
	}
	return &Solver{model: m, opts: opts}, nil
}

// Model exposes the model attached to the solver.
func (s *Solver) Model() *membrane.Model { return s.model }

// Options exposes the normalized integration options.
func (s *Solver) Options() Options { return s.opts }

// Integrate runs the fixed-step simulation and returns the complete
// trace. A divergence error is returned when the voltage leaves the
// physical range or a state variable becomes non-finite; a step count
// error is returned when the requested window would need more steps
// than the configured cap.
func (s *Solver) Integrate() (*Trace, error) {
	m := s.model
	opts := s.opts
	deriv := func(v, mg, hg, ng, t float64) (float64, float64, float64, float64) {
		return m.Derivative(v, mg, hg, ng, t)
	}

	v0, g0 := m.InitialState()
	v, mg, hg, ng := v0, g0.M, g0.H, g0.N

	estimate := int(opts.TEnd/opts.DT) + 2
	if estimate > opts.MaxSteps {
		estimate = opts.MaxSteps
	}
	samples := make([]Sample, 0, estimate)
	samples = append(samples, Sample{T: 0, V: v, M: mg, H: hg, N: ng, IStim: m.P.Stimulus.CurrentAt(0)})

	det := newSpikeDetector(opts.ThresholdMv, v0)
	t := 0.0
	steps := 0
	for t < opts.TEnd-1e-12 {
		dt := opts.DT
		if t+dt > opts.TEnd {
			dt = opts.TEnd - t
		}
		if dt <= 0 {
			break
		}

		nv, nm, nh, nn := step(opts.Method, deriv, v, mg, hg, ng, t, dt)

		steps++
		if steps > opts.MaxSteps {
			return nil, flattenConvErr(fmt.Errorf(
				"integration did not converge: window needs more than %d steps (tEnd=%v ms, dt=%v ms)",
				opts.MaxSteps, opts.TEnd, opts.DT,
			))
		}
		if err := checkDivergence(nv, nm, nh, nn, opts.MaxAbsVoltage); err != nil {
			return nil, flattenConvErr(err)
		}

		next := t + dt
		det.Observe(next, nv)
		v, mg, hg, ng = nv, nm, nh, nn
		t = next
		samples = append(samples, Sample{T: t, V: v, M: mg, H: hg, N: ng, IStim: m.P.Stimulus.CurrentAt(t)})
	}

	rest := membrane.EquilibriumVoltage(m.P)
	trace := &Trace{
		Samples:        samples,
		Method:         opts.Method,
		DT:             opts.DT,
		TEnd:           t,
		Steps:          steps,
		ThresholdMv:    opts.ThresholdMv,
		RestingMv:      rest,
		InitialMv:      v0,
		FinalMv:        v,
		HasSpike:       det.Count() > 0,
		Spikes:         det.Count(),
		CrossingTimesMs: det.Crossings(),
	}
	trace.PeakMv, trace.PeakTimeMs = computePeak(samples)
	trace.OvershootMv = trace.PeakMv - opts.ThresholdMv
	if trace.OvershootMv < 0 {
		trace.OvershootMv = 0
	}
	return trace, nil
}

// computePeak scans the samples for the maximum voltage and the time
// at which it occurs.
func computePeak(samples []Sample) (peak, tPeak float64) {
	if len(samples) == 0 {
		return 0, 0
	}
	peak = samples[0].V
	tPeak = samples[0].T
	for _, s := range samples {
		if s.V > peak {
			peak = s.V
			tPeak = s.T
		}
	}
	return peak, tPeak
}
