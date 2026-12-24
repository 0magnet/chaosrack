package harmony

import (
	"math"
	"slices"
)

// The sound a Song Sphere's ribbon is drawn from, and where in it the ribbon
// starts, so that a held note stands still.

const (
	soundRing   = 1 << 15 // samples kept, 0.68 s at 48 kHz
	soundGone   = 0.25    // seconds with no samples that count as silence
	soundLook   = 0.02    // seconds a level is measured over
	soundFloor  = 0.0005  // the RMS under which there is nothing to draw
	soundWindow = 0.1     // the most seconds a ribbon is drawn from
	soundShort  = 0.006   // and about the least
	soundBack   = 0.05    // how far back the moment most like the last is looked for
	shapeParts  = 160     // points of the last frame the next is compared at
)

// sphereSound is the newest of what a Sphere has heard.
type sphereSound struct {
	ring    []float32
	made    int
	rate    float64
	starved float64

	near  []float64 // the newest samples, oldest first
	shape [shapeParts]float64
	quart float64 // a quarter turn of a sound with no note, in samples
}

func (h *sphereSound) hear(x []float32, rate int) {
	if h.ring == nil {
		h.ring = make([]float32, soundRing)
	}
	h.rate = float64(max(rate, 8000))
	for _, v := range x {
		if v != v {
			v = 0
		}
		h.ring[h.made%soundRing] = min(max(v, -8), 8)
		h.made++
	}
	if len(x) > 0 {
		h.starved = 0
	}
}

// take has near hold the newest n samples and answers how loud the last of
// them are.
func (h *sphereSound) take(n int) (rms float64) {
	n = min(n, soundRing)
	h.near = slices.Grow(h.near[:0], n)[:n]
	if h.ring == nil || h.starved > soundGone {
		clear(h.near)
		return 0
	}
	for i := range h.near {
		h.near[i] = float64(h.ring[(h.made-n+i+soundRing)%soundRing])
	}
	return levelOf(h.near[max(n-int(soundLook*h.rate), 0):])
}

// loud is the RMS of the newest sound.
func (h *sphereSound) loud() float64 { return h.take(int(soundLook * h.rate)) }

func levelOf(x []float64) float64 {
	sum := 0.0
	for _, v := range x {
		sum += v * v
	}
	return math.Sqrt(sum / float64(max(len(x), 1)))
}

// at is the sound at sample i of near, on a curve through the samples.
func (h *sphereSound) at(i float64) float64 {
	n := len(h.near)
	k := min(max(int(i), 0), n-2)
	f := min(max(i-float64(k), 0), 1)
	a, b, c, d := h.near[max(k-1, 0)], h.near[k], h.near[k+1], h.near[min(k+2, n-1)]
	return b + 0.5*f*(c-a+f*(2*a-5*b+4*c-d+f*(3*(b-c)+d-a)))
}

// tone is the phase and strength of a tone of hz over the m samples up to end,
// the phase as a cosine has it at end.
func (h *sphereSound) tone(hz float64, end, m int) (phase, strength float64) {
	turn := 2 * math.Pi * hz / h.rate
	sin, cos := 0.0, 0.0
	for i := range m {
		// Weighed to nothing at both ends, or the other notes leak in.
		w := 0.5 - 0.5*math.Cos(2*math.Pi*(float64(i)+0.5)/float64(m))
		s, c := math.Sincos(turn * float64(i-m+1))
		v := w * h.near[end-m+i]
		cos += v * c
		sin -= v * s
	}
	return math.Atan2(sin, cos), 4 * math.Hypot(sin, cos) / float64(m)
}

// toneTurns is how many turns of a tone its phase is measured over: enough to
// tell it from a note three semitones up.
const toneTurns = 10

