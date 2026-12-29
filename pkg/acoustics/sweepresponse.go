package acoustics

import (
	"errors"
	"math"
	"math/cmplx"
)

// SweepResponse is what one LogSweep found of a room or a loudspeaker.
type SweepResponse struct {
	Rate int
	// DelaySeconds is from the recording's first sample to the arrival, with the sweep
	// taken to have been played from that sample on.
	DelaySeconds float64
	NoiseDB      float64 // the noise under it, against its height
	// ReverbSeconds is the time to fall 60 dB in the octaves of 500 Hz and 1 kHz, or 0
	// where the recording does not show one.
	ReverbSeconds float64
	Curve         ResponseCurve
	// Impulse begins impulseBefore ahead of the arrival.
	Impulse []float64
}

// The reasons a recording gives no response.
var (
	ErrSweepSilent  = errors.New("nothing heard")
	ErrSweepQuiet   = errors.New("too quiet")
	ErrSweepClipped = errors.New("clipped")
	ErrSweepShort   = errors.New("recording too short")
)

const (
	// SweepTailSeconds is how long to go on recording after the sweep: the longest delay
	// that is looked for, and then the room.
	SweepTailSeconds = sweepDelayMost + sweepRoomSeconds
	sweepDelayMost   = 1.5
	sweepRoomSeconds = 2.5
	// sweepHarmonicSeconds is kept free ahead of the start, where the harmonics land.
	sweepHarmonicSeconds = 4
	// sweepNoiseMost is how far under the arrival the noise has to be. Noise alone has a
	// highest sample about 14 dB over its mean.
	sweepNoiseMost = -20
	// A clipped recording has sweepClipRun samples in a row at sweepClipLevel.
	sweepClipLevel = 0.99
	sweepClipRun   = 3
	// The response's window, as in Room EQ Wizard: before the arrival and after it.
	responseBefore = 0.125
	responseAfter  = 0.5
	impulseBefore  = 0.005
	// arrivalAhead is how long before the highest peak the direct sound is looked for.
	arrivalAhead = 0.03
	// sweepFloor holds the division down where the sweep has nothing.
	sweepFloor = 1e-4
)

// SweepClipped reports whether a recording reached full scale and was cut off there.
func SweepClipped(rec []float32) bool {
	run := 0
	for _, v := range rec {
		if v < sweepClipLevel && v > -sweepClipLevel {
			run = 0
			continue
		}
		run++
		if run >= sweepClipRun {
			return true
		}
	}
	return false
}

// SweepResponseOf finds the response in rec, recorded at rate from about when s began to
// play until SweepTailSeconds after it ended. It calls rest often enough for a page to go
// on drawing.
//
// The recording is divided by the sweep in the spectrum, in room enough that nothing
// wraps, so the sweep's harmonics land ahead of the arrival and are left out.
func SweepResponseOf(rec []float32, rate int, s LogSweep, rest func()) (*SweepResponse, error) {
	if rate <= 0 || float64(len(rec)) < (s.Seconds+sweepDelayMost)*float64(rate) {
		return nil, ErrSweepShort
	}
	peak := 0.0
	for _, v := range rec {
		peak = max(peak, math.Abs(float64(v)))
	}
	switch {
	case peak < 1e-6:
		return nil, ErrSweepSilent
	case SweepClipped(rec):
		return nil, ErrSweepClipped
	}
	z := sweepDivided(rec, rate, s, rest)
	reach := min(int(float64(len(rec))-s.Seconds*float64(rate)), len(z)/2)
	whole := func(i int) float64 { return real(z[(i+len(z))%len(z)]) }
	at := arrivalFind(whole, min(reach, int(sweepDelayMost*float64(rate))), rate)
	height, exact := arrivalExact(whole, at)

	r := &SweepResponse{Rate: rate, DelaySeconds: exact / float64(rate)}
	quiet := quietestFrom(whole, at, reach, rate)
	r.NoiseDB = decibels(quiet.power / (height * height))
	if r.NoiseDB > sweepNoiseMost {
		return nil, ErrSweepQuiet
	}
	r.Curve = responseCurve(whole, exact, quiet, rate, s, rest)
	decay := make([]float64, reach-at)
	for i := range decay {
		decay[i] = imag(z[at+i])
	}
	r.ReverbSeconds, _ = ReverbTimeOverNoise(decay, rate)
	rest()
	before := int(impulseBefore * float64(rate))
	r.Impulse = make([]float64, min(reach-at, int(sweepRoomSeconds*float64(rate)))+before)
	for i := range r.Impulse {
		r.Impulse[i] = whole(at - before + i)
	}
	return r, nil
}

