package keysynth

import (
	"math"
	"slices"
	"sync"

	"github.com/0magnet/chaosrack/pkg/bodymode"
)

// What rings when a key is struck, the BODY selector. A string's overtones are
// whole multiples of its note, and other bodies have theirs elsewhere.

// The bodies.
const (
	BodyString = "string"
	BodyBar    = "bar"
	BodyTube   = "tube"
	BodyBell   = "bell"
	BodyDrum   = "drum"
	BodyPlate  = "plate"
	BodyBall   = "ball"
)

// Bodies are the BODY selector's positions, in order.
var Bodies = []string{BodyString, BodyBar, BodyTube, BodyBell, BodyDrum, BodyPlate, BodyBall}

// bodyModesMost is PART's most.
const bodyModesMost = 16

// bodyMode is one way a body rings.
type bodyMode struct {
	ratio float64 // its pitch over the key's
	// far is the pitch over the one that TILT and DAMP leave alone.
	far float64
	// bent is how much of it a strike at strk wakes, 0 to 1, strk 0 to 0.5.
	bent func(strk float64) float64
}

// bodyModes are the modes of every body but the string, from the lowest up. They
// are worked out once, the first time each is played.
var bodyModes = map[string]func() []bodyMode{
	BodyBar:   sync.OnceValue(barModes),
	BodyTube:  sync.OnceValue(tubeModes),
	BodyBell:  sync.OnceValue(bellModes),
	BodyDrum:  sync.OnceValue(drumModes),
	BodyPlate: sync.OnceValue(plateModes),
	BodyBall:  sync.OnceValue(ballModes),
}

// BodyReady works body out, so that its first note need not wait.
func BodyReady(body string) {
	if of, ok := bodyModes[body]; ok {
		of()
	}
}

// barTurns is β times the length of mode n of a bar with both ends free, where
// cos β · cosh β = 1 (N. Fletcher and T. Rossing, The Physics of Musical
// Instruments, 2nd ed., 1998, section 2.15).
func barTurns(n int) float64 {
	b := (float64(n) + 0.5) * math.Pi
	for range 30 {
		b -= (math.Cos(b) - 1/math.Cosh(b)) / (math.Tanh(b)/math.Cosh(b) - math.Sin(b))
	}
	return b
}

// barBent is how far mode n moves the bar at x of its length, over its end's.
func barBent(n int, x float64) float64 {
	half, at := barTurns(n)/2, barTurns(n)*(x-0.5)
	if n%2 == 1 {
		return (math.Cos(at)/math.Cos(half) + math.Cosh(at)/math.Cosh(half)) / 2
	}
	return (math.Sin(at)/math.Sin(half) + math.Sinh(at)/math.Sinh(half)) / -2
}

// barFrom is a bar's modes from number first up, the lowest at ratio lowest.
func barFrom(first int, lowest float64) (out []bodyMode) {
	for n := first; n < first+bodyModesMost; n++ {
		far := math.Pow(barTurns(n)/barTurns(first), 2)
		out = append(out, bodyMode{lowest * far, far, func(strk float64) float64 { return barBent(n, strk) }})
	}
	return out
}

func barModes() []bodyMode { return barFrom(1, 1) }

// tubeModes are a tubular bell's. The note it is named by is not among them: the
// ear makes it from modes 4, 5 and 6, an octave under the fourth
// (https://en.wikipedia.org/wiki/Tubular_bell, after Rossing).
func tubeModes() []bodyMode { return barFrom(4, 2) }

// bellModes are those measured on a church bell, the prime being the key's, and
// how many times each waves round the rim: Rossing, The Science of Percussion
// Instruments, as given in https://en.wikipedia.org/wiki/Strike_tone.
func bellModes() (out []bodyMode) {
	for _, m := range []struct{ ratio, waves float64 }{
		{0.5, 2}, {1, 2}, {1.183, 3}, {1.506, 3}, {2, 4}, {2.514, 4},
		{2.662, 2}, {3.011, 5}, {4.166, 6}, {5.433, 7}, {6.796, 8}, {8.215, 9},
	} {
		// STRK goes from the ear's side to an eighth of the way round.
		out = append(out, bodyMode{m.ratio, m.ratio, func(strk float64) float64 { return math.Cos(m.waves * strk * math.Pi / 2) }})
	}
	return out
}

