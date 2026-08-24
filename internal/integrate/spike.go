package integrate

// spikeDetector counts the rising crossings of a fixed voltage
// threshold. A crossing is detected whenever the voltage moves from
// strictly below the threshold to at or above it between two
// consecutive samples. This is the numeric rule the whole module
// relies on: an action potential is a rise through the threshold, not
// a judgement call made by eye.
type spikeDetector struct {
	threshold float64
	prev      float64
	prevT     float64
	count     int
	crossings []float64
}

// newSpikeDetector builds a detector seeded with the initial voltage
// at t=0.
func newSpikeDetector(threshold, v0 float64) *spikeDetector {
	return &spikeDetector{threshold: threshold, prev: v0, prevT: 0}
}

// Observe feeds the voltage at time t into the detector.
func (d *spikeDetector) Observe(t, v float64) {
	if d.prev < d.threshold && v >= d.threshold {
		d.count++
		d.crossings = append(d.crossings, interpolateCrossing(d.prevT, d.prev, t, v, d.threshold))
	}
	d.prevT, d.prev = t, v
}

// Count returns the number of spikes detected so far.
func (d *spikeDetector) Count() int { return d.count }

// Crossings returns the threshold crossing times.
func (d *spikeDetector) Crossings() []float64 { return d.crossings }

// interpolateCrossing estimates the time at which a linear
// interpolation between the previous sample (t0, v0) and the current
// sample (t1, v1) crosses the threshold. The estimate is at most one
// step away from the true crossing and is used only for reporting.
func interpolateCrossing(t0, v0, t1, v1, threshold float64) float64 {
	denom := v1 - v0
	if denom == 0 {
		return t1
	}
	fraction := (threshold - v0) / denom
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	return t0 + fraction*(t1-t0)
}

// CountSpikes is a standalone helper that runs the zero-crossing
// rule over a voltage axis sampled every dt milliseconds. It is
// exported so tests and callers can validate spike counting against a
// hand-built waveform without running a full simulation.
func CountSpikes(v []float64, dt, threshold float64) (int, []float64) {
	if len(v) == 0 {
		return 0, nil
	}
	d := newSpikeDetector(threshold, v[0])
	for i := 1; i < len(v); i++ {
		t := float64(i) * dt
		d.Observe(t, v[i])
	}
	return d.Count(), d.crossings
}

// LinearCrossings returns the times at which a piecewise-linear
// function through the samples crosses the threshold, including both
// rising and falling crossings. The result of CountSpikes is the
// number of rising crossings only.
func LinearCrossings(v []float64, dt, threshold float64) []float64 {
	if len(v) == 0 {
		return nil
	}
	var out []float64
	prev := v[0]
	for i := 1; i < len(v); i++ {
		cur := v[i]
		if (prev < threshold && cur >= threshold) || (prev > threshold && cur <= threshold) {
			fraction := (threshold - prev) / (cur - prev)
			out = append(out, float64(i-1)*dt+fraction*dt)
		}
		prev = cur
	}
	return out
}
