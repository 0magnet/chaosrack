//go:build js && wasm && !canvasonly

package attractor

// The key editor: a scene's controls as lanes of keyframes over its time,
// as a sync tracker shows them (GNU Rocket). A key moved while the scene is
// paused shows on the rack at once, and the ruler seeks the scene, its
// music with it, so a key is set against the moment it is for.
//
// Click a lane to add a key there, drag a key to move it, shift-click it
// to change its curve, and right-click or double-click it to take it away.
// Save writes the sheet render --keys reads and a scene can carry
// (scenekit.Sheet).

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// sceneKeysHit is how near a key a press must be to take it, in CSS pixels.
const sceneKeysHit = 7

// sceneKeys is the key editor for the scene playing.
type sceneKeys struct {
	s      *scenePlayer
	panel  js.Value
	ruler  js.Value
	clock  js.Value
	play   js.Value
	lanes  []sceneKeysLane
	sheet  *scenekit.Sheet
	length float64 // seconds the lanes span
	funcs  []js.Func
	drag   *scenekit.Key
	// recording has a knob turned on the bar, or by MIDI, write keys as it
	// turns. touched is the time of the last key each control wrote.
	recording bool
	rec       js.Value
	touched   map[string]float64
}

// sceneKeysLane is one control's lane.
type sceneKeysLane struct {
	ctl    scenekit.Control
	canvas js.Value
}

// openKeys opens the key editor on the scene's controls, or closes it.
func (s *scenePlayer) openKeys() {
	if s.keys != nil {
		s.keys.close()
		s.keys = nil
		return
	}
	if s.cond == nil {
		return
	}
	sh := s.cond.Sheet()
	if sh == nil {
		sh = &scenekit.Sheet{Tracks: map[string][]scenekit.Key{}}
		if err := s.cond.SetSheet(sh); err != nil {
			s.say(err.Error())
			return
		}
	}
	k := &sceneKeys{s: s, sheet: sh, length: sceneLength(s)}
	k.build()
	s.keys = k
}

// sceneLength is how long the editor's lanes run: the scene's loop, its
// track, or a minute.
func sceneLength(s *scenePlayer) float64 {
	if n := s.cond.LoopSamples(); n > 0 {
		return float64(n) / float64(s.rate)
	}
	if l, _ := s.cond.Track(); len(l) > 0 {
		return float64(len(l)) / float64(s.rate)
	}
	return 60
}

func (k *sceneKeys) on(e js.Value, kind string, f func(ev js.Value)) {
	fn := js.FuncOf(func(_ js.Value, a []js.Value) any {
		var ev js.Value
		if len(a) > 0 {
			ev = a[0]
		}
		f(ev)
		return nil
	})
	k.funcs = append(k.funcs, fn)
	e.Call("addEventListener", kind, fn)
}

func sceneKeysElement(tag, class, text string) js.Value {
	e := dom.Doc.Call("createElement", tag)
	if class != "" {
		e.Set("className", class)
	}
	if text != "" {
		e.Set("textContent", text)
	}
	return e
}