// period is how long a turn of the note near hz is, in samples, and a sample of
// near where one begins; ok is false when the note is hardly there.
func (h *sphereSound) period(hz float64) (turn, begins float64, ok bool) {
	n := len(h.near)
	turn = h.rate / hz
	m := min(int(toneTurns*turn), n*2/3)
	hop := m / 2
	now, strength := h.tone(hz, n, m)
	if strength < 0.1*levelOf(h.near[n-m:]) {
		return turn, 0, false
	}
	// A note out of tune, or bent, runs on by more or less than hz would have
	// it from the one look to the next.
	was, _ := h.tone(hz, n-hop, m)
	drift := math.Remainder(now-was-2*math.Pi*hz*float64(hop)/h.rate, 2*math.Pi)
	to := hz + min(max(drift*h.rate/(2*math.Pi*float64(hop)), -0.04*hz), 0.04*hz)
	turn = h.rate / to
	// The phase is the one in the middle of the look.
	back := float64(m-1) / 2
	phase := now - 2*math.Pi*hz*back/h.rate
	return turn, float64(n-1) - back - phase/(2*math.Pi)*turn, true
}

// quarter is a quarter turn of the sound with no note: how far back it first
// has nothing in common with itself, following slowly.
func (h *sphereSound) quarter(dt float64) float64 {
	n := len(h.near)
	longest := min(int(h.rate/200), n/3)
	like := func(lag int) float64 {
		sum := 0.0
		for i := longest; i < n; i += 2 {
			sum += h.near[i] * h.near[i-lag]
		}
		return sum
	}
	to := 1
	for to < longest && like(to) > 0 {
		to += 1 + to/8
	}
	if h.quart == 0 {
		h.quart = float64(to)
	}
	h.quart *= math.Pow(float64(to)/h.quart, 1-math.Exp(-dt/0.12))
	return h.quart
}

// alike is how alike the sound from sample from on, over long samples, is to
// the last frame's, 1 for the same.
func (h *sphereSound) alike(from, long float64) float64 {
	var sum, a, b float64
	for i, y := range h.shape {
		x := h.at(from + float64(i)*long/shapeParts)
		sum += x * y
		a += x * x
		b += y * y
	}
	if a <= 0 || b <= 0 {
		return 0
	}
	return sum / math.Sqrt(a*b)
}

// begin is the one of the starts from newest back, step apart, whose sound is
// most like the last frame's, and of those alike the newest.
func (h *sphereSound) begin(newest, step, long, oldest float64) float64 {
	best, start := math.Inf(-1), newest
	for at := newest; at >= oldest; at -= step {
		if l := h.alike(at, long); l > best+0.01 {
			best, start = l, at
		}
	}
	return start
}

// crossing is begin for the starts where the sound rises through nothing, for one
// with no note to go by.
func (h *sphereSound) crossing(newest, long, oldest float64) float64 {
	best, start := math.Inf(-1), newest
	for i := int(newest); i > int(max(oldest, 1)); i-- {
		a, b := h.near[i-1], h.near[i]
		if a > 0 || b <= 0 {
			continue
		}
		at := float64(i-1) - a/(b-a)
		if l := h.alike(at, long); l > best+0.01 {
			best, start = l, at
		}
	}
	return start
}

// shapeOf keeps signal over long as what the next frame is to be like.
func (h *sphereSound) shapeOf(signal func(i float64) float64, from, long float64) {
	for i := range h.shape {
		h.shape[i] = signal(from + float64(i)*long/shapeParts)
	}
}

// levelAt is how loud the sound is over long samples from from.
func (h *sphereSound) levelAt(from, long float64) float64 {
	a := min(max(int(from), 0), len(h.near)-1)
	return levelOf(h.near[a:min(max(int(from+long), a+1), len(h.near))])
}

// again is how alike the newest sound is to itself lag samples before.
func (h *sphereSound) again(lag int) float64 {
	var sum, a, b float64
	for i := lag; i < len(h.near); i++ {
		x, y := h.near[i], h.near[i-lag]
		sum += x * y
		a += x * x
		b += y * y
	}
	if a <= 0 || b <= 0 {
		return 0
	}
	return sum / math.Sqrt(a*b)
}

// keyHz is the pitch of a MIDI key.
func keyHz(key int) float64 { return 440 * math.Pow(2, float64(key-69)/Classes) }
