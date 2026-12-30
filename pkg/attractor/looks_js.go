//go:build js && wasm && !canvasonly

package attractor

import (
	"image"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/go-gl/mathgl/mgl32"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/lookdeck"
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/transition"
)

// The Looks bay on the page (modulelooks.go).

// looksRack is the bay: its knobs, its pads and what is under way.
type looksRack struct {
	numbers map[string]float64
	choices map[string]string
	book    lookdeck.Book
	deck    lookdeck.Deck
	last    float64 // when the deck was last stepped, in ms

	fade  sceneTransitionPass
	step  transition.Step // the crossfade under way, and when it began
	since float64
	// waiting is the pad made ready behind the picture before, PadNone once it is on.
	waiting   int
	loading   float64 // seconds the last look took to be made ready, its first frames too
	asked     float64 // when the last look began to be made ready, in ms
	frames    int     // drawn since
	elsewhere bool    // the model was changed by hand since a look came

	pads     js.Value
	padsPen  js.Value
	padsShow looksPadsShown
	kept     int // how many times a pad was stored or cleared
	measured float64
	out      looksOutput
}

// looksPadsShown is what the picture of the pads was painted from.
type looksPadsShown struct {
	face       lookdeck.Face
	kept       int
	wide, high int
}

var looks = looksRack{
	numbers: map[string]float64{}, choices: map[string]string{}, waiting: lookdeck.PadNone, loading: 0.1,
}

// lookFrames is how many frames after a look is made ready the page has caught up: the
// browser lays the panel out in the first, and the tooltips are read in the second.
const lookFrames = 3

// looksStore is the browser's storage.
type looksStore struct{}

func (looksStore) Load(key string) (string, bool) { return lsGet(key) }
func (looksStore) Save(key, value string)         { lsSet(key, value) }

// page is what the module does.
func (l *looksRack) page() modulePage {
	out := modulePage{turned: map[string]func(float64){}, picked: map[string]func(string){}, frame: l.frame, built: l.built}
	for d := range moduleLooks.Controls {
		if d.IsSelect {
			out.picked[d.ID] = func(to string) { l.pick(d.ID, to) }
			continue
		}
		l.numbers[d.ID] = d.Def
		out.turned[d.ID] = func(to float64) {
			l.numbers[d.ID] = to
			if d.ID == LooksDim {
				l.out.dim = float32(to)
			}
		}
	}
	l.deck.Dice = rand.Intn
	l.deck.Filled = func(pad int) bool { return l.book.Pad(pad).Filled() }
	return out
}

func (l *looksRack) pick(id, to string) {
	was := l.choices[id]
	l.choices[id] = to
	if was == to || was == "" {
		return
	}
	switch id {
	case LooksOutput:
		l.out.windowSet(to == LooksWindow)
	case LooksHold:
		l.out.hold(to == LooksHeld)
	}
}

// built puts the pads' buttons over their picture, and reads what was stored.
func (l *looksRack) built() {
	l.book.Factory = LooksFactory()
	l.book.Load(looksStore{})
	l.pads = dom.Doc.Call("getElementById", LooksPadScreen)
	l.padsPen = l.pads.Call("getContext", "2d")
	l.pads.Get("parentNode").Get("classList").Call("add", "look-place")
	over := moduleAppend(l.pads.Get("parentNode"), "look-pads")
	holder := moduleHolder(over)
	for i := range lookdeck.BankPads {
		n := strconv.Itoa(i + 1)
		over.Call("appendChild", pressButton(holder, LooksPad+n, "look-pad", docf("look-pad", "n", n), func() { l.press(i) }))
	}
	l.out.wire()
}

func (l *looksRack) settings() LooksSettings {
	return LooksSettingsFrom(func(id string) float64 { return l.numbers[id] }, func(id string) string { return l.choices[id] })
}

// clock is the Matrix's, standing still while it does.
func (l *looksRack) clock() keysynth.Clock {
	if tm.ticking() {
		return tm.clockNow(tm.clockCtx().Get("currentTime").Float())
	}
	return keysynth.Clock{BPM: tm.bpm(), PerBar: tm.beatsPerBar()}
}

