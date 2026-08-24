// Package integrate advances the Hodgkin-Huxley membrane model over
// time with a fixed step size and reports whether action potentials
// were emitted.
//
// The solver keeps the time step fixed for the whole run, as required
// for reproducible traces. Two integrators are provided: an explicit
// forward Euler method and the classical fourth-order Runge-Kutta
// method. The default is RK4, which tracks the fast sodium upstroke
// more accurately at a given step size.
//
// An action potential is defined by a rising crossing of a fixed
// voltage threshold. The default threshold is 0 mV: whenever V climbs
// through zero from below a spike is counted. The crossing test is
// purely numeric, so there is no need to eyeball the trace.
//
// The integration fails with an error when the solution diverges
// (non-finite values or a voltage magnitude beyond a hard bound) or
// when the requested simulation would exceed the maximum step count.
// Both conditions surface as explicit errors instead of silent
// truncation.
package integrate
