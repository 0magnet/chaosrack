//go:build js && wasm && !canvasonly

package attractor

import (
	_ "embed" // the recorder
	"errors"
	"image"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/acoustics"
	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
)

// The Measure module on the page (modulemeasure.go).

// roomRack is the module: its knobs, its display and what it measured.
type roomRack struct {
	meter       RoomMeter
	level, slot float64

	screen, pen js.Value
	shown       roomScreenShown
	sizedAt     float64
}

// roomScreenShown is what the display was painted from.
type roomScreenShown struct {
	face       RoomFace
	color      int
	unlit      bool
	wide, high int
}

var rooms roomRack

// page is what the module does.
func (r *roomRack) page() modulePage {
	xf.Room, wfall.Room = &r.meter, &r.meter
	return modulePage{
		turned: map[string]func(float64){
			RoomLevel: func(to float64) { r.level = to },
		},
		picked: map[string]func(string){
			RoomCalibration: func(to string) { r.meter.CalibrationOn(to == RoomCalibrationOn) },
			RoomSlot:        func(to string) { r.slot, _ = strconv.ParseFloat(to, 64) }, //nolint:errcheck // the select's own values
		},
		pressed: map[string]func(){
			RoomMeasure: func() {
				if rackPowered() {
					r.meter.Press(roomLineOpen, r.level, frameNowMs)
				}
			},
			RoomKeep:  func() { r.meter.Keep(r.slot, looksStore{}) },
			RoomClear: func() { r.meter.Clear(r.slot, looksStore{}) },
			RoomLoad:  func() {}, // built has the click open the picker
		},
		frame: r.frame,
		built: r.built,
	}
}

func (r *roomRack) built() {
	r.meter.Load(looksStore{})
	r.screen = dom.Doc.Call("getElementById", RoomScreen)
	r.pen = r.screen.Call("getContext", "2d")

	picker := moduleEl("input", "", "")
	picker.Set("type", "file")
	picker.Set("accept", ".txt,.cal,.frd,.csv,.omm,text/plain")
	picker.Set("hidden", true)
	mod := dom.Doc.Call("getElementById", moduleMeasure.ID)
	mod.Call("appendChild", picker)
	read := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if err := r.meter.CalibrationLoad(picker.Get("files").Index(0).Get("name").String(), args[0].String(), looksStore{}); err == nil {
			rackSetControl(RoomCalibration, RoomCalibrationOn)
		}
		picker.Set("value", "") // the same file again is a change again
		return nil
	})
	dom.On(picker, "change", func(js.Value, []js.Value) any {
		file := picker.Get("files").Index(0)
		if !file.Truthy() {
			return nil
		}
		// One byte over the most is refused as too large.
		file.Call("slice", 0, acoustics.CalibrationBytesMost+1).Call("text").Call("then", read)
		return nil
	})
	// By finger a picker opens from a click and not from the press before it.
	dom.On(mod.Call("querySelector", `[data-sets="`+RoomLoad+`=1"]`), "click", func(js.Value, []js.Value) any {
		picker.Call("click")
		return nil
	})
}

// frame runs the measurement on and paints the display.
func (r *roomRack) frame() {
	if !rackPowered() {
		r.meter.Stop()
	}
	if r.meter.Step(frameNowMs) {
		r.show()
	}
	r.paint()
}

// show has the model draw the measurement, or turns MODEL to one that does.
func (r *roomRack) show() {
	id, position, ok := RoomShown(run.selectedMode)
	if !ok || run.stopped {
		rackSetControl("mode-select", RoomModel)
		id, position, _ = RoomShown(RoomModel)
	}
	rackSetControl(id, position)
	syncKnobs()
}

func (r *roomRack) paint() {
	if !onScreen.moduleOnScreen(moduleMeasure.ID) {
		return
	}
	now := r.shown
	if now.wide == 0 || frameNowMs-r.sizedAt > 250 {
		r.sizedAt = frameNowMs
		k := js.Global().Get("devicePixelRatio").Float()
		now.wide, now.high = int(r.screen.Get("clientWidth").Float()*k), int(r.screen.Get("clientHeight").Float()*k)
	}
	if now.wide < 64 || now.high < 32 {
		return
	}
	now.face, now.color, now.unlit = r.meter.Face(r.slot, frameNowMs), ledColorIndex(), !rackPowered()
	if now == r.shown {
		return
	}
	r.shown = now
	m := image.NewRGBA(image.Rect(0, 0, now.wide, now.high))
	lit, dark := LooksLEDColors(now.color)
	if now.unlit {
		lit = dark
	}
	RoomDraw(m, now.face, lit, dark)
	r.screen.Set("width", now.wide)
	r.screen.Set("height", now.high)
	r.pen.Call("putImageData", imageDataOf(m.Pix, now.wide), 0, 0)
}