// press is a hand on button i of the bank.
func (l *looksRack) press(i int) {
	if !rackPowered() {
		return
	}
	set := l.settings()
	pad := set.Bank*lookdeck.BankPads + i
	switch l.choices[LooksStore] {
	case LooksKeep:
		l.keep(pad)
		l.playAgain()
	case LooksClear:
		l.book.Clear(pad, looksStore{})
		l.kept++
		l.playAgain()
	default:
		if l.book.Pad(pad).Filled() {
			l.deck.Press(pad, set.Settings)
		}
	}
}

// playAgain turns STORE back to play.
func (l *looksRack) playAgain() {
	if sel := dom.Doc.Call("getElementById", LooksStore); sel.Truthy() {
		sel.Set("value", LooksPlay)
		dom.Fire(sel, "change")
		syncKnobs()
	}
}

// keep stores what the rack shows on pad.
func (l *looksRack) keep(pad int) {
	if run.stopped {
		l.out.say("no model is on to store")
		return
	}
	look := lookdeck.Look{Name: LookName(run.selectedMode), State: LookOf(perma.serializeState()), Still: l.still()}
	l.book.Keep(pad, look, looksStore{})
	l.deck.Arrived(pad)
	l.elsewhere = false
	l.kept++
	var kept lookdeck.Book
	kept.Load(looksStore{})
	if kept.Pad(pad).State != look.State {
		l.out.say("no room to keep it: gone at the next visit")
	}
}

// still is a pad's picture of the model as it stands.
func (l *looksRack) still() *image.RGBA {
	from := modelCanvas()
	if !from.Truthy() {
		return nil
	}
	x, y, w, h := stageOn(from.Get("width").Float(), from.Get("height").Float())
	const wide, high = lookdeck.StillWide, lookdeck.StillHigh
	k := min(w/wide, h/high)
	c := dom.Doc.Call("createElement", "canvas")
	c.Set("width", wide)
	c.Set("height", high)
	pen := c.Call("getContext", "2d")
	pen.Set("fillStyle", "#000")
	pen.Call("fillRect", 0, 0, wide, high)
	pen.Set("imageSmoothingQuality", "high")
	pen.Call("drawImage", near.captureCanvas(from), x+(w-wide*k)/2, y+(h-high*k)/2, wide*k, high*k, 0, 0, wide, high)
	m := image.NewRGBA(image.Rect(0, 0, wide, high))
	pixels := pen.Call("getImageData", 0, 0, wide, high).Get("data")
	js.CopyBytesToGo(m.Pix, js.Global().Get("Uint8Array").New(pixels.Get("buffer")))
	return m
}

// frame steps the deck, and shows what the bay's screens show.
func (l *looksRack) frame() {
	seconds := (frameNowMs - l.last) / 1000
	l.last = frameNowMs
	l.frames++
	if l.frames == lookFrames {
		l.loading = (perfNowMS() - l.asked) / 1000
	}
	set := l.settings()
	clock := l.clock()
	m := l.deck.Step(clock, set.Settings, min(seconds, 1), min(max(1.5*l.loading, 0.06)+0.03, 2))
	if m.Prepare != lookdeck.PadNone {
		l.prepare(m.Prepare, set)
	}
	if m.Land != lookdeck.PadNone {
		l.land(m.Land, set, clock.BPM)
	}
	if on := l.deck.On(); on != lookdeck.PadNone && !l.elsewhere && l.waiting == lookdeck.PadNone && set.Carry != LookSound {
		l.elsewhere = run.stopped || LookModel(l.book.Pad(on).State) != run.selectedMode
	}
	l.padsPaint(set)
	l.out.frame()
}

// prepare has the picture of pad's look be the rack's, behind the one before.
func (l *looksRack) prepare(pad int, set LooksSettings) {
	if set.Carry == LookSound {
		return
	}
	if gone, refused := recallRefusedMode(l.book.Pad(pad).State, knownMode); refused {
		l.out.say("no model " + gone + " here")
		return
	}
	l.asked, l.frames = perfNowMS(), 0
	l.waiting = pad
	l.step = transition.Step{Kind: scenekit.TransitionCut}
	l.fade.begin(l.step, 0, true)
	l.fade.over = false
	l.elsewhere = false
	lookPictureBring(l.book.Pad(pad).State)
}

