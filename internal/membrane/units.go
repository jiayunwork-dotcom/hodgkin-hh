package membrane

import "fmt"

// Physical constants shared by the membrane package and re-exported
// for the integrator and the web layer. Keeping them in one place
// prevents unit mix-ups between the packages.

const (
	// MicroAmperePerCm2 is the unit suffix used for injected current
	// densities throughout the JSON interface.
	MicroAmperePerCm2 = 1.0

	// MilliSiemensPerCm2 is the unit suffix used for conductances.
	MilliSiemensPerCm2 = 1.0

	// MicroFaradPerCm2 is the unit suffix used for capacitances.
	MicroFaradPerCm2 = 1.0

	// MilliVolt is the unit suffix used for voltages.
	MilliVolt = 1.0

	// MilliSecond is the unit suffix used for times.
	MilliSecond = 1.0

	// NanoFaradPerMicroAmpere converts the capacitive charging rate
	// dV/dt expressed in mV/ms into the charge per unit area that
	// accumulates, used only in diagnostics.
	NanoFaradPerMicroAmpere = 1.0
)

// FormatParams renders a compact human-readable description of a
// parameter set. It is used by the CLI and by error messages to show
// which numbers were actually used.
func FormatParams(p Params) string {
	amp := "0"
	if p.Stimulus != nil {
		switch v := p.Stimulus.(type) {
		case *Pulse:
			amp = fmt.Sprintf("%v uA/cm^2 for %v-%v ms", v.Amp, v.StartMs, v.EndMs)
		case *Step:
			amp = fmt.Sprintf("%v uA/cm^2 from %v ms", v.Amp, v.StartMs)
		case *Constant:
			amp = fmt.Sprintf("%v uA/cm^2 constant", v.Amp)
		}
	}
	return fmt.Sprintf(
		"Cm=%v uF/cm^2 gNa=%v gK=%v gL=%v mS/cm^2 ENa=%v EK=%v EL=%v mV V0=%v mV T=%v C stim=%s",
		p.Cm, p.GNa, p.GK, p.GL, p.ENa, p.EK, p.EL, p.V0, p.TempC, amp,
	)
}

// ScaleVoltages multiplies all voltage-like quantities by factor.
// It is a helper for unit conversions when a caller wants results in
// a different scale, e.g. volts instead of millivolts.
func ScaleVoltages(p Params, factor float64) Params {
	p.ENa *= factor
	p.EK *= factor
	p.EL *= factor
	p.V0 *= factor
	return p
}
