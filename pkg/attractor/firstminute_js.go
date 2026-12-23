//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/go-gl/mathgl/mgl32"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/firstminute"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/notesched"
)

// The first minute (pkg/firstminute): someone who has never been here gets
// the figure on the whole stage and a strip under it with one thing to press,
// and then three things to try. The rack is built behind it as on any visit
// and only kept out of sight, so bringing the knobs in is taking a class off
// the body.

// FirstMinute lets the page open on the first minute. A page that embeds the
// rack leaves it unset and never has it.
var FirstMinute bool

// firstMinuteStage is the first minute as it is on the page.
type firstMinuteStage struct {
	on     bool   // on screen, with the rack out of sight
	kept   string // firstminute.StoreKey's value
	el     js.Value
	scene  *firstminute.Scene // the one last started, nil before the first press
	sounds bool
	// begun counts the scenes started, so that what one put off does not
	// happen to the next.
	begun   int
	waiting bool           // the suggestions are still to come
	pressed map[string]int // the key each pointer holds down, by pointer
	still   bool           // the visitor asked for less motion
	bridge  soundBridge
}

var firstMinute firstMinuteStage

// decide settles, before the boot keeps any setting, whether this visit has
// the first minute.
func (f *firstMinuteStage) decide() {
	if !FirstMinute {
		return
	}
	w := js.Global()
	loc := w.Get("location")
	f.kept, _ = lsGet(firstminute.StoreKey)
	_, dock := lsGet("wasmstuff-dock")
	v := firstminute.Visit{
		Hash: loc.Get("hash").String(), Search: loc.Get("search").String(),
		Kept: f.kept, Settings: dock, Storage: lsKeeps(),
		Framed: !w.Get("top").Equal(w.Get("self")) || w.Get("obsstudio").Truthy(),
		Feed:   w.Get("__crAudio").Truthy() || w.Get("__deskHost").Truthy(),
	}
	if f.on = firstminute.Opens(v); !f.on {
		return
	}
	if f.kept != firstminute.KeptDismissed {
		f.keep(firstminute.KeptOpen)
	}
	if m := w.Get("matchMedia"); m.Truthy() {
		f.still = w.Call("matchMedia", "(prefers-reduced-motion: reduce)").Get("matches").Bool()
	}
}

// lsKeeps reports whether the browser's storage keeps what it is given.
func lsKeeps() bool {
	const key = "wasmstuff-storage"
	lsSet(key, "1")
	_, ok := lsGet(key)
	lsRemove(key)
	return ok
}

func (f *firstMinuteStage) keep(how string) {
	f.kept = how
	lsSet(firstminute.StoreKey, how)
}