//go:embed roomline.js
var roomLineScript string

const roomEarWorklet = `
registerProcessor("chaosrack-room-ear", class extends AudioWorkletProcessor {
	constructor() { super(); this.fresh(); }
	fresh() { this.left = new Float32Array(2048); this.right = new Float32Array(2048); this.n = 0; }
	process(inputs) {
		const [l, r] = inputs[0];
		if (this.n === 0) this.frame = currentFrame;
		if (l) { this.left.set(l, this.n); this.right.set(r || l, this.n); }
		this.n += 128;
		if (this.n >= this.left.length) {
			this.port.postMessage({ frame: this.frame, left: this.left, right: this.right }, [this.left.buffer, this.right.buffer]);
			this.fresh();
		}
		return true;
	}
});`

var roomLineNew = videoJS("ctx, out, listen, worklet", roomLineScript)

// roomLine is the page's way out, and in by the microphone or, with feed, by the sound
// the server sends.
type roomLine struct {
	ctx, line   js.Value
	feed        audiosrc.Source
	left, right []float32
	needs       int
	playing     bool
	lost        bool
}

// roomLeaseName is what the shared audio context is held by.
const roomLeaseName = "room"

// roomLineOpen opens the input there is: the microphone, unless MIC is off and the page
// has a feed.
func roomLineOpen() (RoomLine, error) {
	ctx := acquireAudioCtx(roomLeaseName)
	if !ctx.Truthy() {
		return nil, errors.New("no sound here")
	}
	mixEnsure(ctx)
	l := &roomLine{ctx: ctx}
	if !aud.micOn {
		l.feed = feedNew()
	}
	l.line = roomLineNew(ctx, mixOut.play, l.feed == nil, roomEarWorklet)
	return l, nil
}

func (l *roomLine) trouble() error {
	if e := l.line.Get("error").String(); e != "" {
		return errors.New(e)
	}
	if l.feed != nil {
		return l.feed.Err()
	}
	return nil
}

func (l *roomLine) Rates() (play, record int, err error) {
	record = l.line.Get("rate").Int()
	if l.feed != nil && l.feed.Ready() {
		l.drain()
		if len(l.left) > 0 {
			record = l.feed.SampleRate()
		}
	}
	return l.ctx.Get("sampleRate").Int(), record, l.trouble()
}

func (l *roomLine) Play(s acoustics.LogSweep, seconds float64) error {
	l.left, l.right, l.playing = nil, nil, true
	if l.feed != nil {
		l.needs = int(seconds * float64(l.feed.SampleRate()))
	}
	l.line.Call("play", glctx.SliceToTypedArray(s.Samples(l.ctx.Get("sampleRate").Int())), seconds)
	return nil
}

// drain takes what the feed has brought.
func (l *roomLine) drain() {
	var a, b [audiosrc.DefaultRingSize]float32
	n := l.feed.DrainStereo(a[:], b[:])
	l.lost = l.lost || l.playing && n == len(a)
	l.left, l.right = append(l.left, a[:n]...), append(l.right, b[:n]...)
}

func (l *roomLine) Heard() (int, error) {
	if l.feed == nil {
		return l.line.Get("have").Int(), l.trouble()
	}
	l.drain()
	if l.lost {
		return 0, errors.New("the sound broke off")
	}
	return len(l.left), l.trouble()
}

func (l *roomLine) Take() (left, right []float32) {
	if l.feed != nil {
		return l.left[:l.needs], l.right[:l.needs]
	}
	take := func(side string) []float32 {
		from := l.line.Get(side)
		to := make([]float32, from.Get("length").Int())
		js.CopyBytesToGo(glctx.Bytes(to), l.line.Call("bytes", from))
		return to
	}
	return take("left"), take("right")
}

func (l *roomLine) Close() {
	l.line.Call("close")
	if l.feed != nil {
		l.feed.Close()
	}
	releaseAudioCtx(roomLeaseName)
}