// sweepDivided is the impulse response in its real part, and in the imaginary one the
// same through the octaves of 500 Hz and 1 kHz.
func sweepDivided(rec []float32, rate int, s LogSweep, rest func()) []complex128 {
	room := int((sweepDelayMost + sweepRoomSeconds + sweepHarmonicSeconds) * float64(rate))
	z := make([]complex128, powerOfTwoFrom(max(len(rec), room, int(s.Seconds*float64(rate)))))
	n := len(z)
	for i := range z {
		var x, y float64
		if t := float64(i) / float64(rate); t < s.Seconds {
			x = s.At(t)
		}
		if i < len(rec) {
			y = float64(rec[i])
		}
		z[i] = complex(x, y)
		if i%fftRestEvery == 0 {
			rest()
		}
	}
	fftPausing(z, false, rest)
	for k := 0; k <= n/2; k++ {
		f := float64(k) * float64(rate) / float64(n)
		x, y := spectraOfPair(z, k)
		var h complex128
		if keep := bandKeep(f, s.Low, s.High, sweepEdgeLow, sweepEdgeHigh); keep > 0 {
			p := real(x)*real(x) + imag(x)*imag(x)
			h = y * cmplx.Conj(x) * complex(keep/(p+sweepFloor*s.power(f, rate)), 0)
		}
		spectrumPairPut(z, k, h, h*complex(bandKeep(f, reverbLow, reverbHigh, reverbEdge, reverbEdge), 0))
		if k%fftRestEvery == 0 {
			rest()
		}
	}
	fftPausing(z, true, rest)
	return z
}

const (
	// The octaves of 500 Hz and 1 kHz.
	reverbLow  = 353.6
	reverbHigh = 1414.2
	reverbEdge = 1.2
	// Under its lowest note the sweep still has some of its fade, and a slow edge there
	// rings for less long than the window.
	sweepEdgeLow  = 1.5
	sweepEdgeHigh = 1.05
)

// bandKeep is 1 between lo and hi and falls to 0 over a factor of under and over outside them.
func bandKeep(f, lo, hi, under, over float64) float64 {
	if f <= 0 {
		return 0
	}
	past := max(math.Log(lo/f)/math.Log(under), math.Log(f/hi)/math.Log(over))
	switch {
	case past <= 0:
		return 1
	case past >= 1:
		return 0
	}
	return 0.5 * (1 + math.Cos(math.Pi*past))
}

func decibels(power float64) float64 { return 10 * math.Log10(max(power, 1e-20)) }

// arrivalFind is where the direct sound is in the first reach samples of h: the first
// peak half as high as the highest, which may be an echo's, within arrivalAhead of it.
func arrivalFind(h func(int) float64, reach, rate int) int {
	at, height := 0, 0.0
	for i := range reach {
		if a := math.Abs(h(i)); a > height {
			at, height = i, a
		}
	}
	for i := max(at-int(arrivalAhead*float64(rate)), 0); i < at; i++ {
		if a := math.Abs(h(i)); a >= height/2 && a >= math.Abs(h(i-1)) && a >= math.Abs(h(i+1)) {
			return i
		}
	}
	return at
}

