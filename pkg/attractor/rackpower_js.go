//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/looper"
)

// The Console's Power switch: the mains of everything in the rack. This is
// the one place that knows whether it is on (rackPowered), and the class on
// the body is what the stylesheet darkens the panel by.
//
// Off, the frame loop draws and computes nothing, the page's sound fades and
// its clock stops, and what a hand does to an electronic control is not
// taken. Print, switches and knobs with a pointer are mechanical and may
// still be turned. MODEL's OFF is another thing: no model, the rest on.

// rackPowerID is the Power switch's control.
const rackPowerID = controlspec.PowerID

// rackUnpoweredClass marks the body of a rack without power (panel.css,
// pkg/rackpic collect.js).
const rackUnpoweredClass = "rack-unpowered"

// rackPowerFade is how long the sound takes to go and to come, in seconds:
// short, and long enough not to click.
const rackPowerFade = 0.02

// rackPower is the switch as it is, and what was on as it went off.
var rackPower struct {
	off       bool
	untouched bool   // the Matrix stood silent with RUN on since the page opened
	capture   bool   // the capture was open
	camFile   string // the file the camera showed
}

// rackPowered reports whether the rack has power.
func rackPowered() bool { return !rackPower.off }

// wirePowerSwitch has the Power switch switch the rack's power.
func wirePowerSwitch() {
	sw := dom.Doc.Call("getElementById", rackPowerID)
	if !sw.Truthy() {
		return
	}
	dom.On(sw, "change", func(js.Value, []js.Value) any {
		rackPowerSet(sw.Get("checked").Bool())
		return nil
	})
	rackPowerHandsWire()
}

// rackPowerSet switches the power of everything in the rack.
func rackPowerSet(on bool) {
	if on == rackPowered() {
		return
	}
	if on {
		rackPowerUp()
	} else {
		rackPowerDown()
	}
	updateInfoOverlay()
}

// rackPowerDown takes the power away. A take under way is finished and saved
// first, while there is still something to record.
func rackPowerDown() {
	setSwitch("rec-sw", false)
	wavRec.end()
	keys.allOff()
	player.halt()
	loops.powerCut()
	scenePlaying.pause(true)
	replay.stop()
	rackPower.off = true
	dom.Body.Get("classList").Call("add", rackUnpoweredClass)
	speakers.powerSet(false)
	clearScreen()
	glctx.GL.Call("clear", glctx.Types.DepthBufferBit)

	rackPower.untouched = tm.run && !tm.ctx.Truthy()
	rackPower.capture = aud.source != nil
	rackPower.camFile = cam.fileURL
	camOn := checkedOn(camSwitch)
	radio.powerCut()
	video.powerCut()
	cam.set(false)
	switchLeave(camSwitch, camOn)
	aud.captureClose()

	keys.powerCut()
	tm.powerCut()
	drums.hits.cut()
	rhy.hits.cut()
	effects.powerCut()
}

// rackPowerUp gives the power back: each module comes on as its own switch
// is set now.
func rackPowerUp() {
	rackPower.off = false
	dom.Body.Get("classList").Call("remove", rackUnpoweredClass)
	speakers.powerSet(true)
	for _, p := range []*screenPower{&recScreenPower, &viewScreenPower} {
		p.invalidate()
	}
	if tm.run && !rackPower.untouched {
		tm.ensureGraph()
	}
	gen.audioSync()
	son.sync()
	if feed.on && !feed.out.Truthy() {
		feed.switchSet(true)
	}
	effects.update()
	radio.powerBack()
	if checkedOn(camSwitch) {
		cam.fileURL = rackPower.camFile
	}
	video.powerBack()
	cam.set(checkedOn(camSwitch))
	if rackPower.capture {
		aud.captureAgain() // a station on the air is the capture already
	}
}

// switchLeave puts switch id where it stood, without its change being heard:
// the power going does not move a switch.
func switchLeave(id string, on bool) {
	if sw := dom.Doc.Call("getElementById", id); sw.Truthy() {
		sw.Set("checked", on)
	}
}

