// Package kinetics implements the Hodgkin-Huxley gating kinetics for
// the three channel gates m, h and n.
//
// The rate equations are the classic coefficients published by
// Hodgkin and Huxley in 1952 for the squid giant axon at 6.3 C. All
// voltages are expressed in millivolts and all rates are per
// millisecond. The package exposes the alpha/beta functions, the
// steady-state values, the time constants, the gate ODE right-hand
// sides and an optional Q10 temperature correction.
//
// The membrane potential convention used throughout the module is
// V = Vm - Vrest with all reversal potentials given in absolute
// millivolts, matching the classic HH paper.
package kinetics

// BaseTempC is the reference temperature of the original 1952
// measurements. The Q10 correction is applied relative to this
// temperature.
const BaseTempC = 6.3

// Q10 is the standard factor used for the HH temperature correction.
const Q10 = 3.0