// arrivalExact is the height and the place of the peak at sample at, between samples.
func arrivalExact(h func(int) float64, at int) (height, exact float64) {
	const taps = 32
	between := func(t float64) float64 {
		sum := 0.0
		for i := at - taps; i <= at+taps; i++ {
			d := t - float64(i)
			if math.Abs(d) < 1e-9 {
				return math.Abs(h(i))
			}
			sum += h(i) * math.Sin(math.Pi*d) / (math.Pi * d) * 0.5 * (1 + math.Cos(math.Pi*d/(taps+2)))
		}
		return math.Abs(sum)
	}
	lo, hi := float64(at)-1, float64(at)+1
	for range 40 {
		a, b := lo+(hi-lo)/3, hi-(hi-lo)/3
		if between(a) < between(b) {
			lo = a
		} else {
			hi = b
		}
	}
	exact = (lo + hi) / 2
	return between(exact), exact
}

// quietPlace is the quietest stretch of an impulse response, as long as the response's
// window, and its mean power.
type quietPlace struct {
	from  int
	power float64
}

func quietestFrom(h func(int) float64, at, reach, rate int) quietPlace {
	long := int((responseBefore + responseAfter) * float64(rate))
	first := at + int(responseAfter*float64(rate))
	best := quietPlace{from: max(reach-long, at), power: math.Inf(1)}
	for from := reach - long; from >= first; from -= long / 2 {
		sum := 0.0
		for i := range long {
			sum += h(from+i) * h(from+i)
		}
		if p := sum / float64(long); p < best.power {
			best = quietPlace{from: from, power: p}
		}
	}
	if math.IsInf(best.power, 1) {
		best.power = 0
	}
	return best
}

// responseCurve is the spectrum of the response's window about the arrival at exact.
func responseCurve(h func(int) float64, exact float64, quiet quietPlace, rate int, s LogSweep, rest func()) ResponseCurve {
	before, after := int(responseBefore*float64(rate)), int(responseAfter*float64(rate))
	n := powerOfTwoFrom(2 * (before + after))
	z := make([]complex128, n)
	at := int(math.Round(exact))
	for i := -before; i < after; i++ {
		// The outer quarters of the window fall off.
		w := 1.0
		if past := max(float64(-i)/float64(before), float64(i)/float64(after)); past > 0.75 {
			w = 0.5 * (1 + math.Cos(math.Pi*(past-0.75)*4))
		}
		z[(i+n)%n] = complex(w*h(at+i), w*h(quiet.from+before+i))
	}
	fftPausing(z, false, rest)
	left := exact - float64(at) // of a sample, still in the phase
	signal, noise := make([]complex128, n/2+1), make([]float64, n/2+1)
	for k := range signal {
		a, b := spectraOfPair(z, k)
		signal[k] = a * cmplx.Rect(1, 2*math.Pi*float64(k)*left/float64(n))
		noise[k] = real(b)*real(b) + imag(b)*imag(b)
	}
	rest()
	c := ResponseCurve{}
	half := math.Pow(2, 0.5/responsePointsOctave)
	perHz := float64(n) / float64(rate)
	for i := range ResponsePoints {
		f := ResponseHz(i)
		if f < s.Low*0.999 || f > s.High*1.001 {
			continue
		}
		lo, hi := f/half*perHz, f*half*perHz
		sum, power, under := complex128(0), 0.0, 0.0
		steps := max(3, int(hi-lo)+1)
		for j := range steps {
			x := lo + (hi-lo)*(float64(j)+0.5)/float64(steps)
			k := int(x)
			t := x - float64(k)
			v := signal[k]*complex(1-t, 0) + signal[k+1]*complex(t, 0)
			sum += v
			power += (1-t)*(real(signal[k])*real(signal[k])+imag(signal[k])*imag(signal[k])) +
				t*(real(signal[k+1])*real(signal[k+1])+imag(signal[k+1])*imag(signal[k+1]))
			under += (1-t)*noise[k] + t*noise[k+1]
		}
		c.DB[i] = float32(decibels(power / float64(steps)))
		c.Degrees[i] = float32(cmplx.Phase(sum) * 180 / math.Pi)
		c.Trust[i] = float32(max(0, 1-under/max(power, 1e-30)))
	}
	return c
}
