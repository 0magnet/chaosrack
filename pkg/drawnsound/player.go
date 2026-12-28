package drawnsound

//go:generate go run ../../internal/workletscript -out player.js player.go

import "math"

// This file is in the part of Go that internal/workletscript turns into JavaScript, so
// that the page's audio thread and a native rack play a picture by the same source.

// The motions of the place that is read. At MotionHold it stays where it is.
const (
	MotionOff = iota
	MotionScan
	MotionBack
	MotionSwing
	MotionHold
)

// Settings are the player's. They are not to be changed once it has them.
type Settings struct {
	Motion    int
	Seconds   float64 // one way across
	Position  float64 // 0 to 1, added to where the motion is
	Low, High float64 // hertz, of the bottom and the top; High may be the lower
	Hertz     bool    // the rows are evenly spaced in hertz, not in notes
	Level     float64 // 0 to 1
}

// Heard is a Score with how loud each of its levels is, and what is read of it now.
type Heard struct {
	Wide, High int
	Levels     []byte
	Loud       []float32
	column     []float32
}

// The sound is made by the inverse Fourier transform, after X. Rodet and Ph. Depalle,
// "Spectral envelopes and inverse FFT synthesis" (AES 93rd Convention, 1992): a tone is
// the few bins that a window has in the spectrum, whatever its pitch, and the window is
// changed afterwards for one that adds up to 1 with the frames beside it.
const (
	frameLong = 2048
	frameStep = 512
	// kernelReach is how many bins the window's spectrum reaches either way, and
	// kernelFine how many places of it there are to a bin.
	kernelReach = 4
	kernelFine  = 512
)

// The tones. In notes they are the ANS's: 72 to the octave, sixths of a semitone, with A
// at 440 Hz among them. In hertz there are as many as the ANS has in all.
const (
	tonesOctave = 72
	tonesUnder  = 6 * tonesOctave // of the ladder's tones, those under 440 Hz
	tonesMost   = 12 * tonesOctave
	tonesHertz  = 720
	tuned       = 440.0
	tonesTop    = 0.47 // the highest there is, as a part of the rate
	tonesOff    = 0.6  // how much of its place in hertz a tone may stand anywhere in
)

const (
	// loudest is the root mean square of the loudest column at Level 1.
	loudest = 0.3
	// fadeLong is how long one picture takes to become the next, in seconds: about as
	// long as the next one takes to come.
	fadeLong = 0.1
	// crossedMost is the most columns that are heard in one frame.
	crossedMost = 64
)

const wholeTurn = 2 * math.Pi

// blackman are the terms of the 4-term Blackman-Harris window, whose side lobes are 92 dB
// down (F. J. Harris, "On the use of windows", Proc. IEEE 66, 1978).
var blackman = [4]float64{0.35875, 0.48829, 0.14128, 0.01168}

// Player makes the sound. A frame of it is a spectrum with every tone in it, and the
// next one fades in over it half a frame later, so nothing it does can click.
type Player struct {
	rate float64
	set  *Settings
	run  float64 // the motion's place, 0 to 1, and at MotionSwing to 2
	at   float64 // the place read last

	was, is *Heard
	mix     float64 // from was to is

	// ladder is the pitches in notes. start is where in its turn each tone starts, and
	// off how far it is from its even place in hertz: even ones come round as a rattle.
	ladder, start, off []float64
	phase              []float64 // turns
	bin                []float64 // each tone's pitch, in bins of the frame

	kernel, shape []float64
	cos, sin      []float64
	re, im        []float64
	out, tail     []float32
	taken         int // of out
	left          int // frames from now that are heard
}