// firstMinuteCSS is the strip's look, in the rack's own colors and type.
// Everything of the rack's is hidden but the canvas, which is inside the
// instrument.
const firstMinuteCSS = `
body.first-minute>:is(#instrument,#phone-tabs,#phone-on,#panel-toggle,.seat,#rack-store){visibility:hidden}
body.first-minute #gocanvas{visibility:visible}
body.first-minute>div:not([id]) a{visibility:hidden}
#first-minute{position:fixed;left:0;right:0;bottom:0;z-index:var(--z-toggle);display:none;flex-direction:column;align-items:center;gap:10px;
 box-sizing:border-box;padding:6px 16px 14px;font:13px 'B612 Mono',monospace;color:#aab4be;text-align:center;touch-action:manipulation;user-select:none;-webkit-user-select:none;-webkit-tap-highlight-color:transparent}
body.first-minute #first-minute{display:flex}
#first-minute [hidden]{display:none!important}
#first-minute button{font:inherit;color:#d5dde5;background:#14181d;border:1px solid #3a4650;border-radius:4px;min-height:44px;padding:6px 14px;cursor:pointer}
#first-minute button:hover{border-color:#6af}
#first-minute :focus-visible,#first-minute-back:focus-visible{outline:2px solid #6af;outline-offset:2px}
#fm-caption{margin:0;min-height:2.6em;line-height:1.3;max-width:60ch;display:flex;align-items:center}
#first-minute #fm-start{min-height:56px;padding:8px 28px;font-size:18px;color:#fff;border-color:#6af;background:#17222e;box-shadow:0 0 22px rgba(80,150,255,.28)}
#fm-start span{color:#f43;margin-right:12px}
#fm-tries{display:flex;gap:10px;width:100%;max-width:920px}
#fm-tries button{flex:1 1 0;display:flex;flex-direction:column;justify-content:center;gap:4px;padding:8px 10px}
#fm-tries b{font-weight:normal;color:#fff;font-size:14px}
#fm-tries i{font-style:normal;color:#8f9ba6;font-size:12px}
#first-minute button[aria-pressed=true]{border-color:#6af;background:#1b2937}
#fm-foot{display:flex;gap:10px;justify-content:center;width:100%;max-width:920px}
#fm-foot button{color:#aab4be}
#fm-keys{position:relative;width:100%;max-width:560px;height:112px;touch-action:none}
#first-minute #fm-keys button{position:absolute;top:0;min-height:0;padding:0;border-radius:0 0 4px 4px;touch-action:none;display:flex;align-items:flex-end;justify-content:center;font-size:11px}
#first-minute #fm-keys [data-tone=white]{height:100%;background:linear-gradient(#d9d9d2,#f2f2ec);border-color:#555;color:#777;padding-bottom:6px}
#first-minute #fm-keys [data-tone=black]{height:60%;background:linear-gradient(#333,#0c0c0c);border-color:#000;color:#888;padding-bottom:4px;z-index:1}
#first-minute #fm-keys .held[data-tone=white]{background:linear-gradient(#c8ffe2,#5fd894)}
#first-minute #fm-keys .held[data-tone=black]{background:linear-gradient(#2f9a5e,#0b3a20)}
@media (hover:none){#fm-keys small{display:none}}
#fm-steer{display:flex;align-items:center;gap:14px;width:100%;max-width:560px;min-height:48px}
#fm-steer input{flex:1;height:44px;margin:0;accent-color:#6af;touch-action:none}
#first-minute-back{position:fixed;left:6px;top:6px;z-index:var(--z-toggle);font:12px 'B612 Mono',monospace;color:#ccc;background:#222;border:1px solid #555;border-radius:3px;min-height:32px;padding:2px 10px;cursor:pointer;opacity:.8}
body.first-minute #first-minute-back{display:none}
@media (prefers-reduced-motion:no-preference){#fm-tries{transition:opacity 1.2s}}
#fm-tries.later{opacity:0;pointer-events:none}
#fm-tries.later:focus-within{opacity:1}
@media (max-width:640px) and (orientation:portrait){
 #first-minute{padding:4px 12px 12px;gap:8px}
 #fm-tries{flex-direction:column;gap:6px}
 #fm-tries button{min-height:48px;padding:5px 10px;gap:2px}
 #fm-foot{gap:6px}
 #fm-foot button{flex:1 1 auto;padding:6px 6px;font-size:12px}
 #fm-keys{height:104px}
}
@media (max-height:520px) and (orientation:landscape){
 #first-minute-back{left:50%;transform:translateX(-50%)}
 #first-minute{left:auto;top:0;width:min(46vw,380px);justify-content:center;gap:7px;padding:6px 10px}
 #fm-tries{flex-direction:column;gap:5px}
 #fm-tries button{min-height:44px;padding:3px 10px;gap:1px}
 #fm-foot{gap:6px}
 #fm-foot button{flex:1 1 auto;padding:4px 6px;font-size:12px}
 #fm-caption{font-size:12px;min-height:0}
 #fm-keys{height:92px}
}
`

// firstMinuteTriesAfter is how long the tune plays before the suggestions
// come up, in milliseconds.
const firstMinuteTriesAfter = 12000

// firstMinuteTamesAfter is how long the chaos is left wild before the slider
// moves by itself, unless a hand has.
const firstMinuteTamesAfter = 9000

// firstMinuteCross is how long the last scene's sound takes to give way to
// the next one's, in seconds.
const firstMinuteCross = 0.8

// firstMinuteHold is the slider's place a flow is well held at, and
// firstMinuteHoldID the knob it turns.
const (
	firstMinuteHold   = 0.6
	firstMinuteHoldID = "lorenz-hold"
)