// land has pad's look be on: its sound at once, its picture by the crossfade.
func (l *looksRack) land(pad int, set LooksSettings, bpm float64) {
	if set.Carry != LookPicture {
		lookSoundBring(l.book.Pad(pad).State)
	}
	if l.waiting != pad {
		return
	}
	l.waiting = lookdeck.PadNone
	l.step = set.Transition(bpm)
	if l.step.Kind == "" {
		l.under()
		l.fade.stop()
		return
	}
	l.fade.begin(l.step, 0, true)
	l.since = frameNowMs
}

// forget is Reset All: no look is on, and none comes.
func (l *looksRack) forget() {
	l.deck.Forget()
	l.waiting = lookdeck.PadNone
	l.fade.stop()
}

// under puts back the picture that the crossfade was laid over, for a frame that is
// drawn over the one before.
func (l *looksRack) under() {
	if l.fade.held && l.fade.over {
		l.fade.newShow()
	}
}

// overlay lays the crossfade over the finished frame.
func (l *looksRack) overlay() {
	if !l.fade.held {
		return
	}
	if l.frames < lookFrames {
		l.since = frameNowMs // the page is still at work on the panel
	}
	at := 0.0
	if l.waiting == lookdeck.PadNone && l.frames >= lookFrames {
		at = (frameNowMs - l.since) / 1000 / l.step.Seconds
	}
	step := l.step
	step.Seconds, step.Progress = 0, at
	l.fade.step = step
	l.fade.draw(0)
}

// padsPaint paints the pads where they show something else than they did.
func (l *looksRack) padsPaint(set LooksSettings) {
	if !onScreen.moduleOnScreen(moduleLooks.ID) {
		return
	}
	now := l.padsShow
	if now.wide == 0 || frameNowMs-l.measured > 250 {
		l.measured = frameNowMs
		k := js.Global().Get("devicePixelRatio").Float()
		now.wide, now.high = int(l.pads.Get("clientWidth").Float()*k), int(l.pads.Get("clientHeight").Float()*k)
		now.face.Led, now.face.LedDark = LooksLEDColors(ledColorIndex())
	}
	if now.wide < 64 || now.high < 32 {
		return
	}
	now.kept = l.kept
	now.face.Bank, now.face.On, now.face.Next = set.Bank, l.deck.On(), l.deck.Next()
	if l.elsewhere {
		now.face.On = lookdeck.PadNone
	}
	now.face.Armed = l.choices[LooksStore] != LooksPlay
	now.face.Unlit = !rackPowered()
	if now == l.padsShow {
		return
	}
	l.padsShow = now
	m := image.NewRGBA(image.Rect(0, 0, now.wide, now.high))
	lookdeck.PadsDraw(m, now.face, &l.book)
	l.pads.Set("width", now.wide)
	l.pads.Set("height", now.high)
	l.padsPen.Call("putImageData", imageDataOf(m.Pix, now.wide), 0, 0)
}

// lookPictureBring has the rack show look, and leaves its sound as it is.
func lookPictureBring(look string) {
	back.setEditing(false)
	grid.focusAll() // the look's model is the rack's
	_, parts := linkParts(look)
	colored := false
	for _, p := range parts {
		colored = colored || p[0] == "gs" || p[0] == "gc"
	}
	if !colored {
		colorFollow.Forget()
	}
	// The model and its settings as one layout: each by itself builds the panel and
	// measures the rack.
	owed.modelChange = true
	owed.withDeferredLayout("", func() {
		if model := LookModel(look); run.stopped || model != run.selectedMode {
			if sel := dom.Doc.Call("getElementById", "mode-select"); sel.Truthy() {
				sel.Set("value", model)
				dom.Fire(sel, "change")
			}
		}
		for range lookPasses {
			link, gone, settled := LookChange(perma.serializeState(), look, LookPartPicture)
			if settled {
				break
			}
			for _, k := range gone {
				perma.keyForget(k)
			}
			perma.applyStateFrom("#" + link)
		}
		if !colored {
			colorFollow.Forget()
		}
		soundView.linked("#" + look)
		syncKnobs()
		buildParamPanel(run.selectedMode)
	})
}

