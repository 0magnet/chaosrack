//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/wander"
)

// The Wander module (pkg/wander): a chaotic flow as three slow voltages. They
// are three columns of the Mixer and three sources of the Mod matrix, and the
// module's own knobs put them on the Synth bay's notes (synthsway_js.go).
// Nothing of it runs until one of them is used.

const (
	// wanderLead is how far ahead of the audio clock the voltages are made.
	// They move slowly, so the page has time to be late.
	wanderLead = 0.1
	// wanderLinger is how long they are made after their last use, in ms,
	// while the gains they went through come down.
	wanderLinger = 400
)

type wanderRack struct {
	player *wander.Player
	voice  sonifier
	now    [3]float64 // the voltages as they are heard, once a frame
	outs   [3]js.Value
	used   float64 // when the sound last used them, in ms
	looked bool

	screen, pen js.Value
	path        js.Value // the path, drawn once for each flow and loop
	drawn       wanderDrawn
}

// wanderDrawn is what the screen shows.
type wanderDrawn struct {
	now  [3]float64
	flow string
	loop int
	w, h int
}

var wandering = wanderRack{player: wander.NewPlayer()}

// out is output c on ctx, standing at 0 until the voltages are made.
func (w *wanderRack) out(ctx js.Value, c int) js.Value {
	if !w.outs[c].Truthy() {
		w.outs[c] = ctx.Call("createGain")
	}
	return w.outs[c]
}

// sounds reports whether the sound uses the voltages: a pin of the Mixer's,
// or notes they move once there is any sound.
func (w *wanderRack) sounds() bool {
	for _, k := range wander.Columns {
		s := mixSrcIndex(k)
		for r := range mixer.pin {
			if mixer.pin[r][s] != 0 {
				return true
			}
		}
	}
	return len(audioCtxUsers) > 0 && w.sways()
}

// sways reports whether they move the notes of the Keys or of the Looper.
func (w *wanderRack) sways() bool {
	if synth.Swayed() {
		return true
	}
	if !loops.loop.Sounding() {
		return false
	}
	for i := range loops.layers {
		if loops.layers[i].sound.Swayed() {
			return true
		}
	}
	return false
}

// routed reports whether they move a knob by the Mod matrix.
func (w *wanderRack) routed() bool {
	for _, m := range pmod.params {
		if m.level != 0 && IsWanderModSource(m.channel) {
			return true
		}
	}
	return false
}

// sync starts making the voltages for the sound when it uses them, and stops
// some time after it has stopped using them.
func (w *wanderRack) sync() {
	switch {
	case w.sounds():
		w.used = perfNowMS()
		w.voice.start(sonifierPlays{
			render: w.player.Render, stats: "chaosrackWander", hold: true, least: wanderLead,
			into: func(ctx js.Value, c int) js.Value {
				g, first := w.outs[c], !w.outs[c].Truthy()
				if first {
					g = w.out(ctx, c)
				}
				if s := mixIn(wander.Columns[c]); s.Truthy() {
					g.Call("connect", s) // again changes nothing
				}
				return g
			},
		})
	case w.voice.active && perfNowMS()-w.used > wanderLinger:
		w.voice.stop()
	}
}

// frame moves the voltages on to this frame, and the screen with them.
func (w *wanderRack) frame() {
	w.sync()
	if !w.voice.active && !w.routed() && !w.sways() {
		if w.looked {
			w.player.Rest()
			w.looked = false
		}
		w.now = w.player.Now()
		w.draw()
		return
	}
	w.looked = true
	ahead, sounding := w.voice.ahead()
	w.now = w.player.Look(frameNowMs/1000, ahead, sounding)
	w.draw()
}

// ahead is how many seconds of what was made are yet to be heard, and whether
// the audio clock is running through them.
func (so *sonifier) ahead() (float64, bool) {
	if !so.active || !so.node.Truthy() {
		return 0, false
	}
	ctx := so.node.Get("context")
	if ctx.Get("state").String() != "running" {
		return 0, false
	}
	if !so.worklet {
		return 0, true
	}
	return max(so.sent/ctx.Get("sampleRate").Float()-ctx.Get("currentTime").Float(), 0), true
}

