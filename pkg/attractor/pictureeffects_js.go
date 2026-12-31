//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"slices"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/videochain"
)

// The effects of pkg/videochain on the page: a WebGL context of their own on the
// Video bay's monitor, which is what reads the camera then in place of the video.

// pictureLongest is the most that the effects work at, across or down, in pixels.
const pictureLongest = 1280

// pictureRack is the effects, and the picture they last made.
type pictureRack struct {
	knobs [videochain.KnobCount]float32 // as the panel has them

	canvas, run js.Value // the monitor, and the script's function on it
	floats      js.Value // a Step on its way there
	failed      bool     // the script does not run here

	media   js.Value // what the last picture was of
	seconds videochain.Seconds
	since   float64             // how long after the one before it came
	as      videochain.Settings // how the effects stood for it
	made    int                 // counts the pictures made
	lookAt  float64             // the frame it was last looked at in
	resting float64             // how long a still picture still runs for, in seconds
	card    int                 // which test pattern that was (videoTest.made)
	aired   bool                // it was broadcast
	pixels  picturePixels
	// straightAt is when its pixels were last wanted as they are before the magnet.
	straightAt float64
	calm       videochain.Calm
}

// pictureKnob is control id's place in the effects' settings, or -1.
func pictureKnob(id string) int { return slices.Index(pictureControls[:], id) }

var pictures = pictureRack{knobs: func() (out [videochain.KnobCount]float32) {
	for k, id := range pictureControls {
		out[k] = float32(pictureDefault(id))
	}
	return out
}()}

var pictureScript = videoJS("canvas,broadcast", videochain.Script)

// knobsPage is what module m of the effects' knobs does.
func (p *pictureRack) knobsPage(m *RackModule) modulePage {
	out := modulePage{turned: map[string]func(float64){}}
	for d := range m.Controls {
		out.turned[d.ID] = func(v float64) {
			knob := &p.knobs[pictureKnob(d.ID)]
			was := *knob
			*knob = float32(v)
			if rest := float32(d.Def); EffectsRouted(d.ID) && (was == rest) != (*knob == rest) {
				modMxDestsFollow()
				video.barredSay()
			}
		}
	}
	return out
}

// page is what the Picture module does.
func (p *pictureRack) page() modulePage {
	out := modulePage{turned: map[string]func(float64){}, switched: map[string]func(bool){}, frame: p.frame}
	for d := range modulePicture.Controls {
		out.turned[d.ID] = effects.leadTurned(d, func(v float64) { p.knobs[pictureKnob(d.ID)] = float32(max(v, d.Lowest())) })
	}
	for _, s := range modulePicture.Switches {
		out.switched[s.ID] = effects.nameSwitched(s.ID, func(on bool) {
			p.knobs[pictureKnob(s.ID)] = float32(parseOr0(switchValue(on)))
			modMxDestsFollow()
			video.barredSay()
		})
	}
	return out
}

// settings are the knobs as the Mod matrix has them, the levels no faster than is safe.
func (p *pictureRack) settings() (s videochain.Settings) {
	for k, v := range p.knobs {
		s.Knobs[k] = float64(v)
	}
	for _, r := range effectsRoutes {
		if r.picture() && r.up() {
			for id, v := range r.routed {
				s.Knobs[pictureKnob(id)] = float64(v)
			}
		}
	}
	return p.calm.Next(s, frameNowMs/1000)
}

// up reports whether an effect is on, or the broadcast.
func (p *pictureRack) up() bool {
	s := p.settings()
	return s.Up() || broadcasts.on
}

// straight reports whether its pixels are wanted as they are before the magnet.
func (p *pictureRack) straight() bool {
	return p.straightAt > 0 && frameNowMs-p.straightAt < insideWantedMS
}

// changes reports whether an effect changes the pixels that are wanted, or the broadcast.
// Without one they are read where they come from, which spares the card a round.
func (p *pictureRack) changes() bool {
	s := p.settings()
	if p.straight() {
		s.Knobs[videochain.MagnetStrength] = 0
	}
	return s.Up() || broadcasts.on
}

// keyed reports whether the camera's picture has holes in it now.
func (p *pictureRack) keyed() bool { return p.media.Truthy() && p.as.Keyed() }

