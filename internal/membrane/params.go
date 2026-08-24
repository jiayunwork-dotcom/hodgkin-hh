package membrane

// Params collects every physical quantity needed to integrate the
// Hodgkin-Huxley equations for one membrane patch.
//
// Units follow the classic 1952 convention: voltages in millivolts,
// conductances in mS/cm^2, currents in uA/cm^2, capacitance in
// uF/cm^2 and time in milliseconds.
type Params struct {
	// Cm is the membrane capacitance per unit area.
	Cm float64

	// GNa, GK and GL are the maximum sodium, potassium and leak
	// conductances.
	GNa float64
	GK  float64
	GL  float64

	// ENa, EK and EL are the reversal potentials of the three ionic
	// currents.
	ENa float64
	EK  float64
	EL  float64

	// V0 is the initial membrane potential at t = 0.
	V0 float64

	// TempC is the membrane temperature used for the Q10 correction
	// of the gate rates.
	TempC float64

	// Stimulus is the injected clamp current waveform.
	Stimulus Stimulus
}

// Default sets every physical parameter to the standard squid giant
// axon values from Hodgkin and Huxley (1952). It is the base for the
// bundled example and for any request that omits a field.
func Default() Params {
	return Params{
		Cm:       1.0,
		GNa:      120.0,
		GK:       36.0,
		GL:       0.3,
		ENa:      50.0,
		EK:       -77.0,
		EL:       -54.4,
		V0:       -65.0,
		TempC:    6.3,
		Stimulus: &Constant{Amp: 0.0},
	}
}

// With returns a copy of the parameters with the given stimulus
// attached. It leaves the receiver untouched.
func (p Params) With(st Stimulus) Params {
	p.Stimulus = st
	return p
}

// RestingCurrent returns the net ionic current at the resting gates.
// A negative value means the membrane is being depolarized, a
// positive value means it is being hyperpolarized.
func (p Params) RestingCurrent() float64 {
	m := 0.052932
	h := 0.596121
	n := 0.317677
	return TotalIonicCurrent(p.V0, m, h, n, p)
}
