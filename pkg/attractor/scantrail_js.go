//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// scanTrail is a flow's trail as the scan generators run it on: the last
// sim.steps points of its run, before centering, run on each frame by
// TrailPace, so the flow moves along its figure at a rate a second and
// not a frame, as frameScale turns the pose. The rack's own trail
// (rackhost's trail) runs on the same way.
type scanTrail struct {
	pace TrailPace
	// frames is how many 60 Hz frames this frame stands for (renderLoop).
	frames float64
	win    [][3]float32
	sig    string // the mode and Trail the window holds
	seq    uint64 // gpu.uploadSeq once the window was last uploaded

	catch   TrailCatch
	catchOf string // the mode catch is of
}

var scan = scanTrail{frames: 1}

// invalidate has the next frame run a whole Trail afresh, for a flow put
// back at its start.
func (s *scanTrail) invalidate() { s.sig = "" }

// framesSet sets how many 60 Hz frames this frame stands for: the time it
// took with Timing's TBC on, as the pose turns, and one frame a frame off.
func (s *scanTrail) framesSet(tdiffMs float32) {
	s.frames = 1
	if timebaseCorrect {
		s.frames = FramesElapsed(float64(tdiffMs))
	}
}

// begin runs the window on for this frame of mode, sub sub-steps a point
// within budget, and is the index the generator's loop starts at: below 0
// for points run but not kept, then from where the new points go. A window
// that is not this mode's last frame (another mode, another Trail, another
// upload since, or warmCenter measuring) is run whole, as it always was.
func (s *scanTrail) begin(mode string, sub, budget int) int {
	n := sim.steps
	sig := mode + "|" + strconv.Itoa(n)
	run := n
	fresh := s.sig != sig || s.seq != gpu.uploadSeq || centerWarm.on || len(s.win) != n
	if fresh {
		s.pace.Reset()
		s.sig = sig
		if cap(s.win) < n {
			s.win = make([][3]float32, n)
		}
		s.win = s.win[:n]
	} else {
		// A dropped frame is caught up on, but with little of the budget: with
		// all of it, a frame that took long gave the next one more to do, and a
		// long trail stayed at a quarter of the frame rate it can be run at.
		run = min(s.pace.Points(n, s.frames), max(n, budget/frameCatchUpShare/max(sub, 1)))
	}
	if k, catching := s.catching(mode, n); catching && !fresh {
		run = k
	}
	from, skip := TrailSlide(s.win, run)
	return from - skip
}

// catching is how far the trail of n runs on while HOLD catches the flow or
// lets it go (TrailCatch), and whether it is doing that.
func (s *scanTrail) catching(mode string, n int) (k int, on bool) {
	if s.catchOf != mode {
		s.catchOf, s.catch = mode, TrailCatch{}
	}
	loop, held := dynamics.HoldAsked(mode), false
	if loop > 0 {
		state, _ := dynamics.HoldStateAt(mode, holdAt(mode))
		held = state == dynamics.HoldHeld
	}
	return s.catch.Points(n, s.frames, loop, held)
}

// put keeps point i of the window, when i is one to keep.
func (s *scanTrail) put(i int, x, y, z float32) {
	if i >= 0 {
		s.win[i] = [3]float32{x, y, z}
	}
}

// upload draws the window as the frame's trail.
func (s *scanTrail) upload(drawMode js.Value) {
	n := len(s.win)
	vertices := sim.vertBuf[:n*4]
	invN := float32(1) / float32(n-1)
	for i, p := range s.win {
		j := i * 4
		vertices[j], vertices[j+1], vertices[j+2], vertices[j+3] = p[0], p[1], p[2], float32(i)*invN
	}
	gpu.uploadVerticesOnly(vertices, drawMode, n)
	s.seq = gpu.uploadSeq
}
