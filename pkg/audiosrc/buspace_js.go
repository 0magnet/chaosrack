//go:build js && wasm && !canvasonly

package audiosrc

// What keeps every display of the rack's signal on the audio clock.
//
// The generators and the model are made here, in the tab, while the
// speakers play the same generators through Web Audio. With nothing in the
// mix bringing a clock of its own (the capture, the return), the bus used to
// make a full buffer every time it was drained, four of them a frame: the
// displays ran the generators at some twenty times their speed, at a rate
// that changed with the frame rate, while the speakers played them in real
// time. The pace is the fix: each frame says which sample of the audio clock
// the frame shows (PaceTo), and the bus makes its signal up to that sample
// and no further.
//
// The history is the other half. Every display that draws a window of the
// signal (Window, TimeDomainStereo, a scope on a generator) used to draw it
// fresh, each from its own copy of the generators, so no two of them showed
// the same moment. Now they all read what was drained, ShownBack samples
// before its newest, which is the moment the frame shows.

// busPace is the audio clock the bus keeps to.
type busPace struct {
	on     bool
	target int64 // the audio clock's sample this frame shows
	made   int64 // the sample the signal is made up to, -1 for not yet
	// started is the sample each generator's speaker node started on, -1
	// for none; due is the same while the signal has not reached it.
	started [OscCount]int64
	due     [OscCount]int64
}

// paceJumpMax is how far, in seconds, the signal may be off the clock before
// it is put at the clock rather than made up or waited for: past a quarter of
// a second the tab was hidden or stalled, or the clock changed.
const paceJumpMax = 0.25

// PaceTo makes the generators and the model keep to the audio clock while
// nothing in the mix brings a clock: the signal is made up to sample, the
// audio clock's sample the frame shows, at the bus's rate, and no further.
func (b *Bus) PaceTo(sample int64) {
	p := &b.pace
	if !p.on {
		p.on = true
		p.made = -1
		for i := range p.started {
			p.started[i], p.due[i] = -1, -1
		}
	}
	p.target = sample
	if jump := int64(paceJumpMax * float64(b.SampleRate())); p.made < 0 || sample-p.made > jump || p.made-sample > jump {
		// Not yet started, or too far behind or ahead: start at the clock,
		// with each generator where its speaker is.
		p.made = sample
		for i, s := range p.started {
			switch {
			case s > sample:
				p.due[i] = s
			case s >= 0:
				b.Gen.Seek(i, sample-s)
				p.due[i] = -1
			}
		}
	}
}

// Restart says generator i's speaker node starts on sample of the audio
// clock: from that sample the rack's signal plays it from its start, as the
// speakers do (FuncGen.Seek).
func (b *Bus) Restart(i int, sample int64) {
	p := &b.pace
	if !p.on || i < 0 || i >= OscCount {
		return
	}
	p.started[i] = sample
	if p.made >= sample {
		b.Gen.Seek(i, p.made-sample)
		p.due[i] = -1
		return
	}
	p.due[i] = sample
}

// paced is how many of n samples the generators and the model may be made
// when they are the clock: up to the target while the bus is paced, all n
// while it is not.
func (b *Bus) paced(n int) int {
	p := &b.pace
	if !p.on {
		return n
	}
	return int(min(max(p.target-p.made, 0), int64(n)))
}

// pacedMade moves the paced signal on n samples. When a clock of the mix's
// own made them, the signal is taken to be at the audio clock's sample, so
// the generators carry on from there when that clock is gone.
func (b *Bus) pacedMade(n int, own bool) {
	if !b.pace.on {
		return
	}
	if own {
		b.pace.made += int64(n)
		return
	}
	b.pace.made = b.pace.target
}

// restartDue seeks each generator whose node starts on sample, the one
// about to be made.
func (b *Bus) restartDue(sample int64) {
	for i, s := range b.pace.due {
		if s >= 0 && s == sample {
			b.Gen.Seek(i, 0)
			b.pace.due[i] = -1
		}
	}
}

