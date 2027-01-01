//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"
)

// The sound of the Video Cube's faces on the page (videocubesound.go): every channel goes
// through a level and a place of its own to one node, which is on the air as the video at
// the knobs is without it.

type faceSoundRack struct {
	on    bool
	bus   js.Value
	ways  [VideoCubeSides]faceSoundWay
	nodes [VideoCubeSides]js.Value // what plays into each
}

// faceSoundWay is a face's level and place, and where they were last put.
type faceSoundWay struct {
	level, pan js.Value
	at         FaceSound
}

var faceSounds faceSoundRack

// faceSoundGlide is how fast a level follows its face, in seconds.
const faceSoundGlide = 0.02

var faceSoundUnplug = videoJS("from, to", `try { from.disconnect(to); } catch (e) {}`)

// players are the channels' players that have a sound the page may take: of every face, or
// of the channel whose picture colors the model inside.
func (f *faceSoundRack) players() (out [VideoCubeSides]*videoPlayer, heard bool) {
	faces, color := VideoCubeHears(run.selectedMode, videoCubeKnob), videoChannels.coloring()
	if !faces && color < 0 || !video.face.Truthy() || !checkedOn(videoSound) || !rackPowered() || radio.airing() {
		return out, false
	}
	if !faces {
		if p := &videoChannels.kept[color].player; p.sounds() {
			out[color], heard = p, true
		}
		return out, heard
	}
	for i, c := range videoChannels.kept {
		p := (*videoPlayer)(nil)
		switch {
		case i == videoChannels.at:
			p = &video.player
		case c != nil:
			p = &c.player
		}
		if p != nil && p.sounds() {
			out[i], heard = p, true
		}
	}
	return out, heard
}

// sounds reports whether the page may take its sound.
func (p *videoPlayer) sounds() bool { return p.el.Truthy() && p.readable && !p.still && !p.silent }

// follow has each channel be heard as its face is turned, once a frame.
func (f *faceSoundRack) follow() {
	players, heard := f.players()
	if !heard {
		f.leave()
		return
	}
	ctx := acquireAudioCtx("stream")
	if !ctx.Truthy() {
		return
	}
	if !f.bus.Truthy() {
		f.make(ctx)
	}
	if !f.on || !aud.video { // the last one closes what was on, so it is first
		if !aud.video {
			f.unplug()
		}
		aud.tuneNode(f.bus)
		f.on = true
		mixSpreadHearsRadio()
	}
	knob := videoCubeKnob
	sounds := VideoChannelSound(videoChannels.coloring())
	if VideoCubeHears(run.selectedMode, knob) {
		sounds = VideoCubeSound(knob(VideoCubeOpen), viewTurn(), knob(VideoCubeFocus), knob(VideoCubeWidth))
	}
	now := ctx.Get("currentTime").Float()
	for i, p := range players {
		node := js.Undefined()
		if p != nil {
			p.nodeMake(ctx)
			node = p.node
		}
		w := &f.ways[i]
		if !node.Equal(f.nodes[i]) {
			if f.nodes[i].Truthy() {
				faceSoundUnplug(f.nodes[i], w.level)
			}
			if f.nodes[i] = node; node.Truthy() {
				p.keepOn()
				node.Call("connect", w.level)
			}
		}
		if p != nil && !p.stream.Truthy() && p.el.Get("muted").Bool() {
			p.el.Set("muted", false)
		}
		if s := sounds[i]; math.Abs(s.Level-w.at.Level) > 1e-3 || math.Abs(s.Pan-w.at.Pan) > 1e-3 {
			w.at = s
			w.level.Get("gain").Call("setTargetAtTime", s.Level, now, faceSoundGlide)
			w.pan.Get("pan").Call("setTargetAtTime", s.Pan, now, faceSoundGlide)
		}
	}
}

func (f *faceSoundRack) make(ctx js.Value) {
	f.bus = ctx.Call("createGain")
	for i := range f.ways {
		w := &f.ways[i]
		w.level, w.pan = ctx.Call("createGain"), ctx.Call("createStereoPanner")
		w.level.Get("gain").Set("value", 0)
		w.level.Call("connect", w.pan)
		w.pan.Call("connect", f.bus)
	}
}

func (f *faceSoundRack) unplug() {
	for i, n := range f.nodes {
		if n.Truthy() {
			faceSoundUnplug(n, f.ways[i].level)
		}
		f.nodes[i] = js.Undefined()
	}
}

// leave gives the air back to the video at the knobs.
func (f *faceSoundRack) leave() {
	if !f.on {
		return
	}
	f.on = false
	f.unplug()
	for _, c := range videoChannels.kept {
		if c != nil {
			c.player.soundQuiet()
		}
	}
	video.player.soundLeave()
	video.soundSync()
}

// videoCubeKnob is where knob id of the Video Cube stands now, routes and all.
func videoCubeKnob(id string) float64 {
	for i, p := range attractorParams[modelVideoCube.Key] {
		if p.ID == id {
			return panelKnobValues(modelVideoCube.Key)[i]
		}
	}
	return 0
}
