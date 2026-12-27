package rackhost

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/linemesh"
)

// PERSIST's E, natively: what model persistence keeps, built into a mesh
// (pkg/linemesh) and written beside the Record module's takes, in the
// directory SaveDirSet named (the working directory by default), as an STL
// fitted to millimeters for printing and an OBJ in the model's units. The
// Record module's log and stderr say where.

// persistExportPress starts the export of what is kept; v is the
// switch's value, "1", or a size in millimeters for the STL. Called with
// r.mu held.
func (r *Rack) persistExportPress(v string) {
	if v == "0" || v == "" {
		return
	}
	fit := float64(linemesh.FitMMDefault)
	if f, err := strconv.ParseFloat(v, 64); err == nil && f > 1 {
		fit = f
	}
	life := r.persistLook().life
	r.showMeter([]attractor.Readout{{ID: "rec-log", Text: "exporting…"}})
	go r.persistExport(life, fit, r.saveDir)
}

// persistExport builds and writes the export of the lines kept in the last
// life seconds, the STL fitted to fit millimeters, into the directory dir.
func (r *Rack) persistExport(life, fit float64, dir string) {
	s := &r.scene
	s.mu.Lock()
	p := &s.persist
	now := float32(time.Since(p.epoch).Seconds())
	m, kept := p.core.Kept(now - float32(life))
	if !p.on {
		kept = nil
	}
	kept = append(kept[:0:0], kept...)
	clouded := attractor.PictureClouded(s.key)
	s.mu.Unlock()
	line, saved := "", ""
	ex, err := linemesh.Build(m, kept, linemesh.OptionsDefault())
	if clouded {
		err = attractor.ErrPictureCloudLoose
	}
	if err == nil {
		var stl, obj []byte
		if stl, obj, err = ex.Files(fit); err == nil {
			base := filepath.Join(dir, "chaosrack-"+time.Now().Format("20060102-150405"))
			if err = os.WriteFile(base+".stl", stl, 0o644); err == nil { //nolint:gosec // an export, for the user to open
				err = os.WriteFile(base+".obj", obj, 0o644) //nolint:gosec // an export, for the user to open
			}
			saved = base + ".stl"
			if abs, aerr := filepath.Abs(saved); aerr == nil {
				saved = abs
			}
			line = "stl, obj: " + ex.Method
			fmt.Fprintf(os.Stderr, "chaosrack: exported %s and .obj (%s)\n", saved, ex.Note)
		}
	}
	if err != nil {
		line, saved = "not exported: "+err.Error(), ""
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if saved != "" {
		r.persistSaved = saved
	}
	r.showMeter([]attractor.Readout{{ID: "rec-log", Text: line}})
}
