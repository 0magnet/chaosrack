//go:build gio && cgo && unix && !js

package scenegl

import (
	"image"

	"github.com/0magnet/gio/gpu/glimage"

	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

const (
	glPixelPackBuffer glimage.Enum = 0x88EB
	glStreamRead      glimage.Enum = 0x88E1
	glMapReadBit      glimage.Enum = 0x0001
)

// takeReader reads a take's frames back through pixel buffers: the GPU copies a frame
// into one when it gets to it, and the window reads it takeFramesOn frames later, when it
// is there. A plain ReadPixels has the window wait for the GPU to finish the frame.
type takeReader struct {
	buffers [takeFramesOn + 1]takeBuffer
	next    int
	drawn   uint64 // the window's frames
}

// takeFramesOn is how many of the window's frames a picture is left to the GPU.
const takeFramesOn = 2

// takeBuffer is a pixel buffer, how many bytes it holds, and the take whose frame is in
// it, asked for at the window's frame at.
type takeBuffer struct {
	buffer glimage.Buffer
	size   int
	take   *sceneframe.Take
	at     uint64
}

// begin asks for t's part of the bound framebuffer.
func (r *takeReader) begin(f *glimage.Functions, t *sceneframe.Take) {
	b := &r.buffers[r.next]
	if b.take != nil {
		return // the GPU is behind: the frame is left out
	}
	r.next = (r.next + 1) % len(r.buffers)
	size := 4 * t.Crop.Dx() * t.Crop.Dy()
	if b.size == 0 {
		b.buffer = f.CreateBuffer()
	}
	f.BindBuffer(glPixelPackBuffer, b.buffer)
	if b.size != size {
		f.BufferData(glPixelPackBuffer, size, glStreamRead, nil)
		b.size = size
	}
	f.ReadPixels(t.Crop.Min.X, t.Crop.Min.Y, t.Crop.Dx(), t.Crop.Dy(), glRGBA, glUnsignedByte, nil)
	f.BindBuffer(glPixelPackBuffer, glimage.Buffer{})
	b.take, b.at = t, r.drawn
}

// finish hands over the frames that are there, at each of the window's frames.
func (r *takeReader) finish(f *glimage.Functions) {
	r.drawn++
	for i := range r.buffers {
		b := &r.buffers[(r.next+i)%len(r.buffers)] // the oldest first
		if b.take == nil || r.drawn-b.at < takeFramesOn {
			continue
		}
		t := b.take
		b.take = nil
		f.BindBuffer(glPixelPackBuffer, b.buffer)
		var m *image.RGBA
		if px := f.MapBufferRange(glPixelPackBuffer, 0, b.size, glMapReadBit); px != nil {
			if m = t.Into(); m != nil {
				copy(m.Pix, px)
			}
			f.UnmapBuffer(glPixelPackBuffer)
		}
		f.BindBuffer(glPixelPackBuffer, glimage.Buffer{})
		if m != nil {
			t.Done(m)
		}
	}
}
