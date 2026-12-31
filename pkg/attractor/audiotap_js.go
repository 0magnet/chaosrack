//go:build js && wasm && !canvasonly

package attractor

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

// audioTap is the audio fan-out: the ring every consumer reads from and the
// source that fills it.
type audioTap struct {
	// Audio fan-out. Source.Drain hands each sample to its caller EXACTLY ONCE —
	// that is the contract the overlapping STFT needs, and it is stated that way in
	// the interface. It also means two callers on one source do not each see the
	// stream: they split it.
	//
	// That is a real defect, not a theoretical one. The spectrogram backdrop and
	// the Takens embedding both used to call Drain, and the backdrop is painted
	// first (renderBackgroundVisual runs before the model is generated), so the
	// spectrogram — which drains until its accumulator is full, i.e. everything
	// available — took every sample and Takens got nothing. Its ring stopped
	// advancing, the window it draws stopped moving, and the attractor sat frozen
	// on screen while the backdrop scrolled happily behind it. Turning the backdrop
	// off unfroze it. The same collision exists for every other pair among the
	// frame-loop consumers (recurrence and the frequency counter drain too); the
	// spectrogram/Takens pair was merely the one with an obvious symptom.
	//
	// The fix is to drain ONCE per frame, here, and give every consumer its own
	// read cursor into what was drained. Each consumer then sees the whole stream,
	// which is what each of them was written to assume.
	//
	// THE TAP CARRIES BOTH CHANNELS. It used to carry one — Source.Drain's, which
	// is the primary channel folded — and every consumer got the same mono stream
	// whether or not that was the signal it wanted. A consumer that wants the left
	// channel, or mid, or side cannot get there from a stream already folded, so
	// "which channel" was a question only the two modes that snapshot could answer
	// and the two that accumulate could not.
	//
	// So the tap drains stereo and keeps a ring per channel, and the fold is a
	// CONSUMER'S choice made on read (tapChan) rather than the source's made on
	// write. A mono source writes the same samples into both rings, which is what
	// Source.DrainStereo already promises, so nothing downstream has to special-case
	// it — asking for "side" of a mono source correctly gives silence.
	ringL    []float32
	ringR    []float32
	ringA    []float32 // the Mixer's MOD A and B beside them, while wanted
	ringB    []float32
	w        int // monotonic count of samples ever written into the rings
	scratch  []float32
	scratchR []float32
	src      audiosrc.Source // source the cursors below are relative to
	// back is how many of the newest samples the frame does not show yet: the
	// capture's or the return's lead over the sound heard (pace).
	back int
}

var tap audioTap

// tapChanDescs say what each channel IS, one per position, and are what a
// channel knob's dial label carries as its tooltip. Three parallel slices, so a
// channel cannot acquire a detent without a sentence explaining it.
var tapChanDescs = []string{
	doc("tap-chan=0"),
	doc("tap-chan=1"),
	doc("tap-chan=2"),
	doc("tap-chan=3"),
	doc("tap-chan=4"),
}

// tapDrainCap bounds one frame's pull. It is not optional: FuncGen synthesizes
// on demand and always fills the buffer it is handed, so "drain until a partial
// fill" never terminates against it — the loop that did allocated until the
// wasm heap died.
const tapDrainCap = 16384

// tapRingSize holds well over a frame's worth at any sample rate, so a consumer
// that runs once per frame never misses samples. One that stops reading (its
// model is not selected) falls behind and is fast-forwarded by tapRead, which
// is what should happen — a mode that was off has no claim on old audio.
const tapRingSize = 1 << 15

// modelListens reports whether mode is drawn from the sound at its knobs' settings.
func modelListens(mode string) bool {
	return ModelOf(mode).Sound || lineModels[mode].listens() || mode == modelRuttEtra.Key && RuttListens(rutt.knob) ||
		mode == modelScanimate.Key && ScanimateListens(scanimates.knob) ||
		mode == OscilloscopeModel && OscilloscopeListens(oscilloscopes.knob)
}