// mount puts the strip on the page.
func (f *firstMinuteStage) mount() {
	if !f.on {
		return
	}
	css := dom.Doc.Call("createElement", "style")
	css.Set("textContent", firstMinuteCSS)
	dom.Doc.Get("head").Call("appendChild", css)
	el := dom.Doc.Call("createElement", "div")
	el.Set("id", "first-minute")
	el.Call("setAttribute", "role", "region")
	el.Call("setAttribute", "aria-label", "Start here")
	var b strings.Builder
	b.WriteString(`<p id="fm-caption" aria-live="polite">This is a machine that draws sound, and plays what it draws.</p>` +
		`<div id="fm-keys" role="group" aria-label="Piano keys" hidden>` + firstMinuteKeysHTML() + `</div>` +
		`<label id="fm-steer" hidden><span>wild</span><input id="fm-hold" type="range" min="0" max="1" step="0.05" value="0" aria-label="From wild to held"><span>held</span></label>` +
		`<button id="fm-start" title="` + doc("fm-start") + `"><span aria-hidden="true">▶</span>` + firstminute.Tune.Title + `</button>` +
		`<div id="fm-tries" role="group" aria-label="Things to try" hidden>`)
	for _, s := range firstminute.Suggestions {
		b.WriteString(`<button data-try="` + s.Key + `" aria-pressed="false" title="` + doc("fm-"+s.Key) + `"><b>` + s.Title + `</b><i>` + s.Line + `</i></button>`)
	}
	b.WriteString(`</div><div id="fm-foot"><button id="fm-sound" title="` + doc("fm-sound") + `" hidden></button>` +
		`<button id="fm-more" title="` + doc("fm-more") + `" hidden></button>` +
		`<button id="fm-knobs" title="` + doc("fm-knobs") + `">▤ All the knobs</button></div>`)
	el.Set("innerHTML", b.String())
	// First in the page, so that the first Tab reaches it.
	dom.Body.Call("insertBefore", el, dom.Body.Get("firstChild"))
	f.el, f.pressed = el, map[string]int{}

	click := func(id string, do func()) {
		dom.On(dom.Doc.Call("getElementById", id), "click", func(js.Value, []js.Value) any {
			do()
			return nil
		})
	}
	click("fm-start", func() { f.start(&firstminute.Tune) })
	click("fm-sound", func() {
		if f.sounds {
			f.silence()
			f.show()
			return
		}
		f.start(&firstminute.Tune)
	})
	click("fm-more", func() {
		if f.kept == firstminute.KeptDismissed {
			f.keep(firstminute.KeptOpen)
		} else {
			f.keep(firstminute.KeptDismissed)
		}
		f.show()
	})
	click("fm-knobs", f.leave)
	tries := el.Call("querySelectorAll", "[data-try]")
	for i := range firstminute.Suggestions {
		dom.On(tries.Index(i), "click", func(js.Value, []js.Value) any {
			f.start(&firstminute.Suggestions[i])
			return nil
		})
	}
	hold := dom.Doc.Call("getElementById", "fm-hold")
	dom.On(hold, "input", func(js.Value, []js.Value) any {
		f.begun++ // the hand has it
		f.steer(fgFloat(hold))
		return nil
	})
	dom.On(el, "keydown", func(_ js.Value, a []js.Value) any {
		if a[0].Get("key").String() == "Escape" && f.scene != nil && f.kept != firstminute.KeptDismissed {
			f.keep(firstminute.KeptDismissed)
			f.show()
			if b := dom.Doc.Call("getElementById", "fm-more"); b.Truthy() {
				b.Call("focus")
			}
		}
		return nil
	})
	f.keysWire()
	upright := winW() < winH()
	dom.On(js.Global(), "resize", func(js.Value, []js.Value) any {
		if now := winW() < winH(); now != upright {
			upright = now
			f.pose()
		}
		return nil
	})
	dom.Body.Get("classList").Call("add", "first-minute")
	f.show()
}

