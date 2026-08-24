package webapi

import (
	"encoding/json"
	"fmt"

	"hodgkin-hh/internal/integrate"
	"hodgkin-hh/internal/membrane"
)

// StimulusRequest is the JSON form of a clamp current waveform. The
// type selects the shape and the remaining fields describe the timing
// and the amplitude.
type StimulusRequest struct {
	Type    string  `json:"type"`
	StartMs float64 `json:"startMs"`
	EndMs   float64 `json:"endMs"`
	Amp     float64 `json:"amp"`
}

// TraceRequest is the JSON body accepted by POST /api/trace and by
// the -trace command line flag. Every physical parameter is a pointer
// so that an omitted field falls back to the bundled squid axon
// default while an explicit zero is preserved and rejected by
// validation.
type TraceRequest struct {
	Cm                *float64         `json:"cm"`
	GNa               *float64         `json:"gNa"`
	GK                *float64         `json:"gK"`
	GL                *float64         `json:"gL"`
	ENa               *float64         `json:"eNa"`
	EK                *float64         `json:"eK"`
	EL                *float64         `json:"eL"`
	V0                *float64         `json:"v0"`
	TemperatureC      *float64         `json:"temperatureC"`
	TEndMs            *float64         `json:"tEndMs"`
	DtMs              *float64         `json:"dtMs"`
	Method            string           `json:"method"`
	SpikeThresholdMv  *float64         `json:"spikeThresholdMv"`
	Stimulus          *StimulusRequest `json:"stimulus"`
}

// ScanRequest is the optional sweep description of POST
// /api/threshold.
type ScanRequest struct {
	IMin         *float64 `json:"iMin"`
	IMax         *float64 `json:"iMax"`
	Tol          *float64 `json:"tol"`
	TargetSpikes *int     `json:"targetSpikes"`
	MaxIter      *int     `json:"maxIter"`
}

// ThresholdRequest is the JSON body accepted by POST /api/threshold.
// It carries a TraceRequest plus the amplitude scan.
type ThresholdRequest struct {
	TraceRequest
	Scan *ScanRequest `json:"scan"`
}

// ParseTraceRequest decodes a trace request body into a request
// value. The body must be a single JSON object.
func ParseTraceRequest(body []byte) (*TraceRequest, error) {
	if len(body) == 0 {
		return nil, fmt.Errorf("empty request body")
	}
	var req TraceRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, fmt.Errorf("invalid JSON body: %v", err)
	}
	return &req, nil
}

// ParseThresholdRequest decodes a threshold request body.
func ParseThresholdRequest(body []byte) (*ThresholdRequest, error) {
	if len(body) == 0 {
		return nil, fmt.Errorf("empty request body")
	}
	var req ThresholdRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, fmt.Errorf("invalid JSON body: %v", err)
	}
	return &req, nil
}

// BuildModel converts the request into a validated membrane model,
// applying the squid axon defaults for any omitted field.
func (r *TraceRequest) BuildModel() (*membrane.Model, error) {
	base := membrane.SquidAxon()
	p := membrane.Params{
		Cm:       base.Cm,
		GNa:      base.GNa,
		GK:       base.GK,
		GL:       base.GL,
		ENa:      base.ENa,
		EK:       base.EK,
		EL:       base.EL,
		V0:       base.V0,
		TempC:    base.TempC,
		Stimulus: &membrane.Constant{Amp: 0},
	}
	if r.Cm != nil {
		p.Cm = *r.Cm
	}
	if r.GNa != nil {
		p.GNa = *r.GNa
	}
	if r.GK != nil {
		p.GK = *r.GK
	}
	if r.GL != nil {
		p.GL = *r.GL
	}
	if r.ENa != nil {
		p.ENa = *r.ENa
	}
	if r.EK != nil {
		p.EK = *r.EK
	}
	if r.EL != nil {
		p.EL = *r.EL
	}
	if r.V0 != nil {
		p.V0 = *r.V0
	}
	if r.TemperatureC != nil {
		p.TempC = *r.TemperatureC
	}
	if r.Stimulus != nil {
		st, err := buildStimulus(r.Stimulus)
		if err != nil {
			return nil, err
		}
		p.Stimulus = st
	}
	p.GNa = membrane.FlattenGNa(p.GNa)
	return membrane.NewModel(p)
}

// BuildOptions converts the request into integration options. The
// defaults are applied only for fields that were omitted; an explicit
// zero or negative value is preserved so that validation reports it
// instead of silently substituting a default.
func (r *TraceRequest) BuildOptions() (integrate.Options, error) {
	opts := integrate.DefaultOptions()
	if r.TEndMs != nil {
		opts.TEnd = *r.TEndMs
	}
	if r.DtMs != nil {
		opts.DT = *r.DtMs
	}
	if r.SpikeThresholdMv != nil {
		opts.ThresholdMv = *r.SpikeThresholdMv
	}
	if r.Method != "" {
		m, err := integrate.ParseMethod(r.Method)
		if err != nil {
			return opts, err
		}
		opts.Method = m
	}
	if err := opts.Validate(); err != nil {
		return opts, err
	}
	return opts, nil
}

// BuildScan converts the optional scan description into scan options.
// Explicit values are preserved and validated; defaults apply only to
// omitted fields.
func (r *ThresholdRequest) BuildScan() (integrate.ScanOptions, error) {
	scan := integrate.DefaultScanOptions()
	if r.Scan == nil {
		return scan, nil
	}
	if r.Scan.IMin != nil {
		scan.IMin = *r.Scan.IMin
	}
	if r.Scan.IMax != nil {
		scan.IMax = *r.Scan.IMax
	}
	if r.Scan.Tol != nil {
		scan.Tol = *r.Scan.Tol
	}
	if r.Scan.TargetSpikes != nil {
		scan.TargetSpikes = *r.Scan.TargetSpikes
	}
	if r.Scan.MaxIter != nil {
		scan.MaxIter = *r.Scan.MaxIter
	}
	if err := scan.Validate(); err != nil {
		return scan, err
	}
	return scan, nil
}

func buildStimulus(s *StimulusRequest) (membrane.Stimulus, error) {
	switch s.Type {
	case "pulse":
		return &membrane.Pulse{StartMs: s.StartMs, EndMs: s.EndMs, Amp: s.Amp}, nil
	case "step":
		return &membrane.Step{StartMs: s.StartMs, Amp: s.Amp}, nil
	case "constant":
		return &membrane.Constant{Amp: s.Amp}, nil
	case "":
		return nil, fmt.Errorf("stimulus.type is required (pulse, step or constant)")
	default:
		return nil, fmt.Errorf("unknown stimulus type %q (want pulse, step or constant)", s.Type)
	}
}