// frame has a test pattern go on, and keeps the monitor's picture up while an effect
// is on, whoever reads it. With the monitor off it is made only for who does.
func (p *pictureRack) frame() {
	videoChannels.follow()
	videoTests.advance()
	colorsModelFollow()
	insides.advance()
	videoChannels.advance()
	faceSounds.follow()
	switch {
	case !cam.ready():
		p.leave()
	case video.monitorOn():
		p.of(&cam)
	}
}

// leave gives the monitor back to the video.
func (p *pictureRack) leave() {
	if !p.media.Truthy() {
		return
	}
	p.media.Get("style").Set("opacity", "")
	p.media = js.Undefined()
	p.pixels.forget()
	p.made++                 // what is read now is another picture
	p.canvas.Set("width", 1) // dark, and no feedback of it is left
	p.made++                 // what reads the camera has another picture
}

// start makes the script's function, the first time, and reports whether there is
// one.
func (p *pictureRack) start() bool {
	if p.run.Truthy() || p.failed {
		return !p.failed
	}
	if p.canvas = dom.Doc.Call("getElementById", VideoScreen); !p.canvas.Truthy() {
		p.canvas = dom.Doc.Call("createElement", "canvas")
	}
	if p.run = pictureScript(p.canvas, broadcastScript()); !p.run.Truthy() {
		p.failed = true
		aud.showAudioStatus("The picture's effects need WebGL 2, which this browser does not have.")
		return false
	}
	p.floats = js.Global().Get("Float32Array").New(videochain.StepCount)
	// The card forgets the picture with everything else, and a still one comes once.
	dom.On(p.canvas, "webglcontextrestored", func(js.Value, []js.Value) any { p.leave(); return nil })
	return true
}

// of is what reads the camera c is to read: its media or, with an effect on, the
// monitor's canvas, and undefined when the page turns out not to be let read it.
func (p *pictureRack) of(c *webcam) js.Value {
	s := p.settings()
	if !s.Up() && !broadcasts.on || !p.start() {
		p.leave()
		return c.media
	}
	first := !p.media.Truthy() || !p.media.Equal(c.media)
	if !first && p.lookAt == frameNowMs {
		return p.canvas
	}
	if first {
		p.leave()
		p.media = c.media
		p.media.Get("style").Set("opacity", "0")
		p.seconds.Forget()
		p.lookAt = frameNowMs
	}
	switched := p.aired != broadcasts.on
	if switched {
		p.aired = !p.aired
		p.seconds.Forget()
	}
	turned := first || switched || s != p.as
	waited := (frameNowMs - p.lookAt) / 1000
	p.lookAt = frameNowMs

	since, another := waited, true
	air := js.Null()
	if broadcasts.on {
		// The picture is sent over and over, whatever it does.
		air, since, another = broadcasts.next()
	} else if at := c.media.Get("currentTime"); at.Type() == js.TypeNumber {
		since, another = p.seconds.Next(at.Float())
	} else if card := videoTests.made + insides.made; c.still || c.pattern {
		if turned || c.pattern && card != p.card {
			p.resting, p.card = s.StillSeconds(), card
		}
		another = p.resting > 0
		p.resting -= waited
	}
	if !turned && !another {
		return p.canvas
	}
	if another {
		p.since = since
	}
	w, h := c.size()
	k := min(pictureLongest/float64(max(w, h)), 1)
	w, h = max(int(math.Round(float64(w)*k)), 1), max(int(math.Round(float64(h)*k)), 1)
	step := s.Step(p.since, w, h)
	p.floats.Call("set", glctx.SliceToTypedArray(step[:]))
	media := js.Null()
	if first || another && !c.still {
		media = c.media
	}
	if !p.run.Invoke(media, w, h, p.floats, another, air).Bool() {
		p.leave()
		c.barred()
		return js.Undefined()
	}
	p.as = s
	p.made++
	return p.canvas
}

// holesBlend draws a picture over what is there, where it has holes.
func holesBlend(holes bool, draw func()) {
	if !holes {
		draw()
		return
	}
	gl, t := glctx.GL, &glctx.Types
	gl.Call("enable", t.Blend)
	gl.Call("blendFunc", t.One, t.OneMinusSrcAlpha)
	draw()
	gl.Call("blendFunc", t.SrcAlpha, t.OneMinusSrcAlpha)
	gl.Call("disable", t.Blend)
}
