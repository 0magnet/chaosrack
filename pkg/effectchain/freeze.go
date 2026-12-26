package effectchain

import "math"

const (
	freezeSeconds = 0.08 // about how much of the sound is held
	freezeOverlap = 4    // how many windows are heard at once
	freezeLeast   = 1e-3 // the loudness under which there is nothing to hold
)

// freeze holds the spectrum of a moment: how loud each partial was, and how far
// it turned from one window to the next, which it goes on doing.
type freeze struct {
	size, hop int
	fft       *fourier
	window    []float64
	l, r      *line
	since     int     // samples since it began or took the moment it has
	peak      float64 // how loud the sound has been in that time
	held      bool
	in        float64 // how much of it is heard
	step      float64
	due       int // samples until the next window
	// re and im are where a transform is worked out, and re2 and im2 the window
	// a hop earlier.
	re, im, re2, im2 []float64
	partsL, partsR   *partials
	outL, outR       []float64 // the windows added up, a ring
	at               int
}

// partials are half a spectrum: each partial now, and its turn in a hop.
type partials struct {
	re, im, turnRe, turnIm []float64
}

func newPartials(n int) *partials {
	return &partials{re: make([]float64, n), im: make([]float64, n), turnRe: make([]float64, n), turnIm: make([]float64, n)}
}

func newFreeze(rate float64) *freeze {
	size := 256
	for float64(size) < freezeSeconds*rate {
		size *= 2
	}
	f := &freeze{size: size, hop: size / freezeOverlap, fft: newFourier(size), step: 1 / (freezeSeconds * rate)}
	f.window = make([]float64, size)
	for i := range f.window {
		f.window[i] = 0.5 - 0.5*math.Cos(turn*float64(i)/float64(size))
	}
	f.l = newLine(size + f.hop)
	f.r = newLine(size + f.hop)
	f.re = make([]float64, size)
	f.im = make([]float64, size)
	f.re2 = make([]float64, size)
	f.im2 = make([]float64, size)
	f.partsL = newPartials(size/2 + 1)
	f.partsR = newPartials(size/2 + 1)
	f.outL = make([]float64, size)
	f.outR = make([]float64, size)
	return f
}

func (f *freeze) start(_ *block) {
	f.since = 0
	f.peak = 0
	f.held = false
	f.in = 0
	f.due = 0
	f.at = 0
	clear(f.outL)
	clear(f.outR)
}

func (f *freeze) run(b *block) {
	every := b.now[FreezeEvery]
	for i := range b.n {
		f.l.put(b.l[i])
		f.r.put(b.r[i])
		f.since++
		f.peak = max(math.Abs(b.l[i]), math.Abs(b.r[i]), f.peak*(1-f.step))
		full := f.since >= f.size+f.hop && f.peak > freezeLeast
		if full && (!f.held || every >= 0.05 && float64(f.since) >= every*b.rate) {
			f.take()
		}
		if !f.held {
			continue
		}
		if f.due == 0 {
			f.play()
			f.due = f.hop
		}
		f.due--
		f.in = min(1, f.in+f.step)
		mix := b.at(FreezeMix, i) * smooth(f.in)
		b.l[i] += mix * (f.outL[f.at] - b.l[i])
		b.r[i] += mix * (f.outR[f.at] - b.r[i])
		f.outL[f.at] = 0
		f.outR[f.at] = 0
		f.at++
		if f.at == f.size {
			f.at = 0
		}
	}
}

// take holds the moment just gone.
func (f *freeze) take() {
	f.held = true
	f.since = 0
	f.spectrum(f.re2, f.im2, f.size+f.hop)
	f.spectrum(f.re, f.im, f.size)
	for k := range f.partsL.re {
		// Left and right went in as one complex sound, and come apart here.
		m := (f.size - k) % f.size
		f.partsL.take(k, (f.re2[k]+f.re2[m])/2, (f.im2[k]-f.im2[m])/2, (f.re[k]+f.re[m])/2, (f.im[k]-f.im[m])/2)
		f.partsR.take(k, (f.im2[k]+f.im2[m])/2, (f.re2[m]-f.re2[k])/2, (f.im[k]+f.im[m])/2, (f.re[m]-f.re[k])/2)
	}
}

// spectrum is that of the window that began late samples ago.
func (f *freeze) spectrum(re, im []float64, late int) {
	for i := range f.size {
		re[i] = f.window[i] * f.l.back(late-i)
		im[i] = f.window[i] * f.r.back(late-i)
	}
	f.fft.transform(re, im)
}

// take has partial k be what it was a hop ago and is now.
func (p *partials) take(k int, wasRe, wasIm, re, im float64) {
	p.re[k] = re
	p.im[k] = im
	x := re*wasRe + im*wasIm
	y := im*wasRe - re*wasIm
	size := math.Sqrt(x*x + y*y)
	if size < 1e-12 {
		p.turnRe[k] = 1
		p.turnIm[k] = 0
		return
	}
	p.turnRe[k] = x / size
	p.turnIm[k] = y / size
}

// next turns partial k a hop on.
func (p *partials) next(k int) {
	re := p.re[k]*p.turnRe[k] - p.im[k]*p.turnIm[k]
	p.im[k] = p.re[k]*p.turnIm[k] + p.im[k]*p.turnRe[k]
	p.re[k] = re
}

// play adds the next window to what is heard.
func (f *freeze) play() {
	l := f.partsL
	r := f.partsR
	half := f.size / 2
	for k := range half + 1 {
		l.next(k)
		r.next(k)
		if k == 0 || k == half {
			f.re[k] = l.re[k]
			f.im[k] = r.re[k]
			continue
		}
		f.re[k] = l.re[k] - r.im[k]
		f.im[k] = l.im[k] + r.re[k]
		f.re[f.size-k] = l.re[k] + r.im[k]
		f.im[f.size-k] = r.re[k] - l.im[k]
	}
	f.fft.transform(f.im, f.re)
	// The windows, squared, add up to 3/8 of how many there are at once.
	gain := 1 / (0.375 * freezeOverlap * float64(f.size))
	for i := range f.size {
		at := (f.at + i) % f.size
		f.outL[at] += gain * f.window[i] * f.re[i]
		f.outR[at] += gain * f.window[i] * f.im[i]
	}
}