// pose turns the opening figure to the shape of the screen: its long way up
// on an upright one, where it would be small lying across.
func (f *firstMinuteStage) pose() {
	if !f.on || f.scene != nil {
		return
	}
	p := firstminute.OpeningPose(winW() < winH())
	rad := func(deg float64) float32 { return wrapTwoPi(float32(deg * math.Pi / 180)) }
	view.angleX, view.angleY, view.angleZ = rad(p[0]), rad(p[1]), rad(p[2])
	view.ball.orient = mgl32.Ident4()
	view.rebuildModelMatrix()
	view.updateModelMatrix()
	rotKnobs.update()
}

// show brings the strip in line with what is going on.
func (f *firstMinuteStage) show() {
	hide := func(id string, hidden bool) {
		dom.Doc.Call("getElementById", id).Set("hidden", hidden)
	}
	begun, dismissed := f.scene != nil, f.kept == firstminute.KeptDismissed
	hide("fm-start", begun)
	hide("fm-tries", !begun || dismissed)
	dom.Doc.Call("getElementById", "fm-tries").Get("classList").Call("toggle", "later", f.waiting)
	hide("fm-sound", !begun)
	hide("fm-more", !begun || f.waiting && !dismissed)
	hide("fm-keys", !begun || f.scene.Key != "keys")
	hide("fm-steer", !begun || f.scene.Key != "chaos")
	word := func(id, text string) { dom.Doc.Call("getElementById", id).Set("textContent", text) }
	if f.sounds {
		word("fm-sound", "■ Stop")
	} else {
		word("fm-sound", "▶ The music")
	}
	if dismissed {
		word("fm-more", "? Things to try")
	} else {
		word("fm-more", "✕ Hide these")
	}
	if begun {
		word("fm-caption", f.scene.Caption)
	}
	tries := f.el.Call("querySelectorAll", "[data-try]")
	for i, s := range firstminute.Suggestions {
		tries.Index(i).Call("setAttribute", "aria-pressed", strconv.FormatBool(begun && f.scene.Key == s.Key))
	}
	measureStage()
}

// later runs do in ms milliseconds, unless another scene has begun by then.
func (f *firstMinuteStage) later(ms int, do func()) {
	begun := f.begun
	var once js.Func
	once = js.FuncOf(func(js.Value, []js.Value) any {
		once.Release()
		if f.begun == begun && f.on {
			do()
		}
		return nil
	})
	js.Global().Call("setTimeout", once, ms)
}

// start begins scene s. The press opens the sound at once, as a browser wants
// it; setting the rack up holds the page for a moment, so the strip is let
// draw its answer to the press first.
func (f *firstMinuteStage) start(s *firstminute.Scene) {
	first := f.scene == nil
	if f.sounds {
		f.bridge.up()
	}
	f.quiet()
	f.begun++
	f.scene, f.sounds = s, true
	f.waiting = first && s == &firstminute.Tune
	run.paused = false
	ctx := acquireAudioCtx("player")
	setSelect("fm-hold", "0")
	keyed := dom.Doc.Get("activeElement").Get("id").String() == "fm-start"
	f.show()
	if keyed {
		f.focus("fm-sound") // the button that had the focus is gone
	}
	f.later(30, func() {
		recallLink(s.Link, !first) // there is nothing to put back yet the first time
		if f.still {
			setAutoRotate(false)
		}
		if ctx.Truthy() {
			f.play(s)
			f.bridge.tap()
			f.bridge.down(firstMinuteCross)
		}
		if s.Key == "chaos" && !f.still {
			f.later(firstMinuteTamesAfter, func() {
				setSelect("fm-hold", strconv.FormatFloat(firstMinuteHold, 'f', -1, 64))
				f.steer(firstMinuteHold)
			})
		}
		if f.waiting {
			f.later(firstMinuteTriesAfter, func() {
				f.waiting = false
				f.show()
			})
		}
	})
}

// play sounds scene s's notes.
func (f *firstMinuteStage) play(s *firstminute.Scene) {
	now, ok := player.clock()
	if !ok {
		return
	}
	if s.Held != 0 {
		keys.playNote(s.Held, firstminute.HeldVelocity, now+playerStartAhead, firstminute.HeldSeconds)
	}
	if len(s.Notes) > 0 {
		t := notesched.New(s.Notes, s.Seconds)
		t.LoopSet(true)
		t.Play(now + playerStartAhead)
		player.notes = t
		player.run()
		player.tick()
	}
}

