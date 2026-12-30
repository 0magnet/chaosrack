package attractor

import "math"

// A flow's trail is Trail points long, and each frame it runs on along its
// figure. It used to run on a whole Trail each frame, so it moved faster on
// a 144 Hz display and slower when frames dropped, which frameScale fixed
// for rotation. TrailPace runs it on by Trail points a 60 Hz frame instead,
// and TrailSlide keeps the window Trail long whatever the frame ran on, so
// only the motion along the figure follows the clock, not its length.

// TrailPace is how far a trail runs on each frame. The zero value is ready.
type TrailPace struct {
	carry float64 // the part of a point run on but not yet taken
}

// Points is how many points a trail n points long runs on for a frame that
// stands for frames 60 Hz frames (FramesElapsed): n at 60 Hz, about n/2.4
// at 144 Hz, 2n for a frame dropped. What does not make a whole point is
// carried to the next frame, so the run a second stays n a 60 Hz frame.
func (p *TrailPace) Points(n int, frames float64) int {
	if n <= 0 {
		return 0
	}
	if !(frames > 0) {
		frames = 1
	}
	run := float64(n)*frames + p.carry
	k := math.Round(run)
	p.carry = run - k
	return int(k)
}

// Reset forgets the part of a point carried, for a trail started again.
func (p *TrailPace) Reset() { p.carry = 0 }

// TrailSlide runs win, a trail's last len(win) points, on by k points: the
// points still in the window move to its front, and the k new ones are to
// go from from to the end. skip is how many to run before the first of
// them without keeping, when k is longer than the window.
func TrailSlide[T any](win []T, k int) (from, skip int) {
	n := len(win)
	if k >= n {
		return 0, k - n
	}
	if k <= 0 {
		return n, 0
	}
	copy(win, win[k:])
	return n - k, 0
}

// RingPoints is how far the ring trail's beam runs on a 60 Hz frame at Speed 1
// (ring_js.go), however long the trail is.
const RingPoints = 120