// NewPlayer is a player with nothing to play, at rate samples a second.
func NewPlayer(rate float64) *Player {
	p := &Player{
		rate: rate, mix: 1,
		ladder: make([]float64, tonesMost), start: make([]float64, tonesMost), off: make([]float64, tonesMost),
		phase: make([]float64, tonesMost), bin: make([]float64, tonesMost),
		kernel: make([]float64, kernelReach*kernelFine+2), shape: make([]float64, 2*frameStep),
		cos: make([]float64, frameLong/2), sin: make([]float64, frameLong/2),
		re: make([]float64, frameLong), im: make([]float64, frameLong),
		out: make([]float32, frameStep), tail: make([]float32, frameStep),
	}
	random := 1 // the minimal standard generator of Park and Miller
	for i := range tonesMost {
		p.ladder[i] = tuned * math.Pow(2, float64(i-tonesUnder)/tonesOctave)
		random = random * 48271 % 2147483647
		p.start[i] = float64(random) / 2147483647
		random = random * 48271 % 2147483647
		p.off[i] = tonesOff * (float64(random)/2147483647 - 0.5)
	}
	for i := range p.kernel {
		d := float64(i) / kernelFine
		v := blackman[0] * frameSum(d)
		for m := 1; m < len(blackman); m++ {
			v += blackman[m] / 2 * (frameSum(d-float64(m)) + frameSum(d+float64(m)))
		}
		p.kernel[i] = v
	}
	// Hann's window over the frame's middle, by the one its tones have.
	for i := range p.shape {
		n := float64(i - frameStep)
		made := 0.0
		for m := range blackman {
			made += blackman[m] * math.Cos(wholeTurn*float64(m)*n/frameLong)
		}
		p.shape[i] = (0.5 + 0.5*math.Cos(math.Pi*n/frameStep)) / made
	}
	for i := range p.cos {
		p.cos[i] = math.Cos(wholeTurn * float64(i) / frameLong)
		p.sin[i] = math.Sin(wholeTurn * float64(i) / frameLong)
	}
	return p
}

// frameSum is the sum over a frame of a wave of d turns in it, as a part of its length.
func frameSum(d float64) float64 {
	if d == 0 {
		return 1
	}
	return math.Sin(math.Pi*d) / math.Tan(math.Pi*d/frameLong) / frameLong
}

// Set has it play at s from the next frame on.
func (p *Player) Set(s *Settings) {
	if s.Motion == MotionOff {
		p.run = 0
	}
	p.set = s
}

// Hear has it go over to h.
func (p *Player) Hear(h *Heard) {
	if p.is != nil {
		p.was = p.is
		p.mix = 0
	}
	h.column = make([]float32, h.High)
	p.is = h
}

// Follow puts the motion at place run.
func (p *Player) Follow(run float64) { p.run = run }

// Run is the motion's place.
func (p *Player) Run() float64 { return p.run }

// At is the place that is read, 0 to 1.
func (p *Player) At() float64 { return p.at }

func (p *Player) resting() bool { return p.set == nil || p.set.Motion == MotionOff }

// Sounding reports whether there is any of it to hear.
func (p *Player) Sounding() bool { return !p.resting() || p.left > 0 || p.taken > 0 }

// Next makes the next samples.
func (p *Player) Next(out []float32) {
	for i := range out {
		if p.taken == 0 {
			p.frameNext()
		}
		out[i] = p.out[p.taken]
		p.taken++
		if p.taken == frameStep {
			p.taken = 0
		}
	}
}

// move has the motion go on by a frame and is the place read then.
func (p *Player) move() float64 {
	step := frameStep / p.rate / max(p.set.Seconds, 1e-3)
	if p.set.Motion == MotionBack {
		p.run -= step
	} else if p.set.Motion != MotionHold {
		p.run += step
	}
	if p.set.Motion == MotionSwing || p.set.Motion == MotionHold && p.run > 1 {
		p.run -= 2 * math.Floor(p.run/2)
	} else {
		p.run -= math.Floor(p.run)
	}
	at := p.run
	if at > 1 { // on the way back of a swing
		at = 2 - at
	}
	at += p.set.Position
	if at > 1 {
		at--
	}
	return at
}

// read has h's column be what is heard from place from to place to.
func (h *Heard) read(from, to float64) {
	clear(h.column)
	wide := float64(h.Wide)
	crossed := 1
	way := math.Abs(to - from)
	if way < 0.5 {
		crossed = min(1+int(way*wide), crossedMost)
	}
	share := 1 / float64(crossed)
	for i := range crossed {
		x := min(max((to-(to-from)*float64(i)/float64(crossed))*wide-0.5, 0), wide-1)
		x0 := int(x)
		part := x - float64(x0)
		a := x0 * h.High
		b := min(x0+1, h.Wide-1) * h.High
		for y := range h.column {
			h.column[y] += float32(share * (float64(h.Loud[h.Levels[a+y]])*(1-part) + float64(h.Loud[h.Levels[b+y]])*part))
		}
	}
}

