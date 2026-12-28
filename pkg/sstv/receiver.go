package sstv

import (
	"cmp"
	"image"
	"math"
)

const (
	// TuneMost is how far the receiver tunes either way, in Hz.
	TuneMost = 400
	// quietest is the loudness under which there is no sound to read.
	quietest = 1e-8
	// surest and pulseSurest are how pure a tone of the header and a pulse are at least.
	surest      = 0.5
	pulseSurest = 0.7
	// pulseBelow is the tone under which a line's pulse is one, halfway to black.
	pulseBelow = (toneSync + toneBlack) / 2
	// missedMost is how many lines without a pulse end a picture.
	missedMost = 32
	// missedSome is how many have the pulses looked for anew, as after a gap in the sound.
	missedSome = 3
	// speedMost is how far the speed of a sound may be off.
	speedMost = 0.12
	// lookEvery is how often a header or a pulse is looked for, in seconds.
	lookEvery = 1 * ms
	// pulseLook is how long a stretch of sound a pulse is looked for in.
	pulseLook = 3.5 * ms
	// headerNear is how long after a header is seen its best place is looked for.
	headerNear = 15 * ms
	// edgeLong is how much of either end of a scan is not read, as the filter has the
	// tone beside it in there.
	edgeLong = 0.4 * ms
)

// Receiver draws pictures from sound, line by line. It takes a picture from its
// header on, or from the middle by the pulses of its lines.
type Receiver struct {
	// Forced is the mode it takes every sound to be in, or nil to find that out.
	Forced *Mode
	// Free has the lines come by the receiver's own clock, not by their pulses.
	Free bool
	// Tune is how far above where they belong the tones are, in Hz.
	Tune float64

	sound  *demodulator
	forced *Mode // Forced when it was looked at
	looked int   // the tone up to which headers and pulses were looked for

	header     bool    // one is near
	headerTill float64 // looked for up to here
	pulse      float64 // where the pulse there is now began, or below 0
	pulses     [4]pulse

	mode    *Mode // of the picture coming in, or nil
	headed  bool  // it began with its header
	locked  bool  // the pulses have said where its lines are
	line    int
	sync    float64 // the tone at which the next line's pulse begins
	period  float64 // tones from one to the next
	missed  int
	silent  int
	offset  float64
	lines   [channels][]float64
	above   []float64 // the brightness of the row before
	pix     *image.RGBA
	shown   *Mode // the mode of pix
	changes int
}

// pulse is where one was, at its middle, and how long, in tones.
type pulse struct{ at, long float64 }

// Hear takes sound at rate samples a second.
func (r *Receiver) Hear(sound []float32, rate int) {
	if rate <= 0 {
		return
	}
	if r.sound == nil || r.sound.rate != rate {
		r.sound, r.mode = newDemodulator(rate), nil
		r.looked, r.header, r.pulse, r.pulses = 0, false, -1, [4]pulse{}
	}
	if r.forced != r.Forced {
		r.forced, r.mode = r.Forced, nil
		r.pulses = [4]pulse{}
	}
	for len(sound) > 0 {
		sound = sound[r.sound.hear(sound, tonesKept/64):]
		r.look()
		r.read()
	}
}

// Forget has the picture be none, and the sound so far not count.
func (r *Receiver) Forget() {
	*r = Receiver{Forced: r.Forced, Free: r.Free, Tune: r.Tune, changes: r.changes + 1}
}

// Picture is what has been drawn, or nil, and a number that is another when it has
// changed. The next Hear draws in it.
func (r *Receiver) Picture() (pix *image.RGBA, change int) { return r.pix, r.changes }

// Mode is what the picture drawn is in, or nil with none.
func (r *Receiver) Mode() *Mode { return r.shown }

// Receiving reports whether a picture is coming in, and how much of it is there,
// from 0 to 1.
func (r *Receiver) Receiving() (part float64, on bool) {
	if r.mode == nil {
		return 0, false
	}
	return float64(r.line*r.mode.rows) / float64(r.mode.High), true
}

// Offset is how far above where they belong the tones of the last header were, in Hz.
func (r *Receiver) Offset() float64 { return r.offset }

