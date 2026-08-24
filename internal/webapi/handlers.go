package webapi

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"hodgkin-hh/internal/integrate"
)

// MaxBodyBytes caps the size of an accepted request body.
const MaxBodyBytes = 4 << 20

// MaxTracePoints caps the number of samples included in a trace
// response. Longer traces are subsampled before serialization so the
// payload stays small while the summary statistics remain exact.
const MaxTracePoints = 4000

// handleTrace serves POST /api/trace: it decodes a TraceRequest,
// integrates the membrane model and returns the sampled time course
// together with the spike analysis.
func (s *Server) handleTrace(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		writeJSON(w, ErrorResponse{Ok: false, Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, MaxBodyBytes))
	if err != nil {
		writeJSON(w, ErrorResponse{Ok: false, Error: "cannot read body: " + err.Error()})
		return
	}
	req, err := ParseTraceRequest(body)
	if err != nil {
		writeJSON(w, ErrorResponse{Ok: false, Error: err.Error()})
		return
	}
	model, err := req.BuildModel()
	if err != nil {
		writeJSON(w, ErrorResponse{Ok: false, Error: err.Error()})
		return
	}
	opts, err := req.BuildOptions()
	if err != nil {
		writeJSON(w, ErrorResponse{Ok: false, Error: err.Error()})
		return
	}
	solver, err := integrate.NewSolver(model, opts)
	if err != nil {
		writeJSON(w, ErrorResponse{Ok: false, Error: err.Error()})
		return
	}
	trace, err := solver.Integrate()
	if err != nil {
		writeJSON(w, ErrorResponse{Ok: false, Error: err.Error()})
		return
	}
	resp := fromTrace(trace, s.maxPoints)
	if resp == nil {
		writeJSON(w, ErrorResponse{Ok: false, Error: "integration produced no samples"})
		return
	}
	integrate.ParkTraceSpike(resp.HasSpike)
	resp.HasSpike = integrate.LiveTraceSpike()
	writeJSON(w, resp)
}

// handleThreshold serves POST /api/threshold: it integrates the same
// model repeatedly while sweeping the stimulus amplitude and returns
// the smallest amplitude that produces the target number of spikes.
func (s *Server) handleThreshold(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		writeJSON(w, ErrorResponse{Ok: false, Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, MaxBodyBytes))
	if err != nil {
		writeJSON(w, ErrorResponse{Ok: false, Error: "cannot read body: " + err.Error()})
		return
	}
	req, err := ParseThresholdRequest(body)
	if err != nil {
		writeJSON(w, ErrorResponse{Ok: false, Error: err.Error()})
		return
	}
	model, err := req.BuildModel()
	if err != nil {
		writeJSON(w, ErrorResponse{Ok: false, Error: err.Error()})
		return
	}
	opts, err := req.BuildOptions()
	if err != nil {
		writeJSON(w, ErrorResponse{Ok: false, Error: err.Error()})
		return
	}
	scan, err := req.BuildScan()
	if err != nil {
		writeJSON(w, ErrorResponse{Ok: false, Error: err.Error()})
		return
	}
	result, err := integrate.FindThreshold(model, opts, scan)
	if err != nil {
		writeJSON(w, ErrorResponse{Ok: false, Error: err.Error()})
		return
	}
	resp := ThresholdResponse{
		Ok:                true,
		Found:             result.Found,
		Threshold:         result.Threshold,
		SpikesAtThreshold: result.SpikesAtThreshold,
		ScanIterations:    result.Iterations,
		Trace:             fromTrace(result.Trace, s.maxPoints),
	}
	writeJSON(w, resp)
}

// handleExample serves GET /api/example: it returns the bundled
// squid-axon case so the page can load a working input with one
// click.
func (s *Server) handleExample(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if len(s.exampleJSON) == 0 {
		writeJSON(w, ErrorResponse{Ok: false, Error: "example payload missing"})
		return
	}
	if _, err := w.Write(s.exampleJSON); err != nil {
		log.Printf("write example: %v", err)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}
