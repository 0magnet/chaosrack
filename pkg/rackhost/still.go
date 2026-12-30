package rackhost

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/0magnet/chaosrack/pkg/attractor"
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

// stillSave writes m, off the caller's turn, beside the takes, and says so.
func (r *Rack) stillSave(m *image.RGBA) {
	r.mu.Lock()
	name := filepath.Join(r.saveDir, "chaosrack-"+r.sound.now().Format("20060102-150405")+".png")
	r.mu.Unlock()
	go func() {
		var b bytes.Buffer
		err := png.Encode(&b, m)
		if err == nil {
			err = os.WriteFile(name, b.Bytes(), 0o644) //nolint:gosec // a picture, for the user to open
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
