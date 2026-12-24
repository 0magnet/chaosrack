package attractor

import (
	"errors"
	"math"
)

// FrozenSound is a moment of the rack's sound that the Keys play over and over,
// at the pitch of the key.
type FrozenSound struct {
	// Loop goes round without a step. It is Hz high at Rate samples a second.
	Loop []float32
	Rate int
	Hz   float64
}

const (
	frozenFade     = 0.15 // seconds its end goes over into its beginning
	frozenShortest = 0.3
	frozenLongest  = 0.5
	frozenPlainHz  = 261.6256 // middle C plays a sound of no clear note as it was
	frozenLevel    = 0.5      // its RMS, where its peaks leave room
	frozenSparse   = 7        // one sample in this many is looked at for the join

	// FrozenHeardSeconds is how much sound FrozenSoundOf takes, at most.
	FrozenHeardSeconds = frozenFade + frozenLongest
)

var errFrozenSilent = errors.New("there is no sound to freeze: send some to RACK L and R in the Mixer, and press while it sounds")

// FrozenSoundOf is the newest moment of l and r.
func FrozenSoundOf(l, r []float32, rate int) (*FrozenSound, error) {
	n := min(len(l), len(r), int(FrozenHeardSeconds*float64(rate)))
	fade := int(frozenFade * float64(rate))
	if n < fade+int(frozenShortest*float64(rate)) {
		return nil, errFrozenSilent
	}
	x := make([]float32, n)
	var halves [2]float64
	for i := range x {
		x[i] = (l[len(l)-n+i] + r[len(r)-n+i]) / 2
		halves[2*i/n] += float64(x[i]) * float64(x[i])
	}
	if halves[0]+halves[1] < 1e-8*float64(n) {
		return nil, errFrozenSilent
	}
	// One that dies away or swells is held level, as far as it reasonably can.
	level := min(max(math.Log((halves[0]+1e-12)/(halves[1]+1e-12))/float64(n), -4/float64(n)), 4/float64(n))
	for i := range x {
		x[i] *= float32(math.Exp(level * float64(i-n/2)))
	}
	f := &FrozenSound{Rate: rate, Hz: frozenRoot(x, rate)}
	at, alike := frozenJoin(x, fade, int(frozenShortest*float64(rate)))
	f.Loop = x[:at]
	for i := range fade {
		// The louder the two add up, the less of each.
		t := (float64(i) + 0.5) / float64(fade)
		even := math.Sqrt(t*t + (1-t)*(1-t) + 2*t*(1-t)*alike)
		x[i] = float32((t*float64(x[i]) + (1-t)*float64(x[at+i])) / even)
	}
	peak, power := 0.0, 0.0
	for _, v := range f.Loop {
		peak, power = max(peak, math.Abs(float64(v))), power+float64(v)*float64(v)
	}
	gain := float32(min(frozenLevel/math.Sqrt(power/float64(at)), 1/peak))
	for i := range f.Loop {
		f.Loop[i] *= gain
	}
	return f, nil
}

// frozenJoin is how long after its beginning x is most like it, for the length
// of a fade, and how alike: 1 is the same.
func frozenJoin(x []float32, fade, least int) (at int, alike float64) {
	at, alike = least, -1
	for lag := least; lag+fade <= len(x); lag++ {
		same, one, two := 0.0, 1e-12, 1e-12
		for i := 0; i < fade; i += frozenSparse {
			a, b := float64(x[i]), float64(x[lag+i])
			same, one, two = same+a*b, one+a*a, two+b*b
		}
		if c := same / math.Sqrt(one*two); c > alike {
			at, alike = lag, c
		}
	}
	return at, max(alike, 0)
}

// frozenRoot is the pitch of x's lowest note.
func frozenRoot(x []float32, rate int) float64 {
	var p notePitch
	thin, slow := p.thinned(x, rate)
	hz, ok := p.pitchOf(thin, slow)
	if !ok {
		return frozenPlainHz
	}
	// A chord comes round once in several turns of its lowest note.
	const most = 8
	var power [most + 1]float64
	strong := 0.0
	for n := 1; n <= most; n++ {
		re, im := 0.0, 0.0
		for i, v := range x {
			s, c := math.Sincos(2 * math.Pi * hz * float64(n) * float64(i) / float64(rate))
			w := 1 - math.Cos(2*math.Pi*float64(i)/float64(len(x)))
			re, im = re+w*float64(v)*c, im+w*float64(v)*s
		}
		power[n] = re*re + im*im
		strong = max(strong, power[n])
	}
	for n := 1; n <= most; n++ {
		if power[n] > 0.08*strong {
			return hz * float64(n)
		}
	}
	return hz
}

// At is the loop a share of samples along, which may be between two, and goes
// round.
func (f *FrozenSound) At(place float64) float64 {
	n := len(f.Loop)
	i := int(place)
	t := place - float64(i)
	at := func(k int) float64 { return float64(f.Loop[(i+k+n)%n]) }
	a, b, c, d := at(-1), at(0), at(1), at(2)
	return b + t*(c-a+t*(2*a-5*b+4*c-d+t*(3*(b-c)+d-a)))/2
}