// build puts the editor up: its transport, its ruler and a lane for each
// control.
func (k *sceneKeys) build() {
	k.panel = sceneKeysElement("div", "scene-keys", "")
	top := sceneKeysElement("div", "scene-keys-top", "")
	k.play = sceneKeysElement("button", "", "❚❚")
	k.on(k.play, "click", func(js.Value) { k.s.pause(!k.s.paused) })
	k.clock = sceneKeysElement("span", "scene-keys-clock", "")
	top.Call("appendChild", k.play)
	k.rec = sceneKeysElement("button", "scene-keys-rec", "● rec")
	k.rec.Set("title", "write keys from the knobs, on the bar or by MIDI, as they turn")
	k.on(k.rec, "click", func(js.Value) { k.recordSet(!k.recording) })
	top.Call("appendChild", k.rec)
	top.Call("appendChild", k.clock)
	open := sceneKeysElement("input", "", "")
	open.Set("type", "file")
	open.Set("accept", ".json,application/json")
	open.Get("style").Set("display", "none")
	k.on(open, "change", func(js.Value) {
		f := open.Get("files").Index(0)
		if f.Truthy() {
			go k.s.loadKeys(f)
		}
	})
	for _, b := range []struct {
		label, title string
		do           func()
	}{
		{"open", "read a sheet of keys", func() { open.Call("click") }},
		{"save", "write the keys as a sheet, for render --keys or for the scene to carry", k.save},
		{"clear", "take every key away", func() {
			clear(k.sheet.Tracks)
			k.changed()
		}},
		{"✕", "close the key editor", func() { k.s.openKeys() }},
	} {
		btn := sceneKeysElement("button", "", b.label)
		btn.Set("title", b.title)
		k.on(btn, "click", func(js.Value) { b.do() })
		top.Call("appendChild", btn)
	}
	top.Call("appendChild", open)
	k.panel.Call("appendChild", top)
	k.ruler = sceneKeysElement("canvas", "scene-keys-ruler", "")
	k.ruler.Set("title", "click or drag to seek")
	k.panel.Call("appendChild", sceneKeysRow("time", k.ruler))
	seeking := false
	k.on(k.ruler, "pointerdown", func(ev js.Value) {
		seeking = true
		k.ruler.Call("setPointerCapture", ev.Get("pointerId"))
		k.seekTo(ev)
	})
	k.on(k.ruler, "pointermove", func(ev js.Value) {
		if seeking {
			k.seekTo(ev)
		}
	})
	k.on(k.ruler, "pointerup", func(js.Value) { seeking = false })
	for _, c := range k.s.cond.Plan().Controls {
		label := c.Label
		if label == "" {
			label = c.Name
		}
		lane := sceneKeysLane{ctl: c, canvas: sceneKeysElement("canvas", "scene-keys-lane", "")}
		lane.canvas.Set("title", "click to add a key, drag to move, shift-click for its curve, right-click to take it away")
		k.panel.Call("appendChild", sceneKeysRow(label, lane.canvas))
		k.wireLane(lane)
		k.lanes = append(k.lanes, lane)
	}
	dom.Doc.Get("body").Call("appendChild", k.panel)
	k.draw()
}

func sceneKeysRow(label string, canvas js.Value) js.Value {
	row := sceneKeysElement("div", "scene-keys-row", "")
	row.Call("appendChild", sceneKeysElement("span", "scene-keys-name", label))
	row.Call("appendChild", canvas)
	return row
}

// close takes the editor down. The keys stay with the scene.
func (k *sceneKeys) close() {
	if k == nil {
		return
	}
	k.panel.Call("remove")
	for _, f := range k.funcs {
		f.Release()
	}
	k.funcs = nil
}

// seekTo seeks the scene to where ev is on the ruler.
func (k *sceneKeys) seekTo(ev js.Value) {
	t, _ := k.at(k.ruler, ev)
	k.s.seek(t)
	k.draw()
}

// at is where ev is on canvas: its time, and its height from 0 at the
// bottom to 1 at the top.
func (k *sceneKeys) at(canvas, ev js.Value) (t, y float64) {
	r := canvas.Call("getBoundingClientRect")
	w, h := r.Get("width").Float(), r.Get("height").Float()
	x := ev.Get("clientX").Float() - r.Get("left").Float()
	y = 1 - (ev.Get("clientY").Float()-r.Get("top").Float())/h
	return min(max(x/w, 0), 1) * k.length, min(max(y, 0), 1)
}

// laneValue is a lane's value at height y, 0 to 1.
func laneValue(c scenekit.Control, y float64) float64 {
	switch c.Type {
	case scenekit.ControlToggle:
		return math.Round(y)
	case scenekit.ControlChoice:
		return math.Round(y * float64(max(len(c.Options)-1, 0)))
	}
	lo, hi := laneRange(c)
	return lo + y*(hi-lo)
}

// laneHeight is the inverse of laneValue.
func laneHeight(c scenekit.Control, v float64) float64 {
	switch c.Type {
	case scenekit.ControlToggle:
		return v
	case scenekit.ControlChoice:
		return v / float64(max(len(c.Options)-1, 1))
	}
	lo, hi := laneRange(c)
	return (v - lo) / (hi - lo)
}

func laneRange(c scenekit.Control) (lo, hi float64) {
	if c.Max > c.Min {
		return c.Min, c.Max
	}
	return 0, 1
}

// keyNear is the index of the key in keys nearest t on canvas, within
// sceneKeysHit, or -1.
func (k *sceneKeys) keyNear(canvas js.Value, keys []scenekit.Key, t float64) int {
	w := canvas.Call("getBoundingClientRect").Get("width").Float()
	best, near := -1, float64(sceneKeysHit)
	for i, key := range keys {
		if d := math.Abs(key.At-t) / k.length * w; d <= near {
			best, near = i, d
		}
	}
	return best
}