// pump fills the tap once per frame. Call it before anything that reads
// audio — the backdrop, the model, the counter — and exactly once.
func (a *audioTap) pump() {
	// The bus as it is (activeAudioSource): a per-frame call that made the
	// capture asked a plain visit for the microphone at load.
	src := aud.activeAudioSource()
	if modelListens(run.selectedMode) || ruttBehindNow() && modelListens(bgVisual) || insides.on && InsideListens(insides.model) || slowScan.listens() || grid.apartNow() && grid.modelsAny(GridModelHears) {
		src = aud.ensureAudioSource() // it reads the tap alone
	}
	replay.update()
	if src != a.src {
		// Switching source (mic -> generator, say) invalidates every cursor,
		// because they index a stream that no longer exists. Start clean and
		// let tapRead fast-forward each consumer on its next call.
		a.src = src
		a.w = 0
		// τ is a property of WHAT IS PLAYING, so a new source needs a new
		// measurement: the one taken from the old stream describes a signal
		// that is no longer there. This is the re-arm that matters, and it is
		// here rather than beside the source switch itself because every way of
		// changing the source — the backend selector, the generator switch —
		// arrives at this comparison.
		emb.armAutoMeasure()
	}
	bus, _ := src.(*audiosrc.Bus)
	own.frame(frameNowMs)
	if bus != nil {
		a.pace(bus)
		bus.SendsKept = grid.modelsAny(SoundsFour)
	}
	if !src.Ready() {
		return
	}
	if a.ringL == nil {
		a.ringL = make([]float32, tapRingSize)
		a.ringR = make([]float32, tapRingSize)
		a.ringA = make([]float32, tapRingSize)
		a.ringB = make([]float32, tapRingSize)
		a.scratch = make([]float32, 4096)
		a.scratchR = make([]float32, 4096)
	}
	for drained := 0; drained < tapDrainCap; {
		n := src.DrainStereo(a.scratch, a.scratchR)
		if n <= 0 {
			break
		}
		var sendA, sendB []float32
		if bus != nil && bus.SendsKept {
			sendA, sendB = bus.Sends()
		}
		for i := range n {
			a.ringL[a.w%len(a.ringL)] = a.scratch[i]
			a.ringR[a.w%len(a.ringR)] = a.scratchR[i]
			a.ringA[a.w%len(a.ringA)], a.ringB[a.w%len(a.ringB)] = 0, 0
			if i < len(sendA) {
				a.ringA[a.w%len(a.ringA)], a.ringB[a.w%len(a.ringB)] = sendA[i], sendB[i]
			}
			a.w++
		}
		drained += n
		if n < len(a.scratch) {
			break
		}
	}
}

// tapRead copies the samples written since *cursor, up to the one the frame
// shows (head), into dst (oldest first),
// advances *cursor by the number copied, and returns that count. A cursor that
// has fallen further behind than the ring holds is fast-forwarded to the oldest
// sample still present, matching what ring.drain does with a stale reader.
//
// A zero cursor on a running tap means "new consumer": it starts at the current
// write position rather than replaying the whole ring, so switching a model on
// does not hand it a backlog it would have to discard anyway.
func tapRead(cursor *int, dst []float32) int { return tap.readChan(cursor, dst, tapMix) }

// readChan is tapRead with the fold chosen by the CONSUMER rather than by
// the source. tapRead is the mix, which is what every reader got when the tap
// was mono and what most of them still want.
func (a *audioTap) readChan(cursor *int, dst []float32, c tapChan) int {
	if a.ringL == nil || len(dst) == 0 {
		return 0
	}
	size := len(a.ringL)
	if *cursor < 0 || *cursor > a.w {
		// Not yet joined (the -1 sentinel), or pointing past the write head
		// because a source switch reset it. Either way, start here.
		//
		// The sentinel has to be negative rather than 0: a consumer that joins
		// while the tap is still empty legitimately holds cursor 0, and testing
		// for <= 0 made that indistinguishable from "new", so it re-joined on
		// every call and never read a sample.
		*cursor = a.w
		return 0
	}
	if a.w-*cursor > size {
		*cursor = a.w - size
	}
	n := min(max(a.head()-*cursor, 0), len(dst))
	for i := range n {
		j := (*cursor + i) % size
		dst[i] = tapFold(c, a.ringL[j], a.ringR[j])
	}
	*cursor += n
	return n
}

