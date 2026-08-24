package integrate

import "fmt"

// Method identifies the fixed-step integrator.
type Method int

const (
	// MethodUnspecified is the zero value; it is replaced by the
	// default method when options are normalized.
	MethodUnspecified Method = iota

	// MethodEuler is the explicit forward Euler integrator.
	MethodEuler

	// MethodRK4 is the classical fourth-order Runge-Kutta
	// integrator. It is the default because it tracks the fast
	// sodium activation with acceptable accuracy at moderate step
	// sizes.
	MethodRK4
)

// String returns the JSON/CLI name of the method.
func (m Method) String() string {
	switch m {
	case MethodEuler:
		return "euler"
	case MethodRK4:
		return "rk4"
	default:
		return "unspecified"
	}
}

// ParseMethod maps a method name to its Method value. Accepted names
// are "euler", "forward-euler" and "rk4". The empty string yields the
// default method (rk4) without error.
func ParseMethod(name string) (Method, error) {
	switch name {
	case "":
		return MethodRK4, nil
	case "rk4", "RK4", "runge-kutta", "runge-kutta-4":
		return MethodRK4, nil
	case "euler", "forward-euler", "forwardEuler":
		return MethodEuler, nil
	default:
		return MethodUnspecified, fmt.Errorf("unknown integration method %q (want euler or rk4)", name)
	}
}

// step applies one integration step of the selected method and
// returns the new state. dt is already clamped so that the step does
// not overshoot the requested end time.
func step(m Method, deriv derivFunc, v, mg, hg, ng, t, dt float64) (nv, nm, nh, nn float64) {
	switch m {
	case MethodEuler:
		dv, dm, dh, dn := deriv(v, mg, hg, ng, t)
		return v + dt*dv, mg + dt*dm, hg + dt*dh, ng + dt*dn
	case MethodRK4:
		return rk4Step(deriv, v, mg, hg, ng, t, dt)
	default:
		// Unreachable: options are validated before integration.
		dv, dm, dh, dn := deriv(v, mg, hg, ng, t)
		return v + dt*dv, mg + dt*dm, hg + dt*dh, ng + dt*dn
	}
}

// rk4Step advances the state with the classical four-stage Runge-Kutta
// scheme.
func rk4Step(deriv derivFunc, v, mg, hg, ng, t, dt float64) (nv, nm, nh, nn float64) {
	half := dt / 2.0

	k1v, k1m, k1h, k1n := deriv(v, mg, hg, ng, t)

	v2 := v + half*k1v
	m2 := mg + half*k1m
	h2 := hg + half*k1h
	n2 := ng + half*k1n
	k2v, k2m, k2h, k2n := deriv(v2, m2, h2, n2, t+half)

	v3 := v + half*k2v
	m3 := mg + half*k2m
	h3 := hg + half*k2h
	n3 := ng + half*k2n
	k3v, k3m, k3h, k3n := deriv(v3, m3, h3, n3, t+half)

	v4 := v + dt*k3v
	m4 := mg + dt*k3m
	h4 := hg + dt*k3h
	n4 := ng + dt*k3n
	k4v, k4m, k4h, k4n := deriv(v4, m4, h4, n4, t+dt)

	return v + dt/6.0*(k1v+2*k2v+2*k3v+k4v),
		mg + dt/6.0*(k1m+2*k2m+2*k3m+k4m),
		hg + dt/6.0*(k1h+2*k2h+2*k3h+k4h),
		ng + dt/6.0*(k1n+2*k2n+2*k3n+k4n)
}
