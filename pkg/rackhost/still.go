package rackhost

import (
	"bytes"
	"image"
	"image/png"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/videotake"
)

// stillKey is Record's STILL.
const stillKey = "screenshot-btn"

// stillShot is STILL: whether it has been pressed and no frame has come since.
type stillShot struct{ wanted bool }

// stillTake reports whether the frame being made is a still's, once. Called with r.mu
// held.
func (r *Rack) stillTake() bool {
	wanted := r.still.wanted && r.powered()
	r.still.wanted = r.still.wanted && !wanted
	return wanted
}

// stillSave writes the area of m, off the caller's turn, beside the takes, and says so.
func (r *Rack) stillSave(m *image.RGBA) {
	r.mu.Lock()
	dir, at := r.saveDir, r.sound.now()
	part, ok := m.SubImage(r.region.at.on(m.Rect.Size()).Add(m.Rect.Min)).(*image.RGBA)
	r.mu.Unlock()
	if !ok {
		part = m
	}
	go func() {
		var b bytes.Buffer
		name := ""
		err := png.Encode(&b, part)
		if err == nil {
			name, err = videotake.FileWrite(dir, at, "png", b.Bytes())
		}
		line := attractor.RecLogLine("png", 0, b.Len())
		if err != nil {
			line = "not saved: " + err.Error()
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		if err == nil {
			r.recSaved = name
		}
		r.showMeter([]attractor.Readout{{ID: "rec-log", Text: line}})
	}()
}