// readStereo is tapRead delivering BOTH channels, for a consumer that needs
// the pair rather than a fold of it. One cursor still, so the two come back
// sample-aligned — which is the whole point for anything measuring a
// relationship between them.
func (a *audioTap) readStereo(cursor *int, l, r []float32) int {
	if a.ringL == nil || len(l) == 0 || len(l) != len(r) {
		return 0
	}
	size := len(a.ringL)
	if *cursor < 0 || *cursor > a.w {
		*cursor = a.w
		return 0
	}
	if a.w-*cursor > size {
		*cursor = a.w - size
	}
	n := min(max(a.head()-*cursor, 0), len(l))
	for i := range n {
		j := (*cursor + i) % size
		l[i] = a.ringL[j]
		r[i] = a.ringR[j]
	}
	*cursor += n
	return n
}

// readFour is readStereo with the Mixer's MOD A and B beside RACK L and R.
func (a *audioTap) readFour(cursor *int, dst [4][]float32) int {
	from := *cursor
	n := a.readStereo(cursor, dst[0], dst[1])
	if n <= 0 {
		return n
	}
	from = max(from, *cursor-n)
	for i := range n {
		j := (from + i) % len(a.ringA)
		dst[2][i], dst[3][i] = a.ringA[j], a.ringB[j]
	}
	return n
}

// ready reports whether the tap has a live source behind it, so callers can
// keep the "no audio yet" branches they had around Drain.
func (a *audioTap) ready() bool { return a.src != nil && a.src.Ready() }

// Read cursors, one per frame-loop consumer. They live here rather than beside
// each consumer so it is visible at a glance that the tap has exactly these
// readers, and that adding another means adding a cursor rather than a Drain.
// tapUnjoined is the cursor value meaning "this consumer has not read yet".
const tapUnjoined = -1

var (
	spectCursor   = tapUnjoined
	counterCursor = tapUnjoined
	rpCursor      = tapUnjoined
)

// drawnAheadMost is DrawnAheadMostMS in seconds.
const drawnAheadMost = DrawnAheadMostMS / 1000.0

// pace puts the bus on the audio clock (audiosrc.Bus.PaceTo) at the newest
// sample, or where that is heard more than drawnAheadMost after this frame
// shows (frameAudioAt), at the one that is: with nothing in the mix bringing a
// clock, the generators and the model are made up to that sample; with the
// capture or the return bringing one, its samples newer than that one are
// held back, here and in the bus's window, unless they were heard before
// they arrived (audiosrc.Leads). With no audio running there is
// nothing heard, and the page's own clock paces the generators.
func (a *audioTap) pace(b *audiosrc.Bus) {
	sr := float64(b.SampleRate())
	at, now, heard := frameAudioAt(frameNowMs)
	hold := 0.0
	if heard {
		hold = max(now-at-drawnAheadMost, 0)
		own.ahead = max(at, now-hold) - at
		at = max(at, now-hold)
	} else {
		at = (frameNowMs + tpanel.recent.Vsync()) / 1000
	}
	if f := own.feedNow(); f != nil {
		f.HoldSet(hold)
	}
	b.PaceTo(int64(math.Round(at * sr)))
	a.back = 0
	if heard && !b.OwnClock() && b.CaptureLeads() {
		a.back = min(max(int(math.Round((now-at)*sr)), 0), tapRingSize/4)
	}
	b.ShownBack(a.back)
}

// head is the newest sample the frame shows.
func (a *audioTap) head() int { return a.w - a.back }
