package keysynth

import "math"

// Room is what an instrument's notes are sent through together: an echo, a
// copy of them ETIM seconds later and again and again FBK as loud, and a
// reverb dying away over SIZE. Echo and Verb are how much of each is heard
// beside the notes themselves, and 0 is off.
type Room struct {
	Echo, Time, Feedback float64
	Verb, Size           float64
	// Note has the echo follow the clock (EchoNotes), in place of Time.
	Note string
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

// tap is what went in delay samples (one or more) ago.
func (e *echo) tap(delay float64) float64 {
	n := len(e.buf)
	delay = min(max(delay, 1), float64(n-2))
	i := int(delay)
	f := delay - float64(i)
	a, b := e.buf[(e.at-i+n)%n], e.buf[(e.at-i-1+n)%n]
	return a + (b-a)*f
}

// put is one sample in.
func (e *echo) put(x float64) {
	e.buf[e.at] = x
	e.at = (e.at + 1) % len(e.buf)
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

// ReverbLines is what the reverb is made of, for a page to run it from: the
// combs' lengths in samples and how much of each is fed back, the allpasses'
// lengths, how much of a comb's highs its lowpass takes, and the level.
type ReverbLines struct {
	Combs, Passes []int
	Fed           []float64
	Damp, Gain    float64
}

// ReverbLinesOf is the reverb of size seconds at sr samples a second.
func ReverbLinesOf(sr, size float64) ReverbLines {
	v := newReverb(sr, size)
	l := ReverbLines{Damp: verbDamp, Gain: v.gain}
	for i := range v.combs {
		l.Combs, l.Fed = append(l.Combs, len(v.combs[i].buf)), append(l.Fed, v.combs[i].fed)
	}
	for i := range v.passes {
		l.Passes = append(l.Passes, len(v.passes[i].buf))
	}
	return l
}

// EchoTimeFade is how long the echo takes to go over to a new TIME, in
// seconds. The echoes at the old one fade into those at the new: sliding there,
// as a tape does, a large jump was a whoop.
const EchoTimeFade = 0.03

// RoomTailFade is how long what rings on takes to fade: the echo or the reverb
// turned to 0, and the reverb of the SIZE before.
const RoomTailFade = 0.25

// RoomSound is a Room sounding, a sample at a time.
type RoomSound struct {
	sr   float64
	echo echo
	verb *reverb
	// The knobs as they are followed, so that turning one does not click.
	echoes, turns, verbed LevelGlide
	// wait is the echo's delay in samples, waitNext the one it is going over
	// to, and waited how far it has got, 0 to 1.
	wait, waitNext, waited float64
	// into fades in what goes into an echo or a reverb just switched on, which
	// would answer the note begun half way with a click of its own.
	into     LevelGlide
	sounding bool // a note was, as the last stretch ended
	// last is the reverb of the SIZE before, and lasting what is left of it.
	last    *reverb
	lasting float64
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
	if r.Off() && s.echoes.at == 0 && s.verbed.at == 0 {
		*s = RoomSound{sr: s.sr, quiet: math.MaxInt32, sounding: len(out) > 0 && out[len(out)-1] != 0}
		return
	}
	if r.Echo > 0 && s.echo.buf == nil {
		s.echo.buf = make([]float64, int(EchoSecondsMost*s.sr)+4)
		if s.sounding {
			s.into.Rise()
		}
	}
	// While the reverb of the size before still fades, a third waits.
	if r.Verb > 0 && (s.verb == nil || s.verb.size != r.Size && s.last == nil) {
		s.last, s.lasting = s.verb, 1
		if s.sounding {
			s.into.Rise()
		}
		s.verb = newReverb(s.sr, r.Size)
	}
	level := LevelGlideShare(s.sr, LevelGlideSeconds)
	tail := LevelGlideShare(s.sr, RoomTailFade/3)
	for i, x := range out {
		if x != 0 {
			s.quiet = 0
		} else if s.quiet < math.MaxInt32 {
			s.quiet++
		}
		y := 0.0
		in := float64(x) * s.into.Next(1, level)
		if r.Echo > 0 || s.echoes.At() > 0 {
			if r.Echo > 0 {
				y += s.echoes.Next(r.Echo, level) * s.echoed(in, r.Time*s.sr, s.turns.Next(r.Feedback, level))
			} else {
				y += s.echoes.Next(0, tail) * s.echoed(0, r.Time*s.sr, s.turns.Next(r.Feedback, level))
			}
		}
		if s.verb != nil && (r.Verb > 0 || s.verbed.At() > 0) {
			to, share, fed := r.Verb, level, in
			if to == 0 {
				share, fed = tail, 0
			}
			at := s.verbed.Next(to, share)
			y += at * s.verb.next(fed)
			if s.last != nil {
				y += at * s.lasting * s.last.next(0)
				if s.lasting -= 1 / (RoomTailFade * s.sr); s.lasting <= 0 {
					s.last = nil
				}
			}
		}
		out[i] += float32(y)
	}
}

// echoed is the echo of x, delay samples after it and fed back.
func (s *RoomSound) echoed(x, delay, feedback float64) float64 {
	if s.wait == 0 {
		s.wait = delay
	}
	if s.waited == 0 && delay != s.wait {
		s.waitNext, s.waited = delay, 1/(EchoTimeFade*s.sr)
	}
	y := s.echo.tap(s.wait)
	if s.waited > 0 {
		y += (s.echo.tap(s.waitNext) - y) * s.waited
		if s.waited += 1 / (EchoTimeFade * s.sr); s.waited >= 1 {
			s.wait, s.waited = s.waitNext, 0
		}
	}
	s.echo.put(x + feedback*y)
	return y
}
