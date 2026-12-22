package keysynth

import "math"

// Room is what an instrument's notes are sent through together: an echo, a
// copy of them ETIM seconds later and again and again FBK as loud, and a
// reverb dying away over SIZE. Echo and Verb are how much of each is heard
// beside the notes themselves, and 0 is off.
type Room struct {
	Echo, Time, Feedback float64
	Verb, Size           float64
}

// Off reports whether the room adds nothing.
func (r Room) Off() bool { return r.Echo <= 0 && r.Verb <= 0 }

// EchoSecondsMost is the longest echo ETIM asks for.
const EchoSecondsMost = 2

// echo is a delay line read a time behind where it is written.
type echo struct {
	buf []float64
	at  int
}

// next puts x in and is what comes out delay samples (one or more) later,
// fed back feedback as loud.
func (e *echo) next(x, delay, feedback float64) float64 {
	n := len(e.buf)
	delay = min(max(delay, 1), float64(n-2))
	i := int(delay)
	f := delay - float64(i)
	a, b := e.buf[(e.at-i+n)%n], e.buf[(e.at-i-1+n)%n]
	out := a + (b-a)*f
	e.buf[e.at] = x + feedback*out
	e.at = (e.at + 1) % n
	return out
}

// The reverb is Freeverb's: eight combs, each a delay fed back through a
// lowpass, summed and smeared by four allpasses. The delays are its, in
// samples at 44.1 kHz (Jezar at Dreampoint, public domain).
var (
	verbCombs     = [8]float64{1116, 1188, 1277, 1356, 1422, 1491, 1557, 1617}
	verbAllpasses = [4]float64{556, 441, 341, 225}
)

// verbDamp is how much of each comb's highs its lowpass takes a turn.
const verbDamp = 0.25

type verbComb struct {
	buf      []float64
	at       int
	low, fed float64
}

type verbAllpass struct {
	buf []float64
	at  int
}

// reverb is one mono reverb at one size.
type reverb struct {
	size   float64
	combs  [8]verbComb
	passes [4]verbAllpass
	gain   float64
}

// newReverb is a reverb that falls 60 dB in size seconds at sr samples a
// second, scaled to be as loud as what goes into it.
func newReverb(sr, size float64) *reverb {
	v := reverbLines(sr, size)
	v.gain = 1
	sum := 0.0
	for i := range int(size * sr) {
		x := 0.0
		if i == 0 {
			x = 1
		}
		y := v.next(x)
		sum += y * y
	}
	gain := 1 / math.Sqrt(sum)
	v = reverbLines(sr, size)
	v.gain = gain
	return v
}

// reverbLines is a reverb with nothing in it yet.
func reverbLines(sr, size float64) *reverb {
	v := &reverb{size: size}
	for i, d := range verbCombs {
		n := int(d * sr / 44100)
		v.combs[i] = verbComb{buf: make([]float64, n), fed: math.Pow(10, -3*float64(n)/(max(size, 0.05)*sr))}
	}
	for i, d := range verbAllpasses {
		v.passes[i].buf = make([]float64, int(d*sr/44100))
	}
	return v
}

// next is the reverb of x.
func (v *reverb) next(x float64) float64 {
	sum := 0.0
	for i := range v.combs {
		c := &v.combs[i]
		y := c.buf[c.at]
		c.low = y*(1-verbDamp) + c.low*verbDamp
		c.buf[c.at] = x + c.low*c.fed
		c.at++
		if c.at == len(c.buf) {
			c.at = 0
		}
		sum += y
	}
	for i := range v.passes {
		p := &v.passes[i]
		y := p.buf[p.at]
		p.buf[p.at] = sum + y*0.5
		sum = y - sum
		p.at++
		if p.at == len(p.buf) {
			p.at = 0
		}
	}
	return sum * v.gain
}

// ReverbImpulse is the reverb's answer to a click at sr samples a second,
// until it has fallen 60 dB: what a browser's convolver plays it from.
func ReverbImpulse(sr, size float64) []float32 {
	v := newReverb(sr, size)
	out := make([]float32, max(int(size*sr), 1))
	for i := range out {
		x := 0.0
		if i == 0 {
			x = 1
		}
		out[i] = float32(v.next(x))
	}
	return out
}

// RoomSound is a Room sounding, a sample at a time.
type RoomSound struct {
	sr   float64
	echo echo
	verb *reverb
	// quiet is how many samples it has been silent, counting from the last
	// one put in.
	quiet int
}

// NewRoomSound is a room with nothing in it, at sr samples a second.
func NewRoomSound(sr float64) *RoomSound { return &RoomSound{sr: sr, quiet: math.MaxInt32} }

// Ringing reports whether something put in may still be heard at r.
func (s *RoomSound) Ringing(r Room) bool {
	if r.Off() {
		return false
	}
	return float64(s.quiet) < s.sr*max(r.verbSeconds(), r.echoSeconds())
}

func (r Room) verbSeconds() float64 {
	if r.Verb <= 0 {
		return 0
	}
	return r.Size * 1.2
}

// echoSeconds is how long the echoes take to fall 60 dB.
func (r Room) echoSeconds() float64 {
	if r.Echo <= 0 {
		return 0
	}
	turns := 1.0
	if r.Feedback > 0 {
		turns += -3 / math.Log10(min(r.Feedback, 0.99))
	}
	return r.Time * turns
}

// Add puts the notes in out through the room r and adds what it answers.
func (s *RoomSound) Add(r Room, out []float32) {
	if r.Off() {
		s.echo, s.verb, s.quiet = echo{}, nil, math.MaxInt32
		return
	}
	if r.Echo > 0 && s.echo.buf == nil {
		s.echo.buf = make([]float64, int(EchoSecondsMost*s.sr)+4)
	}
	if r.Verb > 0 && (s.verb == nil || s.verb.size != r.Size) {
		s.verb = newReverb(s.sr, r.Size)
	}
	for i, x := range out {
		if x != 0 {
			s.quiet = 0
		} else if s.quiet < math.MaxInt32 {
			s.quiet++
		}
		y := 0.0
		if r.Echo > 0 {
			y += r.Echo * s.echo.next(float64(x), r.Time*s.sr, r.Feedback)
		}
		if r.Verb > 0 {
			y += r.Verb * s.verb.next(float64(x))
		}
		out[i] += float32(y)
	}
}
