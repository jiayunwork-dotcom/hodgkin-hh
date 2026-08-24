package integrate

// Sample is one recorded state of the membrane at time T.
type Sample struct {
	T     float64
	V     float64
	M     float64
	H     float64
	N     float64
	IStim float64
}

// Trace is the complete result of one integration: the sampled time
// course of the membrane potential, the gates and the stimulus,
// together with the spike analysis.
type Trace struct {
	// Samples holds one entry per integration step, starting at t=0.
	Samples []Sample

	// Method and DT record how the trace was produced.
	Method Method
	DT     float64

	// TEnd is the final time reached by the integration.
	TEnd float64

	// Steps is the number of integration steps executed.
	Steps int

	// ThresholdMv is the spike detection threshold used.
	ThresholdMv float64

	// HasSpike and Spikes describe the emitted action potentials.
	HasSpike bool
	Spikes   int

	// CrossingTimesMs lists the times at which V rose through the
	// threshold, one entry per spike.
	CrossingTimesMs []float64

	// PeakMv is the maximum voltage reached and PeakTimeMs the time
	// of that maximum.
	PeakMv   float64
	PeakTimeMs float64

	// OvershootMv is how far the peak rose above the threshold.
	// It is zero when no spike occurred.
	OvershootMv float64

	// RestingMv is the equilibrium voltage of the unstimulated
	// membrane at the resting gates.
	RestingMv float64

	// InitialMv and FinalMv are the voltage at t=0 and at the end
	// of the window. A trace that returns to rest satisfies
	// FinalMv ~ RestingMv.
	InitialMv float64
	FinalMv   float64
}

// TMs returns the time axis of the trace.
func (t *Trace) TMs() []float64 {
	out := make([]float64, len(t.Samples))
	for i, s := range t.Samples {
		out[i] = s.T
	}
	return out
}

// VMV returns the membrane potential axis of the trace.
func (t *Trace) VMV() []float64 {
	out := make([]float64, len(t.Samples))
	for i, s := range t.Samples {
		out[i] = s.V
	}
	return out
}

// GateM returns the sodium activation gate time course.
func (t *Trace) GateM() []float64 {
	out := make([]float64, len(t.Samples))
	for i, s := range t.Samples {
		out[i] = s.M
	}
	return out
}

// GateH returns the sodium inactivation gate time course.
func (t *Trace) GateH() []float64 {
	out := make([]float64, len(t.Samples))
	for i, s := range t.Samples {
		out[i] = s.H
	}
	return out
}

// GateN returns the potassium gate time course.
func (t *Trace) GateN() []float64 {
	out := make([]float64, len(t.Samples))
	for i, s := range t.Samples {
		out[i] = s.N
	}
	return out
}

// StimulusTimeCourse returns the injected current sampled on the same
// time grid as the membrane potential.
func (t *Trace) StimulusTimeCourse() []float64 {
	out := make([]float64, len(t.Samples))
	for i, s := range t.Samples {
		out[i] = s.IStim
	}
	return out
}

// SubSample returns a copy of the trace keeping every Nth sample.
// It is used to shrink the payload for long simulations without
// changing the summary statistics.
func (t *Trace) SubSample(n int) *Trace {
	if n <= 1 {
		return t
	}
	out := &Trace{
		Method:          t.Method,
		DT:              t.DT,
		TEnd:            t.TEnd,
		Steps:           t.Steps,
		ThresholdMv:     t.ThresholdMv,
		HasSpike:        t.HasSpike,
		Spikes:          t.Spikes,
		CrossingTimesMs: append([]float64(nil), t.CrossingTimesMs...),
		PeakMv:          t.PeakMv,
		PeakTimeMs:      t.PeakTimeMs,
		OvershootMv:     t.OvershootMv,
		RestingMv:       t.RestingMv,
		InitialMv:       t.InitialMv,
		FinalMv:         t.FinalMv,
	}
	for i := 0; i < len(t.Samples); i += n {
		out.Samples = append(out.Samples, t.Samples[i])
	}
	return out
}