// rackPowerElectronic is what takes no hand without power: buttons, encoders
// (a knob with a ring of LEDs and no pointer), their lit positions, lists,
// text fields, pads and pins. Switches and knobs with a pointer are not.
const rackPowerElectronic = `button,select,input:not(.sw),textarea,canvas,` +
	`:is(.dmdcell,.ledsel,.ledring) :is(.knobb,.knob-dial-lab,.knob-dial-dot,.knob-dial-wave,.ph-trace),` +
	`.trio-btn,.tm-cell,.mxpin,.eqstrip,.rhythm-tab,.gen-piano,.loop-press,.radio-scale,[data-press]`

// rackPowerRefuses reports whether a hand on el does nothing for want of
// power. The page's own bar is no part of the rack.
func rackPowerRefuses(el js.Value) bool {
	if rackPowered() || !el.Truthy() || !el.Get("closest").Truthy() {
		return false
	}
	if el.Get("id").String() == "gocanvas" {
		return true
	}
	part := el.Call("closest", rackPowerElectronic)
	return part.Truthy() && part.Call("closest", ".modules").Truthy() && !part.Call("closest", "#dock-controls").Truthy()
}

// rackPowerHandsWire stops what a hand does to an electronic control before
// the control hears of it.
func rackPowerHandsWire() {
	hear := dom.FuncOf(func(_ js.Value, a []js.Value) any {
		if rackPowered() {
			return nil
		}
		e := a[0]
		if !rackPowerRefuses(e.Get("target")) {
			return nil
		}
		switch e.Get("type").String() {
		case "keydown":
			// Leaving the control and the browser's own keys go on.
			if k := e.Get("key"); k.Type() != js.TypeString || k.String() == "Tab" || k.String() == "Escape" || len(k.String()) > 1 && k.String()[0] == 'F' {
				return nil
			}
			e.Call("preventDefault")
		case "mousedown", "click":
			e.Call("preventDefault") // no list opens and no field takes the keyboard
		}
		e.Call("stopImmediatePropagation")
		return nil
	})
	opts := map[string]any{"capture": true, "passive": false}
	for _, kind := range []string{"pointerdown", "mousedown", "touchstart", "click", "dblclick", "wheel", "keydown"} {
		js.Global().Call("addEventListener", kind, hear, opts)
	}
}

// ── sound ────────────────────────────────────────────────────────────────

// speakerSwitch is the last thing in the way of the page's sound to the
// speakers, which the rack's power opens and closes.
type speakerSwitch struct {
	gain js.Value
	rest js.Func // stops the audio clock once the sound has gone
}

var speakers speakerSwitch

// into is where what is to be heard on ctx connects.
func (s *speakerSwitch) into(ctx js.Value) js.Value {
	if !s.gain.Truthy() || !s.gain.Get("context").Equal(ctx) {
		s.gain = ctx.Call("createGain")
		s.gain.Call("connect", ctx.Get("destination"))
	}
	return s.gain
}

// powerSet fades the sound in or out. Out, the audio clock stops after it, so
// that nothing is computed for sound nobody hears.
func (s *speakerSwitch) powerSet(on bool) {
	ctx := sharedAudioCtx
	if !ctx.Truthy() {
		return
	}
	g := s.into(ctx).Get("gain")
	now := ctx.Get("currentTime").Float()
	from, to := 1, 0
	if on {
		from, to = 0, 1
	}
	g.Call("cancelScheduledValues", now)
	g.Call("setValueAtTime", from, now)
	g.Call("linearRampToValueAtTime", to, now+rackPowerFade)
	if on {
		if len(audioCtxUsers) > 0 {
			audioCtxResume()
		}
		return
	}
	if s.rest.IsUndefined() {
		s.rest = js.FuncOf(func(js.Value, []js.Value) any {
			if !rackPowered() {
				own.say(audiosrc.OwnStopping)
				sharedAudioCtx.Call("suspend")
			}
			return nil
		})
	}
	js.Global().Call("setTimeout", s.rest, 3*1000*rackPowerFade)
}

// audioCtxResume starts the shared context, if the rack has power.
func audioCtxResume() {
	if rackPowered() && sharedAudioCtx.Truthy() {
		sharedAudioCtx.Call("resume")
	}
}