// restartPending reports whether the generators are made on the audio clock
// and some generator's start is still to come, so prepare has to watch for
// it sample by sample.
func (b *Bus) restartPending() bool {
	if !b.pace.on || b.pace.made < 0 {
		return false
	}
	for _, s := range b.pace.due {
		if s >= 0 {
			return true
		}
	}
	return false
}

// captureStallMax is how long, in seconds, a capture that says it is ready may
// give nothing before the bus goes on without it: a feed that dropped, or a
// context that suspended, would otherwise stop everything else in the mix.
const captureStallMax = 0.5

// captureStalled reports whether the capture has given nothing for that long.
func (b *Bus) captureStalled() bool {
	return b.pace.on && b.pace.target-b.capAt > int64(captureStallMax*float64(b.SampleRate()))
}

// OwnClock reports whether the bus is its own clock: neither the capture
// nor the return is in the mix and delivering, so what it makes is made on
// PaceTo's clock, its newest sample the one the frame shows.
func (b *Bus) OwnClock() bool {
	if b.captureOn() {
		return ready(b.Capture) == nil || b.captureStalled()
	}
	return !b.ReturnOn || ready(b.Return) == nil
}

// busHistory is what was drained, newest last: RACK L and R, and each
// generator alone where they were made.
type busHistory struct {
	l, r []float32
	w    int // samples ever written
	gen  [OscCount][]float32
	genW int // samples of the generators written since they were last not made
	// back is how many samples before the newest the frame shows.
	back int
}

// busHistoryLen holds the longest window a display asks for: two screens of
// a scope at its slowest sweep that fits, and the embeddings' longest.
const busHistoryLen = 1 << 17

// ShownBack says how many samples before the newest drained the frame shows:
// none while the bus is its own clock, the capture's or the return's lead
// over the instant heard while one of them is.
func (b *Bus) ShownBack(n int) { b.hist.back = min(max(n, 0), busHistoryLen/2) }

// keep adds n samples of l and r, and of the generators when gens says they
// were made, to the history.
func (b *Bus) keep(l, r []float32, n int, gens bool) {
	h := &b.hist
	if h.l == nil {
		h.l, h.r = make([]float32, busHistoryLen), make([]float32, busHistoryLen)
	}
	if !gens {
		h.genW = 0
	} else if h.gen[0] == nil {
		for i := range h.gen {
			h.gen[i] = make([]float32, busHistoryLen)
		}
	}
	for k := range n {
		j := (h.w + k) % busHistoryLen
		h.l[j], h.r[j] = l[k], r[k]
		if gens {
			for i := range h.gen {
				h.gen[i][j] = b.genRaw[i][k]
			}
		}
	}
	h.w += n
	if gens {
		h.genW += n
	}
}

// newest copies into dl and dr the samples of the history ending at the one
// the frame shows, and reports whether it holds them.
func (h *busHistory) newest(dl, dr []float32) bool {
	n := len(dl)
	if h.l == nil || n > busHistoryLen/2 || h.w < n+h.back {
		return false
	}
	end := h.w - h.back
	for k := range n {
		j := (end - n + k) % busHistoryLen
		dl[k], dr[k] = h.l[j], h.r[j]
	}
	return true
}

// GenWindow fills dst with generator i alone, ending at the sample the frame
// shows, as it was made into the rack's signal, and reports whether the
// history holds that much of it. It does not while no generator is in the
// mix, and a scope on one draws it from its shadow (FuncGen.RenderOsc).
func (b *Bus) GenWindow(i int, dst []float32) bool {
	h := &b.hist
	n := len(dst)
	if h.gen[i] == nil || n > busHistoryLen/2 || h.genW < n+h.back {
		return false
	}
	end := h.w - h.back
	for k := range n {
		dst[k] = h.gen[i][(end-n+k)%busHistoryLen]
	}
	return true
}