// lookSoundBring has the rack sound as look says, and leaves its picture as it is.
func lookSoundBring(look string) {
	owed.withDeferredLayout("", func() {
		defer effects.sourceHold()()
		for range lookPasses {
			link, gone, settled := LookChange(perma.serializeState(), look, LookPartSound)
			if settled {
				break
			}
			for _, k := range gone {
				perma.keyForget(k)
			}
			_, parts := linkParts(link)
			for _, p := range parts {
				if soundLinked(p[0], p[1]) {
					continue
				}
				if param, ok := strings.CutPrefix(p[0], "p."); ok {
					applyParam(param, p[1])
				} else if id, ok := strings.CutPrefix(p[0], "m."); ok {
					if m, ok := parseModRoute(p[1]); ok {
						pmod.params[modRouteParamID(run.selectedMode, id)] = m
					}
				} else {
					applyControl(p[0], p[1])
				}
			}
			syncAudioMod()
		}
		syncKnobs()
	})
}

// keyForget puts what link key carries back to its default.
func (pe *permalinkState) keyForget(key string) {
	switch key {
	case "rot":
		applyRot("0,0,0")
		return
	case "drag":
		view.ball.orient = mgl32.Ident4()
		view.rebuildModelMatrix()
		view.updateModelMatrix()
		return
	case LinkMixer:
		mixReset()
		return
	case LinkBackPalette:
		back.applyPerma(DefaultBackPalette.String())
		return
	case "tx":
		ftext.textSet(FourierTextDefault)
		return
	case LinkBifSweep:
		bif.lastFlowMode, bif.paramIdx = bifFlowDefault, -1
		bif.invalidate()
		bif.syncSweepCell()
		return
	}
	if i := slices.Index(modelOutKeys, key); i >= 0 {
		applyModelOutKey(key, permaFmt(modelOutParams[i].Def))
		return
	}
	if id, ok := strings.CutPrefix(key, "vm."); ok {
		delete(pmod.params, "view-"+id)
		return
	}
	if id, ok := strings.CutPrefix(key, "m."); ok {
		delete(pmod.params, modRouteParamID(run.selectedMode, id))
		return
	}
	if strings.HasPrefix(key, InsideKnobLink) {
		insides.own.linked(key, "")
		return
	}
	if id, ok := strings.CutPrefix(key, "p."); ok {
		if p := paramLinked(id); p != nil {
			applyParam(id, permaFmt(p.Def))
		}
		return
	}
	for _, c := range builtControls {
		if c.permaKey == key {
			c.resetToDefault()
			return
		}
	}
	for _, c := range permaCtls {
		if c.key == key {
			applyControl(key, pe.defaultOf(key))
			return
		}
	}
}

// paramLinked is the parameter that a link names by key: the running model's, or by its
// whole id another's.
func paramLinked(key string) *paramDef {
	for _, id := range []string{run.selectedMode + "-" + key, key} {
		for _, params := range attractorParams {
			for i := range params {
				if params[i].ID == id {
					return &params[i]
				}
			}
		}
		for _, m := range homedModules {
			for _, p := range m.params() {
				if p.ID == id {
					return &p
				}
			}
		}
	}
	return nil
}

// imageDataOf is pix, rows of width pixels, as the page's ImageData.
func imageDataOf(pix []byte, width int) js.Value {
	bytes := js.Global().Get("Uint8ClampedArray").New(len(pix))
	js.CopyBytesToJS(bytes, pix)
	return js.Global().Get("ImageData").New(bytes, width)
}

// lookPasses is how often at most a look is laid over the rack: a preset sets knobs that
// the look then has otherwise.
const lookPasses = 3
