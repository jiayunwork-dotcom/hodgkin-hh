// Package membrane defines the physical model of a patch of excitable
// membrane following the Hodgkin-Huxley equations.
//
// The state of the membrane is described by the transmembrane
// potential V (mV) and the three gate open probabilities m, h and n.
// The membrane current balance is
//
//	Cm * dV/dt = -INa - IK - IL + Istim
//
// with
//
//	INa = gNa * m^3 * h * (V - ENa)
//	IK  = gK  * n^4 * (V - EK)
//	IL  = gL  * (V - EL)
//
// All conductances are in mS/cm^2, currents in uA/cm^2 and the
// capacitance in uF/cm^2, so time is expressed in milliseconds.
//
// The package owns the parameter types, the validation rules, the
// stimulus model and the ODE right-hand side. It intentionally does
// not perform any integration; the integrator lives in the integrate
// package and receives a Model to advance.
package membrane
