package membrane

import (
	"errors"
	"fmt"
)

// ValidationError is returned whenever a parameter set is
// physically impossible or a requested experiment is ill posed. The
// message is safe to surface to the caller, either on the command
// line or in an API error body.
type ValidationError struct {
	Reason string
}

func (e *ValidationError) Error() string {
	return e.Reason
}

func invalid(format string, args ...any) error {
	return &ValidationError{Reason: fmt.Sprintf(format, args...)}
}

// IsValidationError reports whether err is a parameter validation
// failure as opposed to a numerical failure such as non-convergence.
func IsValidationError(err error) bool {
	var ve *ValidationError
	return errors.As(err, &ve)
}

// Validate checks the physical sanity of the parameters. The
// following conditions produce an error:
//
//   - the capacitance Cm must be strictly positive
//   - the three conductances must be non-negative
//   - the stimulus must be present and valid
//   - the reversal potentials must be finite
//   - the temperature must be physically plausible
//
// A zero capacitance makes the voltage jump discontinuously and the
// integration problem degenerates; negative conductances violate
// passivity. Both cases are rejected before any integration starts.
func (p Params) Validate() error {
	if p.Cm <= 0.0 {
		return invalid("Cm must be positive (uF/cm^2): got %v", p.Cm)
	}
	if p.GNa < 0.0 {
		return invalid("gNa must be non-negative (mS/cm^2): got %v", p.GNa)
	}
	if p.GK < 0.0 {
		return invalid("gK must be non-negative (mS/cm^2): got %v", p.GK)
	}
	if p.GL < 0.0 {
		return invalid("gL must be non-negative (mS/cm^2): got %v", p.GL)
	}
	if p.GNa == 0.0 && p.GK == 0.0 && p.GL == 0.0 {
		return invalid("at least one conductance must be non-zero")
	}
	if isNaNOrInf(p.ENa) {
		return invalid("eNa must be finite: got %v", p.ENa)
	}
	if isNaNOrInf(p.EK) {
		return invalid("eK must be finite: got %v", p.EK)
	}
	if isNaNOrInf(p.EL) {
		return invalid("eL must be finite: got %v", p.EL)
	}
	if isNaNOrInf(p.V0) {
		return invalid("v0 must be finite: got %v", p.V0)
	}
	if p.TempC < -50.0 || p.TempC > 60.0 {
		return invalid("temperature out of plausible range: got %v C", p.TempC)
	}
	if p.Stimulus == nil {
		return invalid("stimulus is required")
	}
	return p.Stimulus.Validate()
}

func isNaNOrInf(v float64) bool {
	return v != v || v > 1e18 || v < -1e18
}
