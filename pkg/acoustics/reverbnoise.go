package acoustics

import "math"

const (
	reverbBlockSeconds = 0.01
	// The fit runs from reverbFrom down, by 30 dB or by 20, and the noise has to be
	// reverbClear under its end: ISO 3382-2 asks for 10 dB.
	reverbFrom  = -5.0
	reverbClear = 10.0
	// reverbLeast is about the shortest decay the octave filters let through.
	reverbLeast = 0.05
	// reverbCurveMost is 1 less the square of the correlation of a fit still believed.
	reverbCurveMost = 0.02
)

// ReverbTimeOverNoise is the time to fall 60 dB of a filtered impulse response that
// begins at its arrival and runs on into its noise. ok is false where the decay does not
// stand clear of the noise for long enough, or is no decay.
//
// The noise and where the decay meets it are found by A. Lundeby and others, "Uncertainties
// of measurements in room acoustics" (Acustica 81, 1995). The response is cut there, its
// noise taken off and the missing end of the decay added.
func ReverbTimeOverNoise(ir []float64, rate int) (seconds float64, ok bool) {
	block := int(reverbBlockSeconds * float64(rate))
	if block < 1 || len(ir) < 20*block {
		return 0, false
	}
	level := func(from, to int) float64 {
		sum := 0.0
		for _, v := range ir[from:to] {
			sum += v * v
		}
		return sum / float64(to-from)
	}
	peak := 0.0
	for i := 0; i+block <= len(ir); i += block {
		peak = max(peak, level(i, i+block))
	}
	noise := level(len(ir)-len(ir)/10, len(ir))
	if peak <= 0 {
		return 0, false
	}
	noise = max(noise, peak*1e-12)
	cross, slope := len(ir), 0.0
	for pass := range 6 {
		// The straight line down to a little over the noise.
		over := 10.0
		if pass > 0 {
			over = 5
		}
		var t, d []float64
		for i := 0; i+block <= len(ir); i += block {
			db := decibels(level(i, i+block))
			if db < decibels(noise)+over {
				break
			}
			t, d = append(t, (float64(i)+float64(block)/2)/float64(rate)), append(d, db)
		}
		if len(t) < 3 {
			return 0, false
		}
		var at float64
		if slope, at, _ = lineFit(t, d); slope >= 0 {
			return 0, false
		}
		cross = min(int((decibels(noise)-at)/slope*float64(rate)), len(ir))
		if cross < block {
			return 0, false
		}
		// The noise again, from where the decay is 10 dB under it.
		from := min(cross+int(-10/slope*float64(rate)), len(ir)-len(ir)/10)
		noise = max(level(from, len(ir)), peak*1e-12)
	}

	// Schroeder's integral of what is left, with what the cut took off.
	decay := make([]float64, cross)
	sum := noise * 10 / (math.Ln10 * -slope) * float64(rate)
	for i := cross - 1; i >= 0; i-- {
		sum += ir[i]*ir[i] - noise
		decay[i] = max(sum, 0)
	}
	if decay[0] <= 0 {
		return 0, false
	}
	total := decay[0]
	for i := range decay {
		decay[i] = decibels(decay[i] / total)
	}
	room := decibels(peak) - decibels(noise)
	for _, depth := range []float64{30, 20} {
		if room < depth-reverbFrom+reverbClear {
			continue
		}
		if seconds, ok = reverbFit(decay, rate, reverbFrom, reverbFrom-depth); ok {
			return seconds, true
		}
	}
	return 0, false
}

// reverbFit is ReverbTime with a decay that is not straight refused.
func reverbFit(decay []float64, rate int, from, to float64) (float64, bool) {
	var t, d []float64
	for i, db := range decay {
		if db < to {
			break
		}
		if db <= from {
			t, d = append(t, float64(i)/float64(rate)), append(d, db)
		}
	}
	if len(t) < 16 || len(t) == len(decay) {
		return 0, false
	}
	slope, _, square := lineFit(t, d)
	if slope >= 0 || 1-square > reverbCurveMost {
		return 0, false
	}
	seconds := -60 / slope
	return seconds, seconds >= reverbLeast
}

// lineFit is the least squares line through y over x: its slope, its height at 0 and the
// square of the correlation.
func lineFit(x, y []float64) (slope, at, square float64) {
	n := float64(len(x))
	var mx, my float64
	for i := range x {
		mx += x[i] / n
		my += y[i] / n
	}
	var xx, xy, yy float64
	for i := range x {
		dx, dy := x[i]-mx, y[i]-my
		xx += dx * dx
		xy += dx * dy
		yy += dy * dy
	}
	if xx == 0 || yy == 0 {
		return 0, my, 0
	}
	slope = xy / xx
	return slope, my - slope*mx, xy * xy / (xx * yy)
}
