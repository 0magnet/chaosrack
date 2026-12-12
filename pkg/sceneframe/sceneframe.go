// Package sceneframe is a picture of the model as a GPU draws it: the lines
// pkg/rasterview records at the pane's full size, and what the CPU scene
// does to each frame after drawing it (the XY's glow, Display's Persist,
// the backdrop, the Palette's tint and the Style module's phosphor), for
// the GPU to do instead. A model the GPU cannot draw comes as a picture
// drawn on the CPU.
package sceneframe

import (
	"image"

	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// Frame is one picture of the model.
type Frame struct {
	// Image, when set, is the whole picture drawn on the CPU, to be shown
	// stretched over the pane. The other fields are then unused.
	Image *rackpic.Image
	// Lines are the model's lines in Lines.Size pixels, over Background.
	Lines rasterview.Lines
	// Background is what the lines are drawn on.
	Background [3]uint8
	// Glow is the share of the last frame kept under this one (the XY's
	// GLOW), 0 for none.
	Glow float64
	// Persist keeps the last frame where this one shows only the
	// background (Display's Persist).
	Persist bool
	// Backdrop, when set, is Lines.Size and shows where the lines leave
	// only the background.
	Backdrop *image.RGBA
	// Tint is added where the picture shows only the background (the
	// Palette's bg).
	Tint [3]float32
	// Phosphor, when set, traces the picture on a CRT tube.
	Phosphor *Phosphor
}

// Phosphor is a tube's phosphor (attractor.Phosphor): each channel's color,
// and the share of it left after a sixtieth of a second.
type Phosphor struct {
	Color [3]float64
	Keep  [3]float64
	// Frames is how many sixtieths of a second have passed since the last
	// frame, for the retention.
	Frames float64
}