// wanderBlock is from through the highpass before the speakers.
func wanderBlock(ctx, from js.Value) js.Value {
	f := ctx.Call("createBiquadFilter")
	f.Set("type", "highpass")
	f.Get("frequency").Set("value", WanderBlockHz)
	f.Get("Q").Set("value", WanderBlockQ)
	from.Call("connect", f)
	return f
}

// ── the module ───────────────────────────────────────────────────────────

// page is what the module's controls do.
func (w *wanderRack) page() modulePage {
	p := modulePage{
		turned: map[string]func(float64){wander.ControlRate: func(v float64) { w.player.RateSet(wander.RateOfKnob(v)) }},
		picked: map[string]func(string){
			wander.ControlFlow: w.player.FlowSet,
			wander.ControlLoop: func(v string) { w.player.LoopSet(int(parseOr0(v))) },
		},
		switched: map[string]func(bool){wander.ControlFreeze: w.player.FreezeSet},
		pressed:  map[string]func(){wander.ControlRestart: w.player.Restart},
		screened: func(screen js.Value) { w.screen = screen },
		frame:    w.frame,
	}
	for i, c := range keysynth.SwayControls {
		p.picked[c.Dest] = func(v string) { synth.Sway[i].Dest = v; lfo.update() }
		p.turned[c.Depth] = func(float64) { lfo.update() }
	}
	return p
}

// draw shows the path and the beam, when either has changed.
func (w *wanderRack) draw() {
	if !w.screen.Truthy() || !onScreen.moduleOnScreen(wander.Screen) {
		return
	}
	d := wanderDrawn{now: w.now, w: w.screen.Get("clientWidth").Int(), h: w.screen.Get("clientHeight").Int()}
	d.flow, d.loop = w.player.Showing()
	if d.w < 8 || d.h < 8 || d == w.drawn {
		return
	}
	if d.flow != w.drawn.flow || d.loop != w.drawn.loop || d.w != w.drawn.w || d.h != w.drawn.h {
		w.pathDraw(d.w, d.h)
	}
	w.drawn = d
	c := w.pen
	c.Call("drawImage", w.path, 0, 0)
	trail := w.player.Trail()
	k := WanderLineWidth(float64(d.h))
	for _, p := range WanderTrailParts(len(trail)) {
		wanderLine(c, trail[p.From:p.To], d.w, d.h, 1.6*k, p.Alpha)
	}
	at := WanderPlace(trail[len(trail)-1], float64(d.w), float64(d.h))
	for _, s := range []struct {
		color string
		r     float64
	}{{wanderColor(0.3), 4.5 * k}, {"#e6fff0", 2.25 * k}} {
		c.Set("fillStyle", s.color)
		c.Call("beginPath")
		c.Call("arc", at[0], at[1], s.r, 0, 7)
		c.Call("fill")
	}
}

// pathDraw draws the whole path on a canvas of its own.
func (w *wanderRack) pathDraw(wide, high int) {
	w.screen.Set("width", wide)
	w.screen.Set("height", high)
	w.pen = w.screen.Call("getContext", "2d")
	w.path = dom.Doc.Call("createElement", "canvas")
	w.path.Set("width", wide)
	w.path.Set("height", high)
	c := w.path.Call("getContext", "2d")
	c.Set("fillStyle", "#050807")
	c.Call("fillRect", 0, 0, wide, high)
	wanderLine(c, w.player.Shape(), wide, high, WanderLineWidth(float64(high)), WanderPathAlpha)
}

func wanderLine(c js.Value, ps [][2]float64, wide, high int, width, alpha float64) {
	c.Set("strokeStyle", wanderColor(alpha))
	c.Set("lineWidth", width)
	c.Set("lineJoin", "round")
	c.Call("beginPath")
	for i, p := range ps {
		at := WanderPlace(p, float64(wide), float64(high))
		if i == 0 {
			c.Call("moveTo", at[0], at[1])
		} else {
			c.Call("lineTo", at[0], at[1])
		}
	}
	c.Call("stroke")
}

func wanderColor(alpha float64) string {
	b := WanderBeam
	return "rgba(" + strconv.Itoa(int(b[0])) + "," + strconv.Itoa(int(b[1])) + "," + strconv.Itoa(int(b[2])) + "," + strconv.FormatFloat(alpha, 'f', 3, 64) + ")"
}
