package webapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestParseTraceRequestDefaults checks that an empty request body
// falls back to the squid axon parameters and the default options.
func TestParseTraceRequestDefaults(t *testing.T) {
	req, err := ParseTraceRequest([]byte(`{}`))
	if err != nil {
		t.Fatalf("ParseTraceRequest: %v", err)
	}
	model, err := req.BuildModel()
	if err != nil {
		t.Fatalf("BuildModel: %v", err)
	}
	if model.P.Cm != 1.0 {
		t.Errorf("default Cm = %v, want 1.0", model.P.Cm)
	}
	if model.P.GNa != 120.0 {
		t.Errorf("default gNa = %v, want 120.0", model.P.GNa)
	}
	if model.P.GK != 36.0 {
		t.Errorf("default gK = %v, want 36.0", model.P.GK)
	}
	if model.P.GL != 0.3 {
		t.Errorf("default gL = %v, want 0.3", model.P.GL)
	}
	opts, err := req.BuildOptions()
	if err != nil {
		t.Fatalf("BuildOptions: %v", err)
	}
	if opts.TEnd != 4.0 {
		t.Errorf("default tEnd = %v, want 4.0", opts.TEnd)
	}
	if opts.DT != 0.01 {
		t.Errorf("default dt = %v, want 0.01", opts.DT)
	}
}

// TestParseTraceRequestInvalidJSON checks that a malformed body is
// reported as an error.
func TestParseTraceRequestInvalidJSON(t *testing.T) {
	if _, err := ParseTraceRequest([]byte(`{not json`)); err == nil {
		t.Errorf("ParseTraceRequest: got nil error, want error")
	}
}

// TestParseTraceRequestZeroCapacitance checks that an explicit zero
// capacitance survives parsing and is rejected by the model builder.
func TestParseTraceRequestZeroCapacitance(t *testing.T) {
	req, err := ParseTraceRequest([]byte(`{"cm":0}`))
	if err != nil {
		t.Fatalf("ParseTraceRequest: %v", err)
	}
	if _, err := req.BuildModel(); err == nil {
		t.Errorf("BuildModel with cm=0: got nil error, want error")
	}
}

// TestParseTraceRequestNegativeConductance checks that a negative
// conductance is rejected by the model builder.
func TestParseTraceRequestNegativeConductance(t *testing.T) {
	req, err := ParseTraceRequest([]byte(`{"gNa":-5}`))
	if err != nil {
		t.Fatalf("ParseTraceRequest: %v", err)
	}
	if _, err := req.BuildModel(); err == nil {
		t.Errorf("BuildModel with gNa=-5: got nil error, want error")
	}
}

// TestParseTraceRequestNonPositiveDuration checks that a non-positive
// window is rejected by the option builder.
func TestParseTraceRequestNonPositiveDuration(t *testing.T) {
	req, err := ParseTraceRequest([]byte(`{"tEndMs":0}`))
	if err != nil {
		t.Fatalf("ParseTraceRequest: %v", err)
	}
	if _, err := req.BuildOptions(); err == nil {
		t.Errorf("BuildOptions with tEndMs=0: got nil error, want error")
	}
}

// TestHandleTraceSuccess checks the happy path of POST /api/trace: a
// spike is detected and the voltage axis is non-empty.
func TestHandleTraceSuccess(t *testing.T) {
	srv := NewServer([]byte(`{}`), nil, 0)
	rec := httptest.NewRecorder()
	body := exampleRequestJSON()
	req := httptest.NewRequest(http.MethodPost, "/api/trace", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var resp TraceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.Ok {
		t.Errorf("ok = false, error = %q", resp.Error)
	}
	if !resp.HasSpike {
		t.Errorf("has_spike = false, want true for the example case")
	}
	if len(resp.VMv) == 0 {
		t.Errorf("v_mV is empty, want samples")
	}
	if len(resp.TMs) != len(resp.VMv) {
		t.Errorf("t_ms (%d) and v_mV (%d) not aligned", len(resp.TMs), len(resp.VMv))
	}
}

// TestHandleTraceInvalidParameter checks that an illegal parameter
// produces an error JSON body, not a crash or a silent success.
func TestHandleTraceInvalidParameter(t *testing.T) {
	srv := NewServer([]byte(`{}`), nil, 0)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/trace", strings.NewReader(`{"cm":0}`))
	req.Header.Set("Content-Type", "application/json")
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (error is carried in the body)", rec.Code)
	}
	var resp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Ok {
		t.Errorf("ok = true, want false")
	}
	if resp.Error == "" {
		t.Errorf("error is empty, want a message")
	}
}

// TestHandleTraceMalformedBody checks that a non-JSON body yields an
// error response.
func TestHandleTraceMalformedBody(t *testing.T) {
	srv := NewServer([]byte(`{}`), nil, 0)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/trace", strings.NewReader(`oops`))
	srv.Handler().ServeHTTP(rec, req)
	var resp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Ok {
		t.Errorf("ok = true, want false")
	}
}

// TestHandleTraceMethodNotAllowed checks that a GET on the trace
// endpoint is rejected.
func TestHandleTraceMethodNotAllowed(t *testing.T) {
	srv := NewServer([]byte(`{}`), nil, 0)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/trace", nil)
	srv.Handler().ServeHTTP(rec, req)
	var resp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Ok {
		t.Errorf("ok = true, want false")
	}
}

// TestHandleThresholdSuccess checks that the threshold endpoint finds
// the firing level of the example case.
func TestHandleThresholdSuccess(t *testing.T) {
	srv := NewServer([]byte(`{}`), nil, 0)
	rec := httptest.NewRecorder()
	body := `{
		"tEndMs": 4.0, "dtMs": 0.01,
		"stimulus": {"type":"pulse","startMs":0,"endMs":1,"amp":10},
		"scan": {"iMin":0,"iMax":100,"tol":0.05,"targetSpikes":1}
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/threshold", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	srv.Handler().ServeHTTP(rec, req)

	var resp ThresholdResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.Ok {
		t.Fatalf("ok = false, error = %q", resp.Error)
	}
	if !resp.Found {
		t.Errorf("found = false, want true")
	}
	if resp.Threshold < 6.5 || resp.Threshold > 9.0 {
		t.Errorf("threshold = %v uA/cm^2, want between 6.5 and 9.0", resp.Threshold)
	}
	if resp.Trace == nil || !resp.Trace.HasSpike {
		t.Errorf("trace at threshold missing or without spike")
	}
}

// TestHandleExample checks that GET /api/example serves the bundled
// payload.
func TestHandleExample(t *testing.T) {
	example := `{"cm":1.0,"gNa":120.0}`
	srv := NewServer([]byte(example), nil, 0)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/example", nil)
	srv.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"gNa":120.0`) {
		t.Errorf("example body missing gNa: %s", rec.Body.String())
	}
}

// exampleRequestJSON returns a request equivalent to the bundled
// squid-axon case.
func exampleRequestJSON() string {
	return `{
		"cm": 1.0, "gNa": 120.0, "gK": 36.0, "gL": 0.3,
		"eNa": 50.0, "eK": -77.0, "eL": -54.4, "v0": -65.0,
		"temperatureC": 6.3, "tEndMs": 4.0, "dtMs": 0.01,
		"method": "rk4", "spikeThresholdMv": 0.0,
		"stimulus": {"type":"pulse","startMs":0,"endMs":1,"amp":10}
	}`
}