// look looks for headers and pulses up to the newest tone.
func (r *Receiver) look() {
	every := max(int(lookEvery*r.sound.second), 1)
	for r.looked+every < r.sound.count {
		r.looked += every
		at := float64(r.looked)
		r.headerLook(at)
		if r.mode == nil || r.forced != nil && !r.locked || r.missed > missedSome {
			r.pulsesLook(at)
		}
	}
	if r.forced != nil && r.mode == nil && r.loudNow() {
		r.begin(r.forced, float64(r.looked), 1)
	}
}

// loudNow reports whether there is any sound.
func (r *Receiver) loudNow() bool {
	to := float64(r.looked)
	from := to - pulseLook*r.sound.second
	if from < 0 {
		return false
	}
	_, _, loud := r.sound.between(from, to)
	return loud > quietest
}

// headerFit is how a stretch of sound does as a header.
type headerFit struct {
	code         byte
	speed        float64 // 1 as it was sent
	offset, miss float64 // in Hz, and in Hz squared
}

// headerLook looks for a header that ends at tone at.
func (r *Receiver) headerLook(at float64) {
	if r.header {
		if at < r.headerTill {
			return
		}
		r.header = false
		best, end := headerFit{miss: math.Inf(1)}, 0.0
		for e := at - 2*headerNear*r.sound.second; e <= at; e += 3 {
			if fit, ok := r.headerFit(e, 0); ok && fit.miss < best.miss {
				best, end = fit, e
			}
		}
		m := r.forced
		if m == nil {
			m = modeOfCode(best.code)
		}
		if m == nil || math.IsInf(best.miss, 1) {
			return
		}
		r.offset = best.offset
		r.begin(m, end+(m.first+m.syncFrom)*r.sound.second/best.speed, best.speed)
		r.headed, r.locked = true, true
		return
	}
	if _, ok := r.headerFit(at, 5*ms); ok {
		r.header, r.headerTill = true, at+headerNear*r.sound.second
	}
}

// headerFit reads a header that ends at tone end, each bit without its first and last
// edge seconds. The sound may be off by so many Hz, or play at another speed.
func (r *Receiver) headerFit(end, edge float64) (best headerFit, ok bool) {
	const leaderIn = 5 * ms
	d := r.sound
	tone := func(from, to, speed float64) (float64, bool) {
		f, sure, loud := d.between(end-from*d.second/speed, end-to*d.second/speed)
		return f, sure > surest && loud > quietest
	}
	leader, pure := tone(10*bitLong+leaderLong-2*leaderIn, 10*bitLong+2*leaderIn, 1)
	off := leader - toneLeader
	if !pure || math.Abs(off) > TuneMost {
		return best, false
	}
	for _, fit := range [2]headerFit{{speed: 1, offset: off}, {speed: leader / toneLeader}} {
		if math.Abs(fit.speed-1) > speedMost || !r.headerRead(&fit, tone, edge) {
			continue
		}
		if !ok || fit.miss < best.miss {
			best, ok = fit, true
		}
	}
	return best, ok
}

// headerRead reads the bits of fit, and says whether they are a header's.
func (r *Receiver) headerRead(fit *headerFit, tone func(from, to, speed float64) (float64, bool), edge float64) bool {
	const near = 70 // Hz
	off := func(from, to, want float64) float64 {
		f, pure := tone(from, to, fit.speed)
		if !pure {
			return math.Inf(1)
		}
		return (f-fit.offset)/fit.speed - want
	}
	if math.Abs(off(headerLong-2*breakLong, bitsLong+leaderLong+2*breakLong, toneLeader)) > near {
		return false
	}
	ones := byte(0)
	for bit := 9; bit >= 0; bit-- {
		from := bitsLong - float64(bit)*bitLong
		miss := off(from-edge, from-bitLong+edge, toneSync)
		if bit > 0 && bit < 9 {
			if miss < 0 {
				ones |= 1 << (bit - 1)
				miss += toneSync - toneOne
			} else {
				miss -= toneZero - toneSync
			}
		}
		if math.Abs(miss) > near {
			return false
		}
		fit.miss += miss * miss
	}
	fit.code = ones & 0x7f
	if m := modeOfCode(fit.code); m != nil {
		return m.parity() == ones>>7
	}
	return r.forced != nil && parity(fit.code) == ones>>7
}