// wireLane answers presses on a lane.
func (k *sceneKeys) wireLane(lane sceneKeysLane) {
	name := lane.ctl.Name
	k.on(lane.canvas, "pointerdown", func(ev js.Value) {
		if ev.Get("button").Int() != 0 {
			return
		}
		t, y := k.at(lane.canvas, ev)
		keys := k.sheet.Tracks[name]
		i := k.keyNear(lane.canvas, keys, t)
		switch {
		case i >= 0 && ev.Get("shiftKey").Bool():
			keys[i].Curve = (keys[i].Curve + 1) % (scenekit.CurveExp + 1)
			k.changed()
			return
		case i < 0:
			keys = append(keys, scenekit.Key{At: t, V: laneValue(lane.ctl, y)})
			i = len(keys) - 1
			k.sheet.Tracks[name] = keys
			k.changed()
		}
		k.drag = &k.sheet.Tracks[name][i]
		lane.canvas.Call("setPointerCapture", ev.Get("pointerId"))
	})
	k.on(lane.canvas, "pointermove", func(ev js.Value) {
		if k.drag == nil {
			return
		}
		t, y := k.at(lane.canvas, ev)
		k.drag.At, k.drag.V = t, laneValue(lane.ctl, y)
		k.changed()
	})
	k.on(lane.canvas, "pointerup", func(js.Value) {
		if k.drag != nil {
			k.drag = nil
			slices.SortFunc(k.sheet.Tracks[name], func(a, b scenekit.Key) int {
				return cmpFloat(a.At, b.At)
			})
			k.changed()
		}
	})
	remove := func(ev js.Value) {
		ev.Call("preventDefault")
		t, _ := k.at(lane.canvas, ev)
		keys := k.sheet.Tracks[name]
		if i := k.keyNear(lane.canvas, keys, t); i >= 0 {
			k.sheet.Tracks[name] = slices.Delete(keys, i, i+1)
			if len(k.sheet.Tracks[name]) == 0 {
				delete(k.sheet.Tracks, name)
			}
			k.changed()
		}
	}
	k.on(lane.canvas, "contextmenu", remove)
	k.on(lane.canvas, "dblclick", remove)
}

// changed shows a change to the keys: on the rack at once while paused, and
// in the lanes.
func (k *sceneKeys) changed() {
	if k.s.paused {
		k.s.preview()
	}
	k.draw()
}

// recordSet starts or stops recording.
func (k *sceneKeys) recordSet(on bool) {
	if on && k.sheet.Beats {
		k.s.say("keys counted in beats are not recorded")
		on = false
	}
	k.recording, k.touched = on, map[string]float64{}
	class := "scene-keys-rec"
	if on {
		class += " scene-keys-recording"
	}
	k.rec.Set("className", class)
}

// record writes control name's turn to v, from was, as a key at the time
// heard (keysRecorded).
func (k *sceneKeys) record(name string, v, was float64) {
	pass := -1.0
	if last, ok := k.touched[name]; ok && !k.s.paused {
		pass = last
	}
	keys, at := keysRecorded(k.sheet.Tracks[name], k.s.heardTime(), v, was, pass, !k.s.paused)
	k.sheet.Tracks[name] = keys
	k.touched[name] = at
	k.changed()
}

// save writes the sheet as a file the browser downloads.
func (k *sceneKeys) save() {
	b, err := json.MarshalIndent(k.sheet, "", "  ")
	if err != nil {
		k.s.say(err.Error())
		return
	}
	parts := js.Global().Get("Array").New(string(b) + "\n")
	opts := js.Global().Get("Object").New()
	opts.Set("type", "application/json")
	blob := js.Global().Get("Blob").New(parts, opts)
	url := js.Global().Get("URL").Call("createObjectURL", blob)
	a := dom.Doc.Call("createElement", "a")
	a.Set("href", url)
	a.Set("download", "keys.json")
	a.Call("click")
	js.Global().Get("URL").Call("revokeObjectURL", url)
}

// loadKeys reads a sheet from the file f and has the scene follow it.
func (s *scenePlayer) loadKeys(f js.Value) {
	text, err := awaitText(f)
	if err == nil {
		var sh scenekit.Sheet
		if err = json.Unmarshal([]byte(text), &sh); err == nil && s.cond != nil {
			if sh.Tracks == nil {
				sh.Tracks = map[string][]scenekit.Key{}
			}
			err = s.cond.SetSheet(&sh)
			if err == nil && s.keys != nil {
				s.keys.sheet = &sh
				s.keys.changed()
			}
		}
	}
	if err != nil {
		s.say(fmt.Sprintf("keys %s: %v", f.Get("name").String(), err))
	}
}

