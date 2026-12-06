// Package soundfeature is how the rack measures a sound for what follows
// it: band energies, and a measure divided by its own recent peak and
// smoothed. The page, a native rack and a scene's host all read sound so.
package soundfeature

import "math"

// The coefficients are a 60 Hz frame's, and k is how many of those frames
// the time since the last call stands for (FollowFrames), so a follower runs
// at the same speed at any frame rate.

// FollowHz is the frame rate the followers' coefficients are written for.
const FollowHz = 60

// FollowFrames is how many 60 Hz frames dt seconds stand for, held to a
// second's worth: after a stall the followers settle rather than overshoot.
func FollowFrames(dt float64) float32 {
	return float32(min(max(dt*FollowHz, 0), FollowHz))
}

// PerFrames is how far a follower that goes c of the way a frame goes in k
// frames.
func PerFrames(c, k float32) float32 {
	return 1 - float32(math.Pow(float64(1-c), float64(k)))
}

// DecayFrames is a per-frame decay d over k frames.
func DecayFrames(d, k float32) float32 { return float32(math.Pow(float64(d), float64(k))) }

// Norm scales x by an adaptive peak, peak: it rises at once to a louder x
// and decays slowly, so x/peak is a level-independent 0..1.
func Norm(peak *float32, x, k float32) float32 {
	if x > *peak {
		*peak = x
	} else {
		*peak *= DecayFrames(0.9995, k)
	}
	if *peak < 1e-9 {
		return 0
	}
	return min(x / *peak, 1)
}

// Smooth moves cur toward target over k frames: fast on the way up, slow on
// the way down.
func Smooth(cur, target, k float32) float32 {
	const attack, release = 0.6, 0.12
	if target > cur {
		return cur + (target-cur)*PerFrames(attack, k)
	}
	return cur + (target-cur)*PerFrames(release, k)
}