// drumModes are a stretched skin's, without the air under it: the zeros of the
// Bessel functions (Rayleigh, The Theory of Sound, sections 200 to 206).
func drumModes() (out []bodyMode) {
	for lines := range bodyModesMost {
		most := 0.0
		for x := 0.0; x < float64(lines)+4; x += 0.01 {
			most = max(most, math.Abs(math.Jn(lines, x)))
		}
		for x, found := float64(lines)+0.1, 0; found < 6; x += 0.1 {
			if math.Jn(lines, x)*math.Jn(lines, x+0.1) > 0 {
				continue
			}
			found++
			low, high := x, x+0.1
			for range 50 {
				if mid := (low + high) / 2; math.Jn(lines, low)*math.Jn(lines, mid) <= 0 {
					high = mid
				} else {
					low = mid
				}
			}
			out = append(out, bodyMode{ratio: low, bent: func(strk float64) float64 { return math.Jn(lines, low*(1-2*strk)) / most }})
		}
	}
	return bodyRising(out)
}

// plateModes are a round metal plate's with a free edge, and ballModes a drop's,
// both as Vibrating Shapes draws them.
func plateModes() (out []bodyMode) {
	for _, m := range bodymode.PlateModesLowest {
		out = append(out, bodyMode{ratio: bodymode.PlatePitch(m),
			bent: func(strk float64) float64 { return bodymode.PlateBentAt(m, 1-2*strk) }})
	}
	return bodyRising(out)
}

func ballModes() (out []bodyMode) {
	for l := 2; l < 2+bodyModesMost; l++ {
		out = append(out, bodyMode{ratio: bodymode.BallPitch(l),
			bent: func(strk float64) float64 { return bodymode.BallBentAt(l, math.Pi*strk) }})
	}
	return bodyRising(out)
}

// bodyRising is the lowest of the modes, in order, with the first at the key's
// pitch.
func bodyRising(modes []bodyMode) []bodyMode {
	slices.SortFunc(modes, func(a, b bodyMode) int {
		if a.ratio < b.ratio {
			return -1
		}
		return 1
	})
	modes = modes[:min(len(modes), bodyModesMost)]
	lowest := modes[0].ratio
	for i := range modes {
		modes[i].ratio /= lowest
		modes[i].far = modes[i].ratio
	}
	return modes
}

// bodyStruck is how much of mode m a strike at strk wakes. As on the string some
// of every mode is left, and past either end of STRK it comes back.
func bodyStruck(m *bodyMode, strk float64) float64 {
	strk = math.Abs(math.Remainder(strk, 1))
	return strikeFloor + (1-strikeFloor)*math.Abs(m.bent(strk))
}

// bodyPartials is the string layer of midi note with another body in it. INHM is
// a string's stiffness and does nothing here.
func (p *Params) bodyPartials(modes []bodyMode, midi int, nyq float64) (out []Partial) {
	hz, tau := Hz(midi), p.Tau(midi)
	modes = modes[:min(int(p.Part), len(modes))]
	level := p.Str * 1.5 * bodyLevel(modes, p.Tilt, int(p.Part))
	for i := range modes {
		m, n := &modes[i], i+1
		f := hz * m.ratio
		if f > math.Min(nyq*0.9, 16000) {
			break
		}
		a := level * bodyTilt(m, p.Tilt)
		if p.Strk > 0 {
			a *= bodyStruck(m, p.Strk)
		}
		// The bell's hum lies under its note and rings on longest.
		td := tau / max(1+p.Damp*(m.far-1), 0.5)
		if n > 3 || p.Uni == 0 {
			out = append(out, Partial{n, f, a, td})
			continue
		}
		for _, c := range []float64{-p.Uni, p.Uni} {
			out = append(out, Partial{n, f * math.Pow(2, c/1200), a / 2, td * (1 + c/6)})
		}
	}
	return out
}

func bodyTilt(m *bodyMode, tilt float64) float64 { return math.Pow(max(m.far, 1), -tilt) }

// bodyLevel makes modes as loud as as many of a string's overtones, and never
// louder together: overtones out of step meet at their peaks sooner or later.
func bodyLevel(modes []bodyMode, tilt float64, part int) float64 {
	var sum, power, stringSum, stringPower float64
	for i := range modes {
		a := bodyTilt(&modes[i], tilt)
		sum, power = sum+a, power+a*a
	}
	for n := 1; n <= part; n++ {
		a := math.Pow(float64(n), -tilt)
		stringSum, stringPower = stringSum+a, stringPower+a*a
	}
	return min(stringSum/sum, math.Sqrt(stringPower/power))
}
