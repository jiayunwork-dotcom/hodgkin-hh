package membrane

import "hodgkin-hh/internal/kinetics"

// Model couples a membrane parameter set with the gating kinetics
// and provides the coupled ODE right-hand side that the integrator
// advances.
type Model struct {
	P Params
}

// NewModel validates the parameters and returns a ready-to-integrate
// model. A nil stimulus is replaced by a zero constant current so
// that an unstimulated membrane can be simulated.
func NewModel(p Params) (*Model, error) {
	if p.Stimulus == nil {
		p.Stimulus = &Constant{Amp: 0}
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return &Model{P: p}, nil
}

// RestState returns the gate probabilities at the resting potential
// stored in the parameters.
func (m *Model) RestState() kinetics.GateState {
	return kinetics.RestGates()
}

// InitialState returns the full initial condition: the starting
// voltage from the parameters and the gates at rest. The resting
// gates are the steady-state values at -65 mV, which match the
// standard HH initialization.
func (m *Model) InitialState() (v float64, g kinetics.GateState) {
	return m.P.V0, kinetics.RestGates()
}

// Derivative evaluates the coupled ODE right-hand side at the given
// state and time. It returns the time derivative of the voltage and
// of the three gates:
//
//	dV/dt = (-INa - IK - IL + Istim) / Cm
//	dm/dt = alphaM(V)*(1-m) - betaM(V)*m
//	dh/dt = alphaH(V)*(1-h) - betaH(V)*h
//	dn/dt = alphaN(V)*(1-n) - betaN(V)*n
//
// The gate rates are evaluated at the model temperature.
func (m *Model) Derivative(v, mg, hg, ng, t float64) (dv, dm, dh, dn float64) {
	ionic := TotalIonicCurrent(v, mg, hg, ng, m.P)
	istim := m.P.Stimulus.CurrentAt(t)
	dv = (-ionic + istim) / m.P.Cm
	r := kinetics.TemperatureRate(v, m.P.TempC)
	dm, dh, dn = kinetics.GateDerivatives(mg, hg, ng, r)
	return dv, dm, dh, dn
}

// StimulusAmplitude reports the amplitude of the current stimulus
// that is currently attached to the model. Every stimulus type
// carries a single amplitude parameter; this accessor keeps the
// threshold scan independent of the concrete stimulus shape.
func (m *Model) StimulusAmplitude() float64 {
	return amplitudeOf(m.P.Stimulus)
}

// SetStimulusAmplitude replaces the amplitude of the attached
// stimulus, keeping its shape and timing. It is the mechanism the
// threshold scan uses to sweep the injected current.
func (m *Model) SetStimulusAmplitude(amp float64) {
	m.P.Stimulus = m.P.Stimulus.WithAmplitude(amp)
}

func amplitudeOf(s Stimulus) float64 {
	switch v := s.(type) {
	case *Pulse:
		return v.Amp
	case *Step:
		return v.Amp
	case *Constant:
		return v.Amp
	default:
		return 0
	}
}
