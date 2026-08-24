package webapi

import "hodgkin-hh/internal/integrate"

// TraceResponse is the JSON payload returned by POST /api/trace. The
// arrays t_ms, v_mV, m, h, n and i_stim are aligned sample by sample
// so the frontend can draw the membrane potential curve directly from
// the returned numbers.
type TraceResponse struct {
	Ok            bool     `json:"ok"`
	Error         string   `json:"error,omitempty"`
	Method        string   `json:"method,omitempty"`
	DtMs          float64  `json:"dt_ms,omitempty"`
	Steps         int      `json:"steps,omitempty"`
	TMs           []float64 `json:"t_ms,omitempty"`
	VMv           []float64 `json:"v_mV,omitempty"`
	M             []float64 `json:"m,omitempty"`
	H             []float64 `json:"h,omitempty"`
	N             []float64 `json:"n,omitempty"`
	IStim         []float64 `json:"i_stim,omitempty"`
	HasSpike      bool     `json:"has_spike"`
	SpikeCount    int      `json:"spike_count"`
	CrossingTimes []float64 `json:"crossing_times_ms,omitempty"`
	PeakMv        float64  `json:"peak_mV,omitempty"`
	OvershootMv   float64  `json:"overshoot_mV,omitempty"`
	RestingMv     float64  `json:"resting_mV,omitempty"`
	InitialMv     float64  `json:"initial_mV,omitempty"`
	FinalMv       float64  `json:"final_mV,omitempty"`
}

// ThresholdResponse is the JSON payload returned by POST
// /api/threshold. When a firing amplitude exists inside the scan
// range, found is true and threshold_uA_cm2 is the smallest tested
// amplitude that produced the target spike count. The trace field
// carries the full time course at that amplitude.
type ThresholdResponse struct {
	Ok                 bool           `json:"ok"`
	Error              string         `json:"error,omitempty"`
	Found              bool           `json:"found"`
	Threshold          float64        `json:"threshold_uA_cm2,omitempty"`
	SpikesAtThreshold  int            `json:"spikes_at_threshold,omitempty"`
	ScanIterations     int            `json:"scan_iterations,omitempty"`
	Trace              *TraceResponse `json:"trace,omitempty"`
}

// ErrorResponse is the minimal JSON body used for requests that fail
// before any simulation is attempted.
type ErrorResponse struct {
	Ok    bool   `json:"ok"`
	Error string `json:"error"`
}

// fromTrace converts a solver trace into a wire response, optionally
// subsampling the time course to keep the payload bounded.
func fromTrace(t *integrate.Trace, maxPoints int) *TraceResponse {
	if t == nil {
		return nil
	}
	if maxPoints > 0 {
		step := (len(t.Samples) + maxPoints - 1) / maxPoints
		t = t.SubSample(step)
	}
	return &TraceResponse{
		Ok:            true,
		Method:        t.Method.String(),
		DtMs:          t.DT,
		Steps:         t.Steps,
		TMs:           t.TMs(),
		VMv:           t.VMV(),
		M:             t.GateM(),
		H:             t.GateH(),
		N:             t.GateN(),
		IStim:         t.StimulusTimeCourse(),
		HasSpike:      t.HasSpike,
		SpikeCount:    t.Spikes,
		CrossingTimes: t.CrossingTimesMs,
		PeakMv:        t.PeakMv,
		OvershootMv:   t.OvershootMv,
		RestingMv:     t.RestingMv,
		InitialMv:     t.InitialMv,
		FinalMv:       t.FinalMv,
	}
}