// hitBus is what single hits are played into on their way to an instrument's
// level, so that all of them can be cut at once.
type hitBus struct{ node js.Value }

// into is the bus on its way to level.
func (b *hitBus) into(level js.Value) js.Value {
	if !b.node.Truthy() {
		b.node = level.Get("context").Call("createGain")
		b.node.Call("connect", level)
	}
	return b.node
}

// cut lets every hit played into the bus go unheard.
func (b *hitBus) cut() {
	if b.node.Truthy() {
		b.node.Call("disconnect")
	}
	b.node = js.Undefined()
}

// cut stops every note of the pool, as a synthesizer without power has none
// left to ring when it comes back.
func (k *voicePool) cut() {
	if !sharedAudioCtx.Truthy() {
		return
	}
	now := sharedAudioCtx.Get("currentTime").Float()
	for _, v := range k.notes {
		if v.end == 0 || v.end > now {
			v.steal(now)
		}
	}
	k.notes, k.taken = k.notes[:0], k.taken[:0]
}

// cut empties the room: what its echo and its reverb held is gone, and they
// are made anew as the knobs are.
func (r *synthRoom) cut() {
	if !r.from.Truthy() {
		return
	}
	if r.echoing {
		r.echoFed.Call("disconnect", r.echoIn)
	}
	if r.verbing {
		r.verbFed.Call("disconnect", r.verb)
	}
	reverbEnd(r.verb)
	for _, n := range []js.Value{r.echoIn, r.turns, r.echoOut, r.verb, r.verbOut} {
		if n.Truthy() {
			n.Call("disconnect")
		}
	}
	r.echoIn, r.turns, r.echoOut, r.verb, r.verbOut = js.Undefined(), js.Undefined(), js.Undefined(), js.Undefined(), js.Undefined()
	r.echoing, r.verbing, r.size, r.echoBusy = false, false, 0, 0
	r.update()
}

func (k *keyboard) powerCut() {
	k.voicePool.cut()
	k.room.cut()
}

// powerCut stops the Matrix where a cut of the power leaves a sequencer: at
// its first step, with RUN where it stands.
func (to *tonematrix) powerCut() {
	to.synth.cut()
	to.pings.cut()
	to.room.cut()
	to.step, to.next = 0, 0
	to.due, to.ddue = to.due[:0], to.ddue[:0]
	to.setPH(-1)
	to.setDrumPH(-1)
	rhy.lightLamp(-1)
}

// powerCut stops the loop. Its layers are kept.
func (l *loopRack) powerCut() {
	if !l.ctx.Truthy() {
		return
	}
	l.push(looper.ControlStop)
	for i := range l.layers {
		l.layers[i].pool.cut()
		l.layers[i].room.cut()
	}
}

// powerCut takes the effects' lanes away with what they hold. update makes
// them again.
func (e *effectsRack) powerCut() {
	for _, l := range e.lanes {
		l.over()
	}
	e.lanes, e.laneOf = nil, ""
}

// ── what has a power switch of its own ───────────────────────────────────

// powerCut takes the station off the air. The module's own switch stays.
func (r *radioTuner) powerCut() {
	if !r.power.Truthy() {
		return
	}
	on := r.power.Get("checked").Bool()
	r.stop()
	r.power.Set("checked", on)
}

// powerBack puts the station, or the song from where it was, on the air
// again if the module's switch is on.
func (r *radioTuner) powerBack() {
	if r.power.Truthy() && r.power.Get("checked").Bool() {
		r.resume()
	}
}

func (b *videoBay) powerCut() {
	if !b.power.Truthy() {
		return
	}
	on := b.power.Get("checked").Bool()
	b.stop()
	b.power.Set("checked", on)
}

func (b *videoBay) powerBack() {
	if b.power.Truthy() && b.power.Get("checked").Bool() {
		b.resume()
	}
}

// captureClose closes the capture. captureAgain opens it.
func (au *audioModes) captureClose() {
	if au.source != nil {
		au.source.Close()
		au.source = nil
	}
	au.sourceTried = false
}
