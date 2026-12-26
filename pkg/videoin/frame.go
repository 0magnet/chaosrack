// Package videoin is the rack's camera: a picture that changes, read as
// RGBA frames. Natively it comes from a V4L2 device on Linux, a y4m file,
// another video file through ffmpeg, or a still image (Open); the page
// reads the browser's camera and hands the same frames in. The package
// also measures a frame for modulation (Meter) and builds the Rutt-Etra
// scan lines from one (RuttEtra), so every front end does both alike.
package videoin

import (
	"image"
)

// The size a camera is asked for and a file is scaled down to: modest, so
// a frame costs little to convert, upload and measure.
const (
	WidthMax  = 640
	HeightMax = 480
	FPS       = 30
)

// Frame is one picture: W by H pixels, 4 bytes each (RGBA), row 0 the top.
type Frame struct {
	W, H int
	Pix  []byte
	// Still is that no other frame comes, and Holes that parts of it may be
	// transparent, its colors premultiplied.
	Still, Holes bool
	// Seq counts the frames a source has made, from 1.
	Seq uint64
}

// RGBA is the frame as an image sharing its pixels.
func (f *Frame) RGBA() *image.RGBA {
	return &image.RGBA{Pix: f.Pix, Stride: 4 * f.W, Rect: image.Rect(0, 0, f.W, f.H)}
}

// At is the color at u, v (0 to 1 across and down from the top left), 0
// to 1 a channel, the nearest pixel's.
func (f *Frame) At(u, v float32) [3]float32 {
	if f == nil || f.W == 0 || f.H == 0 {
		return [3]float32{}
	}
	x := min(max(int(u*float32(f.W)), 0), f.W-1)
	y := min(max(int(v*float32(f.H)), 0), f.H-1)
	i := 4 * (y*f.W + x)
	return [3]float32{float32(f.Pix[i]) / 255, float32(f.Pix[i+1]) / 255, float32(f.Pix[i+2]) / 255}
}

// Luma is the brightness at u, v, 0 to 1 (Rec. 601 weights).
func (f *Frame) Luma(u, v float32) float32 {
	c := f.At(u, v)
	return 0.299*c[0] + 0.587*c[1] + 0.114*c[2]
}

// Source is a camera: the newest frame it has made, and why it stopped.
type Source interface {
	// Frame is the newest frame, nil before the first. The frame is not
	// changed after it is given out.
	Frame() *Frame
	// Err is why the source stopped, nil while it runs.
	Err() error
	Close() error
}

// FitSize is w by h scaled down, keeping its shape, to fit WidthMax by
// HeightMax; a size that fits is kept.
func FitSize(w, h int) (int, int) {
	if w <= WidthMax && h <= HeightMax {
		return w, h
	}
	s := min(float64(WidthMax)/float64(w), float64(HeightMax)/float64(h))
	return max(int(float64(w)*s), 1), max(int(float64(h)*s), 1)
}

// Scaled is m drawn into a new w by h frame, each pixel the nearest of m's.
func Scaled(m *image.RGBA, w, h int) *Frame {
	b := m.Bounds()
	f := &Frame{W: w, H: h, Pix: make([]byte, 4*w*h)}
	for y := range h {
		sy := b.Min.Y + y*b.Dy()/h
		for x := range w {
			sx := b.Min.X + x*b.Dx()/w
			si := m.PixOffset(sx, sy)
			copy(f.Pix[4*(y*w+x):4*(y*w+x)+4], m.Pix[si:si+4])
		}
	}
	return f
}

// FlippedRows is f's pixels with the rows in the other order, for a GPU
// texture whose row 0 is the bottom.
func FlippedRows(f *Frame, dst []byte) []byte {
	n := 4 * f.W * f.H
	if cap(dst) < n {
		dst = make([]byte, n)
	}
	dst = dst[:n]
	row := 4 * f.W
	for y := range f.H {
		copy(dst[(f.H-1-y)*row:(f.H-y)*row], f.Pix[y*row:(y+1)*row])
	}
	return dst
}

// CoverScale is how much of a picture of aspect pic (width over height)
// shows across and down on a frame of aspect frame, cut to fill it.
func CoverScale(pic, frame float32) (sx, sy float32) {
	if pic <= 0 || frame <= 0 {
		return 1, 1
	}
	if frame > pic {
		return 1, pic / frame
	}
	return frame / pic, 1
}

// Cover is f drawn over a new w by h picture, cut to its shape and filling
// it, each pixel the nearest of f's.
func Cover(f *Frame, w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	sx, sy := CoverScale(float32(f.W)/float32(f.H), float32(w)/float32(h))
	xs := make([]int, w)
	for x := range w {
		u := 0.5 + (float32(x)+0.5-float32(w)/2)/float32(w)*sx
		xs[x] = 4 * min(max(int(u*float32(f.W)), 0), f.W-1)
	}
	for y := range h {
		v := 0.5 + (float32(y)+0.5-float32(h)/2)/float32(h)*sy
		row := f.Pix[4*f.W*min(max(int(v*float32(f.H)), 0), f.H-1):]
		o := m.Pix[y*m.Stride:]
		for x, sxi := range xs {
			copy(o[4*x:4*x+4], row[sxi:sxi+4])
		}
	}
	return m
}
