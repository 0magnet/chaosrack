// Package resample converts a stream of samples from one rate to another.
package resample

import "math"

// The windowed-sinc kernel: taps either side of the point, of the slower of the
// two rates, and how many fractional positions between two input samples get a
// table row.
const (
	halfTaps = 24
	phases   = 256
)

// Resampler converts interleaved frames from one rate to another as they
// stream in, with a Blackman-windowed sinc. The output position is kept as a
// whole input frame plus a numerator over the output rate, so it never drifts.
type Resampler struct {
	in, out, channels int
	half              int         // taps either side of the point
	kernel            [][]float32 // [phase][tap], taps summing to one
	pending           []float32   // input frames not yet behind the kernel
	base              int64       // input frame index of pending[0]
	at                int64       // input frame the next output sits at or after
	frac              int         // the next output's offset past at, over out
}

// New is a Resampler from in samples a second to out, of frames of channels.
func New(in, out, channels int) *Resampler {
	half := halfTaps * max(1, (in+out-1)/out)
	r := &Resampler{in: in, out: out, channels: channels, half: half, kernel: sincKernel(in, out, half)}
	// History of silence ahead of the first frame, so the first output can be
	// centered on it like every other.
	r.pending = make([]float32, half*channels)
	r.at = int64(half)
	return r
}

// sincKernel builds the table. The cutoff sits a little under the lower of
// the two Nyquist rates, so a downsample does not fold the top octave back.
func sincKernel(in, out, half int) [][]float32 {
	cutoff := 0.92 * math.Min(1, float64(out)/float64(in))
	width := float64(half)
	table := make([][]float32, phases)
	for p := range table {
		frac := float64(p) / phases
		row := make([]float64, 2*half)
		sum := 0.0
		for j := range row {
			x := float64(j-half+1) - frac
			w := 0.0
			if t := (x + width) / (2 * width); t > 0 && t < 1 {
				w = 0.42 - 0.5*math.Cos(2*math.Pi*t) + 0.08*math.Cos(4*math.Pi*t)
			}
			row[j] = sinc(cutoff*x) * w
			sum += row[j]
		}
		table[p] = make([]float32, len(row))
		for j, v := range row {
			table[p][j] = float32(v / sum)
		}
	}
	return table
}

func sinc(x float64) float64 {
	if x == 0 {
		return 1
	}
	return math.Sin(math.Pi*x) / (math.Pi * x)
}

// Push takes interleaved frames and returns every output frame they complete.
func (r *Resampler) Push(p []float32) []float32 {
	r.pending = append(r.pending, p...)
	end := r.base + int64(len(r.pending)/r.channels)
	var res []float32
	for {
		at, phase := r.at, (r.frac*phases+r.out/2)/r.out
		if phase == phases {
			at, phase = at+1, 0
		}
		first := at - int64(r.half) + 1
		if at+int64(r.half) >= end {
			break
		}
		taps := r.kernel[phase]
		for c := range r.channels {
			var acc float32
			for j, w := range taps {
				acc += w * r.pending[int(first-r.base+int64(j))*r.channels+c]
			}
			res = append(res, acc)
		}
		r.frac += r.in
		r.at += int64(r.frac / r.out)
		r.frac %= r.out
	}
	// Drop what no later output can reach.
	if drop := r.at - int64(r.half) + 1 - r.base; drop > 0 {
		n := int(drop) * r.channels
		r.pending = append(r.pending[:0], r.pending[n:]...)
		r.base += drop
	}
	return res
}
