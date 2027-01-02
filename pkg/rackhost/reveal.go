package rackhost

import (
	"image"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/reveal"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Reveal module on this rack (attractor/modulereveal.go): the lines are drawn as the
// porthole's are, and reveal.Raster makes the picture of them.

// revealRack is the module. The rack's lock guards it.
type revealRack struct {
	effect        reveal.Effect
	clock         reveal.Clock
	going         bool // START is on, and was heard
	over          bool // the wipe came to its end in the last frame
	first, second int  // the channels of the frame, or -1
	inside        bool
	last          float64       // when the scene last drew it, in seconds
	raster        reveal.Raster // for the model inside
}

func (v *revealRack) on() bool { return v.effect != reveal.Off }

// revealRaster is reveal.Raster, for the scene.
type revealRaster = reveal.Raster

// sceneLines draws the lines of a side of the scene, or records them in into.
type sceneLines = func(side rasterview.Cut, again bool, into *sceneframe.Frame) *image.RGBA

// revealWanted is what a frame of the scene is to have of it: the step, and the pictures.
type revealWanted struct {
	step          reveal.Step
	first, second *videoin.Frame
}

// revealFollow finds the channels, and begins and ends the wipe. Called with r.mu held, once
// a frame.
func (r *Rack) revealFollow() {
	v := &r.reveal
	v.effect = attractor.RevealEffectOf(r.value(attractor.RevealEffect))
	started := r.value(attractor.RevealStart) == "1"
	if started && (v.effect != reveal.Iris || v.over) {
		_ = r.set(attractor.RevealStart, "0") //nolint:errcheck // the switch's own value
		started = false
	}
	if v.over && v.second >= 0 {
		r.revealWiped()
	}
	if v.over = false; !v.on() {
		*v = revealRack{first: -1, second: -1}
		return
	}
	if !r.videoChannels.started && r.powered() {
		r.videoChannelsStart()
	}
	v.inside = r.insideColored()
	v.first, v.second = attractor.RevealBetween(r.value(attractor.RevealFrom), r.value(attractor.RevealTo), r.videoChannels.at, v.inside, func(i int) bool {
		if i == r.videoChannels.at {
			return r.camFrame() != nil
		}
		return r.videoChannels.kept[i] != nil
	})
	switch {
	case !started:
		v.clock.Stop()
		v.going = false
	case !v.going && v.second >= 0 && r.videoChannelPicture(v.second) != nil:
		v.clock.Start()
		v.going = true
	}
}

// revealWiped has the second channel be the one that is on. Called with r.mu held.
func (r *Rack) revealWiped() {
	v := &r.reveal
	from, to := attractor.RevealOver(r.value(attractor.RevealTo), v.first, v.second, v.inside)
	if !v.inside {
		if !r.videoChannelTurnTo(v.second) {
			from = strconv.Itoa(v.second + 1)
		} else if i, ok := r.byID[attractor.VideoCubeChannel]; ok {
			r.ctls[i].Value = strconv.Itoa(v.second + 1)
			r.turn(&r.ctls[i])
		}
	}
	_ = r.set(attractor.RevealFrom, from) //nolint:errcheck // one of its positions
	_ = r.set(attractor.RevealTo, to)     //nolint:errcheck // as above
}

// revealInside reports whether it has the lines of the model inside. Called with r.mu held.
func (r *Rack) revealInside() bool {
	return r.reveal.on() && r.reveal.inside && r.reveal.first >= 0 && r.insideColored()
}

// revealStep is what the frame does, seconds after the last, and the pictures it has. ok is
// false before there is one. Called with r.mu held.
func (r *Rack) revealStep(seconds float64, wide, high int) (out revealWanted, ok bool) {
	v := &r.reveal
	if out.first = r.videoChannelPicture(v.first); out.first == nil {
		return out, false
	}
	if v.effect.Pictured() > 1 {
		out.second = r.videoChannelPicture(v.second)
	}
	if r.value("pause-sw") == "1" {
		seconds = 0
	}
	if v.effect == reveal.Sound {
		v.clock.Ear.Hear(attractor.RevealLevel(r.sound.window(attractor.RevealHears)), seconds)
	}
	l := r.persistLook()
	s := attractor.RevealSettingsFrom(v.effect, r.number, r.value("persist-trail") == "1", l.model, l.life)
	s.Negative = r.backNegative()
	step, done := v.clock.Next(s, seconds, wide, high)
	out.step, v.over = step, v.over || done
	return out, true
}

// revealScene is what the scene, wide by high, is to have of it with model key on it, or nil.
// Called with r.mu held.
func (r *Rack) revealScene(key string, cells, wide, high int) *revealWanted {
	v := &r.reveal
	if !v.on() || v.inside || v.first < 0 || cells > 1 || drawnFlat(key) ||
		attractor.InsideContains(key, r.value("spect-fill") == "1", r.number) {
		v.last = 0
		return nil
	}
	now := float64(r.sound.now().UnixNano()) / 1e9
	since := min(max(now-v.last, 0), 0.25)
	if v.last == 0 {
		since = 0
	}
	v.last = now
	if out, ok := r.revealStep(since, wide, high); ok {
		return &out
	}
	return nil
}

// revealThrough is back with the effect that is wanted on it, of the lines that draw draws
// with the gradient that it is given. Called with s.mu held.
func (s *scene) revealThrough(want *revealWanted, back *image.RGBA, draw func(rasterview.Gradient) *image.RGBA) *image.RGBA {
	mask := draw(rasterview.Gradient{Source: rasterview.SourceMask})
	out := s.porthole.sheet(mask.Rect, back)
	s.porthole.mask = nil
	s.reveal.Draw(out, mask, []image.Rectangle{mask.Rect}, want.first, want.second, want.step)
	return out
}

// revealBlank is a frame with no lines of its own.
func revealBlank(wide, high int) *image.RGBA {
	return (&portholeKept{}).sheet(image.Rect(0, 0, wide, high), nil)
}

// revealed reports whether the picture is the module's, which there is none of with the
// model divided by Fore.
func (p portholeWanted) revealed() bool { return p.reveal != nil && !p.cut }

// revealLines is draw, or with the picture the module's no lines, which are in it.
func (p portholeWanted) revealLines(draw sceneLines, wide, high int) sceneLines {
	if !p.revealed() {
		return draw
	}
	return func(_ rasterview.Cut, _ bool, into *sceneframe.Frame) *image.RGBA {
		if into == nil {
			return revealBlank(wide, high)
		}
		c := sceneframe.Cell{At: image.Rect(0, 0, wide, high)}
		c.Lines.Size, c.Lines.ModelsWanted = c.At.Size(), true
		into.Cells = append(into.Cells, c)
		return nil
	}
}

// revealed is the picture of the model inside, of its lines in mask, since seconds on.
// Called with r.mu held.
func (n *insideFeed) revealed(r *Rack, mask *image.RGBA, shows int, since float64) *image.RGBA {
	n.under, n.porthole.mask = nil, nil
	out := image.NewRGBA(mask.Rect)
	for i := 3; i < len(out.Pix); i += 4 {
		out.Pix[i] = 255
	}
	want, ok := r.revealStep(since, mask.Rect.Dx(), mask.Rect.Dy())
	if !ok {
		return out
	}
	parts := []image.Rectangle{mask.Rect}
	if shows == attractor.VideoCubeCameras {
		parts = parts[:0]
		s := attractor.VideoSolidOf(r.number)
		for face := range s.Faces() {
			parts = append(parts, s.Sheet().Tile(face, mask.Rect.Dx(), mask.Rect.Dy()))
		}
	}
	r.reveal.raster.Draw(out, mask, parts, want.first, want.second, want.step)
	return out
}