// pulsesLook follows the pulses of the lines, and begins a picture when four of them
// are as far apart as a mode has them.
func (r *Receiver) pulsesLook(at float64) {
	d := r.sound
	long := pulseLook * d.second
	if at < long {
		return
	}
	f, sure, loud := d.between(at-long, at)
	if f-r.Tune < pulseBelow && f-r.Tune > toneSync-150 && sure > pulseSurest && loud > quietest {
		if r.pulse < 0 {
			r.pulse = at
		}
		return
	}
	if r.pulse < 0 {
		return
	}
	copy(r.pulses[:], r.pulses[1:])
	r.pulses[3] = pulse{(r.pulse + at - long) / 2, at - r.pulse}
	r.pulse = -1
	m, apart := r.pulsesMode()
	if m == nil {
		return
	}
	first := r.pulses[0].at - m.syncLong*d.second/2
	if r.mode != nil {
		// It goes on where it is, and its next line begins with a pulse again.
		r.sync, r.period = first+math.Ceil((r.sync-first)/apart-0.5)*apart, apart
		r.missed, r.headed = 0, false
	} else {
		r.begin(m, first, m.line*d.second/apart)
	}
	r.locked = true
}

// pulsesMode is the mode whose lines are as far apart as the last pulses are, or nil,
// and how far that is, in tones.
func (r *Receiver) pulsesMode() (*Mode, float64) {
	p, second := &r.pulses, r.sound.second
	if p[0].long == 0 {
		return nil, 0
	}
	apart := (p[3].at - p[0].at) / 3
	for i := range 3 {
		if math.Abs(p[i+1].at-p[i].at-apart) > max(1.5*ms*second, 0.004*apart) {
			return nil, 0
		}
	}
	fits := func(m *Mode) float64 {
		for _, p := range p {
			if math.Abs(p.long-m.syncLong*second) > max(2.5*ms, 0.35*m.syncLong)*second {
				return math.Inf(1)
			}
		}
		return math.Abs(apart/second/m.line - 1)
	}
	if known := cmp.Or(r.mode, r.forced); known != nil {
		if fits(known) < speedMost {
			return known, apart
		}
		return nil, 0
	}
	var best *Mode
	near := 0.015
	for _, m := range Modes {
		if off := fits(m); off < near {
			best, near = m, off
		}
	}
	return best, apart
}

// begin begins a picture in mode m whose first pulse is at tone sync.
func (r *Receiver) begin(m *Mode, sync, speed float64) {
	r.mode, r.headed, r.locked = m, false, false
	r.sync, r.period = sync, m.line*r.sound.second/speed
	r.line, r.missed, r.silent = 0, 0, 0
	r.pulses, r.pulse = [4]pulse{}, -1
	if r.shown == nil || r.shown.Wide != m.Wide || r.shown.High != m.High {
		r.pix = image.NewRGBA(image.Rect(0, 0, m.Wide, m.High))
		for i := range r.pix.Pix {
			if i%4 == 3 {
				r.pix.Pix[i] = 255
			}
		}
	}
	for c := range r.lines {
		r.lines[c] = make([]float64, m.Wide)
		for x := range r.lines[c] {
			r.lines[c][x] = 128
		}
	}
	r.above = make([]float64, m.Wide)
	r.shown = m
	r.changes++
}

// read draws the lines that have been heard whole.
func (r *Receiver) read() {
	for r.mode != nil {
		m := r.mode
		if r.Free {
			r.period = m.line * r.sound.second
		}
		k := r.period / m.line // tones to a second of the mode
		near := min(max(3*ms, 0.02*m.line), 12*ms) * k
		if float64(r.sound.count) < r.sync+(m.line-m.syncFrom)*k+near+2 {
			return
		}
		begins := r.sync - m.syncFrom*k
		if !r.Free {
			r.follow(near, m.syncLong*k)
			begins = r.sync - m.syncFrom*k
		}
		r.sync += r.period
		if _, _, loud := r.sound.between(begins, begins+m.line*k); loud < quietest {
			r.silent++
			if r.silent > 2 {
				r.mode = nil
				return
			}
			continue
		}
		r.silent = 0
		r.lineRead(begins, k)
		r.linePaint()
		r.changes++
		r.line++
		if r.line*m.rows >= m.High {
			r.line = 0
			if r.forced == nil {
				r.mode = nil
			}
		} else if r.missed > missedMost && r.forced == nil {
			r.mode = nil
		}
	}
}