// row is how loud the column is at height up, 0 to 1.
func (h *Heard) row(up float64) float64 {
	y := min(max(up*float64(h.High)-0.5, 0), float64(h.High-1))
	y0 := int(y)
	part := y - float64(y0)
	return float64(h.column[y0])*(1-part) + float64(h.column[min(y0+1, h.High-1)])*part
}

// frameNext makes the next step of the sound: the last frame going and the next coming.
func (p *Player) frameNext() {
	copy(p.out, p.tail)
	clear(p.tail)
	p.left = max(p.left-1, 0)
	if p.resting() || p.is == nil {
		return
	}
	from := p.at
	p.at = p.move()
	p.is.read(from, p.at)
	if p.mix < 1 {
		p.was.read(from, p.at)
	}
	clear(p.re)
	clear(p.im)
	if p.tonesPut() {
		p.left = 2
		p.transform()
		for i := range frameStep {
			p.out[i] += float32(p.re[frameLong-frameStep+i] * p.shape[i])
			p.tail[i] = float32(p.re[i] * p.shape[frameStep+i])
		}
	}
	p.mix = min(p.mix+frameStep/p.rate/fadeLong, 1)
}

// ladderPlace is the pitch hertz among the ladder's tones.
func ladderPlace(hertz float64) float64 { return tonesOctave*math.Log2(hertz/tuned) + tonesUnder }

// tonesPut puts every tone in the spectrum, and reports whether there are any.
func (p *Player) tonesPut() bool {
	bins := frameLong / p.rate
	first := 0
	count := tonesHertz
	base := ladderPlace(p.set.Low)
	span := ladderPlace(p.set.High) - base
	if !p.set.Hertz {
		// The slack is for ends that stand on a tone.
		first = max(int(math.Ceil(min(base, base+span)-1e-6)), 0)
		count = min(int(math.Floor(max(base, base+span)+1e-6)), tonesMost-1) - first + 1
	}
	if count < 1 {
		return false
	}
	gain := p.set.Level * loudest * math.Sqrt(2/float64(count))
	sounding := false
	for i := first; i < first+count; i++ {
		up := 0.5
		if p.set.Hertz {
			up = (float64(i) + 0.5 + p.off[i]) / tonesHertz
		} else if span != 0 {
			up = (float64(i) - base) / span
		}
		bin := p.ladder[i] * bins
		if p.set.Hertz {
			bin = (p.set.Low + up*(p.set.High-p.set.Low)) * bins
		}
		turned := p.phase[i] + (p.bin[i]+bin)/2*frameStep/frameLong
		p.phase[i] = turned - math.Floor(turned)
		p.bin[i] = bin
		if bin >= tonesTop*frameLong {
			continue
		}
		loud := p.is.row(up)
		if p.mix < 1 {
			loud = loud*p.mix + p.was.row(up)*(1-p.mix)
		}
		if loud == 0 {
			continue
		}
		sounding = true
		p.tonePut(bin, gain*loud, wholeTurn*(p.phase[i]+p.start[i]))
	}
	return sounding
}

// tonePut puts one tone in the spectrum.
func (p *Player) tonePut(bin, loud, turned float64) {
	c := loud * math.Cos(turned)
	s := loud * math.Sin(turned)
	for b := math.Ceil(bin) - kernelReach; b < bin+kernelReach; b++ {
		d := math.Abs(b-bin) * kernelFine
		j := int(d)
		k := p.kernel[j] + (d-float64(j))*(p.kernel[j+1]-p.kernel[j])
		at := int(b) & (frameLong - 1)
		p.re[at] += c * k
		p.im[at] += s * k
	}
}

// transform is the inverse Fourier transform in place, without the division.
func (p *Player) transform() {
	re := p.re
	im := p.im
	j := 0
	for i := 1; i < frameLong; i++ {
		bit := frameLong / 2
		for j&bit != 0 {
			j -= bit
			bit /= 2
		}
		j += bit
		if i < j {
			re[i], re[j] = re[j], re[i]
			im[i], im[j] = im[j], im[i]
		}
	}
	for half := 1; half < frameLong; half *= 2 {
		step := frameLong / 2 / half
		for from := 0; from < frameLong; from += 2 * half {
			for k := range half {
				c := p.cos[k*step]
				s := p.sin[k*step]
				a := from + k
				b := a + half
				x := re[b]*c - im[b]*s
				y := re[b]*s + im[b]*c
				re[b] = re[a] - x
				im[b] = im[a] - y
				re[a] += x
				im[a] += y
			}
		}
	}
}
