package integrate

import (
	"fmt"
	"strings"
)

// Summary is a compact, human-readable view of a trace for the CLI
// and for diagnostic messages.
type Summary struct {
	Method         string
	DT             float64
	TEnd           float64
	Steps          int
	HasSpike       bool
	Spikes         int
	PeakMv         float64
	PeakTimeMs     float64
	OvershootMv    float64
	RestingMv      float64
	InitialMv      float64
	FinalMv        float64
	CrossingTimes  []float64
}

// Summarize converts a trace into a Summary.
func Summarize(t *Trace) Summary {
	if t == nil {
		return Summary{}
	}
	return Summary{
		Method:        t.Method.String(),
		DT:            t.DT,
		TEnd:          t.TEnd,
		Steps:         t.Steps,
		HasSpike:      t.HasSpike,
		Spikes:        t.Spikes,
		PeakMv:        t.PeakMv,
		PeakTimeMs:    t.PeakTimeMs,
		OvershootMv:   t.OvershootMv,
		RestingMv:     t.RestingMv,
		InitialMv:     t.InitialMv,
		FinalMv:       t.FinalMv,
		CrossingTimes: append([]float64(nil), t.CrossingTimesMs...),
	}
}

// String renders the summary as a short text block.
func (s Summary) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "method:     %s\n", s.Method)
	fmt.Fprintf(&b, "window:     0 .. %.4g ms (dt = %.4g ms, %d steps)\n", s.TEnd, s.DT, s.Steps)
	fmt.Fprintf(&b, "spikes:     %d (has_spike=%v)\n", s.Spikes, s.HasSpike)
	if len(s.CrossingTimes) > 0 {
		fmt.Fprintf(&b, "crossings:  %.4g ms\n", s.CrossingTimes)
	}
	fmt.Fprintf(&b, "peak:       %.3f mV at %.3f ms\n", s.PeakMv, s.PeakTimeMs)
	fmt.Fprintf(&b, "overshoot:  %.3f mV above threshold\n", s.OvershootMv)
	fmt.Fprintf(&b, "voltage:    initial %.3f mV -> final %.3f mV (rest %.3f mV)\n",
		s.InitialMv, s.FinalMv, s.RestingMv)
	return b.String()
}

// ReturnedToRest reports whether the final voltage of the trace lies
// within tol mV of the resting potential. It is the numeric way to
// check that the membrane came back to its resting state after the
// stimulus was removed.
func ReturnedToRest(t *Trace, tol float64) bool {
	if t == nil {
		return false
	}
	if tol < 0 {
		tol = -tol
	}
	diff := t.FinalMv - t.RestingMv
	if diff < 0 {
		diff = -diff
	}
	return diff <= tol
}