// silence ends the sound for good.
func (f *firstMinuteStage) silence() {
	f.quiet()
	f.bridge.down(0)
}

// unseen reports whether the rack is out of sight and will be laid out when
// it comes back (leave), so that nothing about its looks need be done now.
func (f *firstMinuteStage) unseen() bool { return f.on && f.scene != nil }

// quiet stops what the scene plays; a note sounding dies away.
func (f *firstMinuteStage) quiet() {
	if !f.sounds {
		return
	}
	f.sounds, f.waiting = false, false
	f.begun++
	keys.allOff()
	if player.notes != nil {
		player.notes.Stop()
	}
	if sharedAudioCtx.Truthy() {
		now := sharedAudioCtx.Get("currentTime").Float()
		for _, v := range keys.notes {
			if v.relAt > now {
				v.release(now, true)
			}
		}
	}
	if f.scene != nil && f.scene.ModelHeard {
		for _, src := range modelOutKeysMix {
			mixSetPin(mixSpkL, mixSrcIndex(src), 0)
			mixSetPin(mixSpkR, mixSrcIndex(src), 0)
		}
	}
}

// steer turns the flow's HOLD.
func (f *firstMinuteStage) steer(v float64) { setParamSlider(firstMinuteHoldID, v) }

// leave brings the knobs in, for good: the next visit has them from the start.
func (f *firstMinuteStage) leave() {
	f.silence()
	f.on = false
	f.keep(firstminute.KeptDone)
	dom.Body.Get("classList").Call("remove", "first-minute")
	perma.syncPermalinkNow()
	if !dom.Doc.Call("getElementById", "first-minute-back").Truthy() {
		b := dom.Doc.Call("createElement", "button")
		b.Set("id", "first-minute-back")
		b.Set("textContent", "◂ big picture")
		b.Set("title", doc("fm-back"))
		dom.On(b, "click", func(js.Value, []js.Value) any {
			f.back()
			return nil
		})
		dom.Body.Call("appendChild", b)
	}
	measureStage()
	annotateControlTooltips()
	quantizeModuleWidths()
	if instrumentPane != nil {
		instrumentPane.Session().Term.Focus()
	}
}

// back puts the knobs away again, on the visit they were brought in on.
func (f *firstMinuteStage) back() {
	f.on = true
	f.keep(firstminute.KeptOpen)
	dom.Body.Get("classList").Call("add", "first-minute")
	f.show()
	dom.Doc.Call("getElementById", "fm-knobs").Call("focus")
}

// cover is the part of the window the strip takes, as panelCover's.
func (f *firstMinuteStage) cover() (left, top, right, bottom float64, ok bool) {
	if !f.on || !f.el.Truthy() {
		return 0, 0, 0, 0, false
	}
	w, h := winW(), winH()
	r := f.el.Call("getBoundingClientRect")
	return r.Get("left").Float() / w, r.Get("top").Float() / h, r.Get("right").Float() / w, r.Get("bottom").Float() / h, true
}

// firstMinuteKeysHTML is the strip's keys: buttons, so that Tab and Enter
// play them too.
func firstMinuteKeysHTML() string {
	white := 0
	for m := firstminute.KeysLow; m <= firstminute.KeysHigh; m++ {
		if !keysIsBlack(m) {
			white++
		}
	}
	w := 100 / float64(white)
	var b strings.Builder
	at := 0
	for m := firstminute.KeysLow; m <= firstminute.KeysHigh; m++ {
		tone, left, wide := "white", float64(at)*w, w
		if keysIsBlack(m) {
			tone, wide = "black", w*0.66
			left -= wide / 2
		} else {
			at++
		}
		letter := ""
		if n := m - keysynth.TrackerAnchor(keysRange()); n >= 0 && n < len(keysynth.TrackerKeysLow) {
			letter = keysynth.TrackerKeysLow[n]
		} else if n >= 12 && n-12 < len(keysynth.TrackerKeysHigh) {
			letter = keysynth.TrackerKeysHigh[n-12]
		}
		b.WriteString(`<button data-tone="` + tone + `" data-key="` + strconv.Itoa(m) + `" aria-label="` + noteNames[m%12] +
			`" style="left:` + strconv.FormatFloat(left, 'f', 3, 64) + `%;width:` + strconv.FormatFloat(wide, 'f', 3, 64) + `%"><small aria-hidden="true">` + letter + `</small></button>`)
	}
	return b.String()
}

