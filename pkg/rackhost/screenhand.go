package rackhost

import (
	"image"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// A hand on the rack's screens, natively (attractor/screenhand.go).

// screenHand is one drag on one of them.
type screenHand struct {
	held    bool
	item    int
	turns   attractor.ScreenTurns
	tv      bool
	tvHand  attractor.TVHand
	monitor attractor.MonitorHand
	inside  attractor.InsideHand
}

// screenTurns is what a hand on the screen that is this item of the picture turns. Called
// with r.mu held.
func (r *Rack) screenTurns(item int) attractor.ScreenTurns {
	c, ok := r.canvasesOf()[item]
	if !ok || !r.powered() {
		return attractor.ScreenTurnsNothing
	}
	inside := ""
	if r.videoIn.inside.on {
		inside = r.videoIn.inside.model
	}
	power := ""
	switch c.kind {
	case canvasModule:
		if c.id == attractor.VideoScreen && r.value(attractor.VideoMonitor) != "0" {
			return attractor.TVTurns(inside)
		}
		return attractor.ScreenTurnsNothing
	case canvasMonitor:
		if r.model() == "recurrence" && !r.analyzers.trendOff {
			return attractor.ScreenTurnsNothing // it has the trend
		}
		power = "bay-visual-0-mon-on"
	case canvasView:
		power = "view-mon-on"
	case canvasRecord:
		power = "rec-mon-on"
	default:
		return attractor.ScreenTurnsNothing
	}
	if r.value(power) == "0" {
		return attractor.ScreenTurnsNothing
	}
	if c.kind == canvasView && r.inputAt() >= 0 {
		return attractor.TVTurns(inside)
	}
	return attractor.MonitorTurns(r.model(), inside, r.value(attractor.InsideLayer))
}

// takes reports whether kind at x and y of the panel's picture is for a screen: a press on
// one that turns something, and the drag and the release after it. Called with r.mu held.
func (s *screenHand) takes(r *Rack, x, y float64, kind string) bool {
	switch kind {
	case "drag", "release":
		return s.held
	case "click":
	default:
		return false
	}
	s.held = false
	for i, c := range r.canvasesOf() {
		it := r.pic.Items[i]
		if it == nil || x < it.X || y < it.Y || x > it.X+it.W || y > it.Y+it.H {
			continue
		}
		turns := r.screenTurns(i)
		if turns == attractor.ScreenTurnsNothing {
			continue
		}
		*s = screenHand{item: i, turns: turns, tv: c.kind == canvasModule || c.kind == canvasView && r.inputAt() >= 0}
		if s.tv {
			s.held = s.tvHand.Begin(r.insideHandView(), r.insideShows(), attractor.VideoSolidOf(r.number), x-it.X, y-it.Y, it.W, it.H)
			return s.held
		}
		size := image.Pt(r.sceneWide, r.sceneHigh)
		var rec *recordScreen
		if c.kind == canvasRecord {
			rec = &recordScreen{area: r.region.at}
		}
		p := rec.part(size)
		part := [4]float64{float64(p.Min.X), float64(p.Min.Y), float64(p.Dx()), float64(p.Dy())}
		sx, sy, ok := s.monitor.Begin(x-it.X, y-it.Y, it.W, it.H, part, [2]float64{float64(size.X), float64(size.Y)})
		if !ok {
			return false
		}
		press, on := r.videoChannelPressed(size.X, size.Y, sx, sy)
		if turns == attractor.ScreenTurnsInside {
			s.inside.Begin(r.insideHandView(), sx, sy, float64(size.X), float64(size.Y))
			if on {
				s.inside.Onto(press)
			}
		}
		s.held = true
		return true
	}
	return false
}

// act does it. Called without r.mu, which is taken after the scene's lock.
func (s *screenHand) act(r *Rack, x, y float64, kind string) {
	if s.turns == attractor.ScreenTurnsModel {
		s.modelAct(r, x, y, kind)
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	n := &r.videoIn.inside
	if s.held = s.held && kind != "release" && n.on; !s.held || kind != "drag" {
		return
	}
	it, view, outer := r.pic.Items[s.item], r.insideHandView(), r.insideOuter()
	var deg [3]float64
	if s.tv {
		deg = s.tvHand.Turned(view, n.model, outer, r.insideShows(), attractor.VideoSolidOf(r.number), x-it.X, y-it.Y)
	} else {
		sx, sy := s.monitor.Moved(x-it.X, y-it.Y)
		deg = s.inside.Turned(view, n.model, outer, sx, sy)
	}
	for i, a := range deg {
		r.insideTurn(attractor.InsideAngles[i], a)
	}
}

// modelAct is act for the model on the scene.
func (s *screenHand) modelAct(r *Rack, x, y float64, kind string) {
	c := &r.scene
	c.mu.Lock()
	defer c.mu.Unlock()
	r.mu.Lock()
	it, w, h := r.pic.Items[s.item], float64(r.sceneWide), float64(r.sceneHigh)
	s.held = s.held && kind != "release"
	r.mu.Unlock()
	sx, sy := s.monitor.Moved(x-it.X, y-it.Y)
	switch kind {
	case "click":
		c.ball = trackballBegin(w, h, 1, sx, sy)
	case "drag":
		c.handMoved(w, h, 1, sx, sy)
	}
}

// insideShows is what the Video Solids have on the faces. Called with r.mu held.
func (r *Rack) insideShows() int {
	return attractor.VideoCubeShows(r.model(), r.videoIn.inside.on, r.number)
}
