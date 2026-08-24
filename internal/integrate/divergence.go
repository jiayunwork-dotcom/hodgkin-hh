package integrate

import (
	"fmt"
	"math"
	"strings"
)

// checkDivergence verifies that the new state is physically sane
// after an integration step. Any non-finite value, a membrane
// potential beyond the absolute bound, or a gate probability far
// outside the unit interval is treated as a sign that the fixed-step
// integration has lost convergence.
func checkDivergence(v, m, h, n, maxAbs float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("integration did not converge: voltage became non-finite (%v mV)", v)
	}
	if math.IsNaN(m) || math.IsNaN(h) || math.IsNaN(n) ||
		math.IsInf(m, 0) || math.IsInf(h, 0) || math.IsInf(n, 0) {
		return fmt.Errorf("integration did not converge: a gate probability became non-finite (m=%v h=%v n=%v)", m, h, n)
	}
	if v > maxAbs || v < -maxAbs {
		return fmt.Errorf(
			"integration did not converge: voltage diverged to %v mV (bound |V| <= %v mV); reduce dt",
			v, maxAbs,
		)
	}
	if m < -0.1 || m > 1.1 || h < -0.1 || h > 1.1 || n < -0.1 || n > 1.1 {
		return fmt.Errorf(
			"integration did not converge: gate probability left the unit interval (m=%v h=%v n=%v)",
			m, h, n,
		)
	}
	return nil
}

// IsConvergenceError reports whether err signals a numerical failure
// of the integration as opposed to a parameter validation failure.
func IsConvergenceError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "did not converge") ||
		(strings.Contains(msg, "more than") && strings.Contains(msg, "steps"))
}