// keysWire has the strip's keys play the Keys: every finger or the mouse one
// note, which follows it from key to key.
func (f *firstMinuteStage) keysWire() {
	bed := dom.Doc.Call("getElementById", "fm-keys")
	hold := func(pointer string, midi int) {
		if was, ok := f.pressed[pointer]; ok {
			if was == midi {
				return
			}
			delete(f.pressed, pointer)
			keys.noteOff(was)
		}
		if midi > 0 {
			f.pressed[pointer] = midi
			keys.noteOn(midi)
		}
	}
	at := func(e js.Value) int {
		el := dom.Doc.Call("elementFromPoint", e.Get("clientX"), e.Get("clientY"))
		if el.Truthy() {
			el = el.Call("closest", "#fm-keys [data-key]")
		}
		if !el.Truthy() {
			return 0
		}
		m, _ := strconv.Atoi(el.Call("getAttribute", "data-key").String()) //nolint:errcheck // written above
		return m
	}
	pointer := func(e js.Value) string { return strconv.Itoa(e.Get("pointerId").Int()) }
	dom.On(bed, "pointerdown", func(_ js.Value, a []js.Value) any {
		hold(pointer(a[0]), at(a[0]))
		return nil
	})
	dom.On(bed, "contextmenu", func(_ js.Value, a []js.Value) any {
		a[0].Call("preventDefault") // a long press is a long note
		return nil
	})
	dom.On(dom.Doc, "pointermove", func(_ js.Value, a []js.Value) any {
		if _, down := f.pressed[pointer(a[0])]; down {
			if m := at(a[0]); m > 0 {
				hold(pointer(a[0]), m)
			}
		}
		return nil
	})
	for _, ev := range []string{"pointerup", "pointercancel"} {
		dom.On(dom.Doc, ev, func(_ js.Value, a []js.Value) any {
			hold(pointer(a[0]), 0)
			return nil
		})
	}
	press := func(e js.Value) (int, bool) {
		k := e.Get("key").String()
		m := e.Get("target").Get("dataset").Get("key")
		if (k != "Enter" && k != " ") || !m.Truthy() {
			return 0, false
		}
		n, err := strconv.Atoi(m.String())
		return n, err == nil
	}
	dom.On(bed, "keydown", func(_ js.Value, a []js.Value) any {
		if m, ok := press(a[0]); ok && !a[0].Get("repeat").Bool() {
			hold("keyboard", m)
		}
		return nil
	})
	dom.On(bed, "keyup", func(_ js.Value, a []js.Value) any {
		if _, ok := press(a[0]); ok {
			hold("keyboard", 0)
		}
		return nil
	})
}

// keyLit shows a key of the strip held or let go.
func (f *firstMinuteStage) keyLit(midi int, held bool) {
	if !f.on || !f.el.Truthy() {
		return
	}
	if el := f.el.Call("querySelector", `[data-key="`+strconv.Itoa(midi)+`"]`); el.Truthy() {
		el.Get("classList").Call("toggle", "held", held)
	}
}

// firstMinuteRestsAfter is how long the opening picture draws before it holds
// still for a visitor who asked for less motion, in milliseconds.
const firstMinuteRestsAfter = 2500

// ready is called once the page is up. The first key pressed reaches the
// button, since the terminal had the focus and is out of sight; and for a
// visitor who asked for less motion the opening picture comes to rest. The
// scenes move, being pressed for.
func (f *firstMinuteStage) ready() {
	if !f.on {
		return
	}
	f.focus("fm-start")
	if f.still {
		f.later(firstMinuteRestsAfter, func() { run.paused = true })
	}
}

func (f *firstMinuteStage) focus(id string) {
	dom.Doc.Call("getElementById", id).Call("focus", map[string]any{"preventScroll": true})
}