// follow moves the line to where its pulse is, which is long tones long, if there is one
// within near tones, and learns from it how far apart they are.
func (r *Receiver) follow(near, long float64) {
	least, at := math.Inf(1), 0.0
	for t := math.Max(r.sync-near, 0); t <= r.sync+near; t++ {
		if f, sure, _ := r.sound.between(t, t+long); f < least && sure > surest {
			least, at = f, t
		}
	}
	if least-r.Tune > pulseBelow {
		r.missed++
		return
	}
	r.missed = 0
	off := at - r.sync
	r.sync += 0.7 * off
	k := r.mode.line * r.sound.second
	r.period = min(max(r.period+0.1*off, k*(1-speedMost)), k*(1+speedMost))
}

// lineRead reads the line that begins at tone from, k tones to a second.
func (r *Receiver) lineRead(from, k float64) {
	m := r.mode
	for _, s := range m.scans {
		channel := s.channel
		if m.halved && channel == channelRedLess && r.lineBlue(from, k) {
			channel = channelBlueLess
		}
		line := r.lines[channel]
		at, wide := from+s.from*k, s.long*k/float64(m.Wide)
		first, last := at+edgeLong*k, at+(s.long-edgeLong)*k-wide
		for x := range line {
			t := min(max(at+float64(x)*wide, first), last)
			f, _, _ := r.sound.between(t, t+wide)
			line[x] = (f - r.Tune - toneBlack) * 255 / (toneWhite - toneBlack)
		}
	}
}

// lineBlue reports whether the line has the blue of two that share their color: every
// other one after a header, or else by the tone before it.
func (r *Receiver) lineBlue(from, k float64) bool {
	if !r.headed {
		s := r.mode.tones[2]
		if f, sure, _ := r.sound.between(from+(s.from+1*ms)*k, from+(s.from+s.long-1*ms)*k); sure > surest {
			return f-r.Tune > toneLeader
		}
	}
	return r.line%2 == 1
}

// linePaint puts what was read in the picture.
func (r *Receiver) linePaint() {
	m := r.mode
	row := r.line * m.rows
	switch {
	case m.coding == codingGray:
		r.rowPaint(row, channelLuma, channelLuma, channelLuma)
	case m.coding == codingRGB:
		r.rowPaint(row, channelRed, channelGreen, channelBlue)
	case m.rows == 2:
		r.rowColor(row, r.lines[channelLuma])
		r.rowColor(row+1, r.lines[channelLumaSecond])
	case m.halved && r.line%2 == 1:
		// The color of both is there now, and the row above had to guess.
		r.rowColor(row-1, r.above)
		r.rowColor(row, r.lines[channelLuma])
	default:
		r.rowColor(row, r.lines[channelLuma])
		copy(r.above, r.lines[channelLuma])
	}
}

func (r *Receiver) rowPaint(y, red, green, blue int) {
	to := r.pix.Pix[y*r.pix.Stride:]
	for x := range r.mode.Wide {
		to[4*x], to[4*x+1], to[4*x+2] = level(r.lines[red][x]), level(r.lines[green][x]), level(r.lines[blue][x])
	}
}

// rowColor is rowPaint for a mode with brightness and color apart.
func (r *Receiver) rowColor(y int, luma []float64) {
	to := r.pix.Pix[y*r.pix.Stride:]
	for x := range r.mode.Wide {
		red, green, blue := colorOf(luma[x], r.lines[channelRedLess][x], r.lines[channelBlueLess][x])
		to[4*x], to[4*x+1], to[4*x+2] = level(red), level(green), level(blue)
	}
}