// draw draws the ruler and the lanes, with the scene's time across them.
func (k *sceneKeys) draw() {
	if k == nil || k.s.cond == nil {
		return
	}
	t := k.s.heardTime()
	k.clock.Set("textContent", strconv.FormatFloat(t, 'f', 2, 64)+" s")
	if k.s.paused {
		k.play.Set("textContent", "▶")
	} else {
		k.play.Set("textContent", "❚❚")
	}
	ctx, w, h := k.canvas(k.ruler)
	ctx.Set("fillStyle", "#111")
	ctx.Call("fillRect", 0, 0, w, h)
	ctx.Set("fillStyle", "#888")
	step := sceneKeysTick(k.length)
	for s := 0.0; s <= k.length; s += step {
		x := s / k.length * w
		ctx.Call("fillRect", x, h*0.55, 1, h*0.45)
		ctx.Call("fillText", strconv.FormatFloat(s, 'f', -1, 64), x+3, h*0.5)
	}
	k.playhead(ctx, t, w, h)
	for _, lane := range k.lanes {
		k.drawLane(lane, t)
	}
}

// sceneKeysTick is the seconds between the ruler's marks.
func sceneKeysTick(length float64) float64 {
	for _, s := range []float64{1, 2, 5, 10, 15, 30, 60} {
		if length/s <= 16 {
			return s
		}
	}
	return 120
}

// canvas sizes c to its box at the screen's pixel density and gives its
// context, scaled to CSS pixels, and its width and height in them.
func (k *sceneKeys) canvas(c js.Value) (ctx js.Value, w, h float64) {
	r := c.Call("getBoundingClientRect")
	w, h = r.Get("width").Float(), r.Get("height").Float()
	dpr := js.Global().Get("devicePixelRatio").Float()
	if pw, ph := int(w*dpr), int(h*dpr); c.Get("width").Int() != pw || c.Get("height").Int() != ph {
		c.Set("width", pw)
		c.Set("height", ph)
	}
	ctx = c.Call("getContext", "2d")
	ctx.Call("setTransform", dpr, 0, 0, dpr, 0, 0)
	ctx.Set("font", "10px monospace")
	return ctx, w, h
}

func (k *sceneKeys) playhead(ctx js.Value, t, w, h float64) {
	ctx.Set("fillStyle", "#f44")
	ctx.Call("fillRect", t/k.length*w, 0, 1, h)
}

// drawLane draws a lane: its curve through its keys, the keys, and the
// value the scene is given now.
func (k *sceneKeys) drawLane(lane sceneKeysLane, t float64) {
	ctx, w, h := k.canvas(lane.canvas)
	ctx.Set("fillStyle", "#181818")
	ctx.Call("fillRect", 0, 0, w, h)
	keys := k.sheet.Tracks[lane.ctl.Name]
	yOf := func(v float64) float64 { return (1-laneHeight(lane.ctl, v))*(h-6) + 3 }
	if len(keys) > 0 {
		sorted := slices.Clone(keys)
		slices.SortFunc(sorted, func(a, b scenekit.Key) int { return cmpFloat(a.At, b.At) })
		ctx.Set("strokeStyle", "#6cf")
		ctx.Call("beginPath")
		for x := 0.0; x <= w; x++ {
			v := scenekit.Keys(x/w*k.length, sorted...)
			if x == 0 {
				ctx.Call("moveTo", x, yOf(v))
			} else {
				ctx.Call("lineTo", x, yOf(v))
			}
		}
		ctx.Call("stroke")
		for _, key := range keys {
			ctx.Set("fillStyle", sceneKeysCurveColor[key.Curve])
			ctx.Call("fillRect", key.At/k.length*w-3, yOf(key.V)-3, 7, 7)
		}
	} else {
		ctx.Set("fillStyle", "#555")
		ctx.Call("fillText", "no keys: the knob sets it", 4, h/2+3)
	}
	k.playhead(ctx, t, w, h)
}

// sceneKeysCurveColor tells a key's curve by its color: smooth, linear,
// step, ramp, ease-out, exponential.
var sceneKeysCurveColor = map[scenekit.Curve]string{
	scenekit.CurveSmooth:  "#fff",
	scenekit.CurveLinear:  "#6f6",
	scenekit.CurveStep:    "#fc4",
	scenekit.CurveRamp:    "#f6f",
	scenekit.CurveEaseOut: "#6cf",
	scenekit.CurveExp:     "#f84",
}

// awaitText is the text of the file f, read on the calling goroutine.
func awaitText(f js.Value) (string, error) {
	v, err := scene.Await(f.Call("text"))
	if err != nil {
		return "", err
	}
	return v.String(), nil
}
