package integrate

import (
	"fmt"

	"hodgkin-hh/internal/membrane"
)

// ScanOptions controls the current amplitude search for the threshold
// endpoint.
type ScanOptions struct {
	// IMin is the low end of the amplitude scan in uA/cm^2. It must
	// be below threshold, otherwise the search range is ill posed.
	IMin float64

	// IMax is the high end of the amplitude scan in uA/cm^2. It
	// must elicit at least TargetSpikes spikes.
	IMax float64

	// Tol is the amplitude tolerance in uA/cm^2. The search stops
	// once the bracketing interval is narrower than this.
	Tol float64

	// TargetSpikes is the spike count that defines "fired". The
	// default is one.
	TargetSpikes int

	// MaxIter caps the number of binary search evaluations.
	MaxIter int
}

// DefaultScanOptions returns a scan over 0 to 100 uA/cm^2 with a
// 0.05 uA/cm^2 tolerance.
func DefaultScanOptions() ScanOptions {
	return ScanOptions{
		IMin:         0.0,
		IMax:         100.0,
		Tol:          0.05,
		TargetSpikes: 1,
		MaxIter:      40,
	}
}

// WithDefaults fills zero-valued fields with the defaults.
func (s ScanOptions) WithDefaults() ScanOptions {
	d := DefaultScanOptions()
	if s.Tol <= 0 {
		s.Tol = d.Tol
	}
	if s.TargetSpikes <= 0 {
		s.TargetSpikes = d.TargetSpikes
	}
	if s.MaxIter <= 0 {
		s.MaxIter = d.MaxIter
	}
	return s
}

// Validate checks the scan range.
func (s ScanOptions) Validate() error {
	if s.IMin > s.IMax {
		return fmt.Errorf("scan range invalid: iMin (%v) > iMax (%v)", s.IMin, s.IMax)
	}
	if s.Tol <= 0 {
		return fmt.Errorf("scan tolerance must be positive: got %v", s.Tol)
	}
	if s.TargetSpikes <= 0 {
		return fmt.Errorf("targetSpikes must be positive: got %v", s.TargetSpikes)
	}
	return nil
}

// ThresholdResult is the outcome of a threshold scan.
type ThresholdResult struct {
	// Found is true when a firing amplitude was located inside the
	// scan range.
	Found bool

	// Threshold is the smallest amplitude tested that reached the
	// target spike count.
	Threshold float64

	// SpikesAtThreshold is the spike count at that amplitude.
	SpikesAtThreshold int

	// Iterations is the number of simulations executed.
	Iterations int

	// Trace is the trace at the found threshold.
	Trace *Trace
}

// FindThreshold locates the smallest clamp amplitude that elicits the
// target number of spikes, using binary search over the amplitude of
// the model's attached stimulus. The stimulus shape and timing are
// kept fixed; only the amplitude is swept.
//
// The low end of the range must be subthreshold (or the scan is
// considered ill posed and an error is returned). The high end must
// fire; if it does not, Found is false and no threshold exists inside
// the requested range.
func FindThreshold(m *membrane.Model, opts Options, scan ScanOptions) (*ThresholdResult, error) {
	if m == nil {
		return nil, fmt.Errorf("nil membrane model")
	}
	opts = opts.WithDefaults()
	if err := opts.Validate(); err != nil {
		return nil, err
	}
	scan = scan.WithDefaults()
	if err := scan.Validate(); err != nil {
		return nil, err
	}

	sim := func(amp float64) (*Trace, error) {
		m.SetStimulusAmplitude(amp)
		solver, err := NewSolver(m, opts)
		if err != nil {
			return nil, err
		}
		return solver.Integrate()
	}

	lo := scan.IMin
	hi := scan.IMax

	loTrace, err := sim(lo)
	if err != nil {
		return nil, err
	}
	iter := 1
	if loTrace.Spikes >= scan.TargetSpikes {
		return nil, fmt.Errorf(
			"scan range invalid: iMin=%v uA/cm^2 already fires %d spikes (need below %d)",
			lo, loTrace.Spikes, scan.TargetSpikes,
		)
	}

	hiTrace, err := sim(hi)
	if err != nil {
		return nil, err
	}
	iter++
	if hiTrace.Spikes < scan.TargetSpikes {
		return &ThresholdResult{Found: false, Threshold: 0, Iterations: iter, Trace: hiTrace}, nil
	}

	for iter < scan.MaxIter && hi-lo > scan.Tol {
		mid := (lo + hi) / 2.0
		midTrace, err := sim(mid)
		if err != nil {
			return nil, err
		}
		iter++
		if midTrace.Spikes >= scan.TargetSpikes {
			hi = mid
			hiTrace = midTrace
		} else {
			lo = mid
		}
	}

	return &ThresholdResult{
		Found:             true,
		Threshold:         hi,
		SpikesAtThreshold: hiTrace.Spikes,
		Iterations:        iter,
		Trace:             hiTrace,
	}, nil
}
