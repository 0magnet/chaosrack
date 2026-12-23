//go:build !sceneplayer && !canvasonly

package rackhost

import (
	"image/color"
	"os"

	"github.com/0magnet/chaosrack/pkg/racktui"
)

// A terminal model on a terminal: the shell or the demo drawn as the
// characters it is, the terminal sized to the scene (racktui's TextScener),
// where a picture of it would be too coarse to read.

// The bounds a terminal is sized within, whatever the scene.
const (
	textMinCols, textMinRows = 20, 5
	textMaxCols, textMaxRows = 400, 200
)

// TextScene is the terminal model on show as cells, its terminal made w by
// h. ok is false for any other model, or with the rack off.
func (r *Rack) TextScene(w, h int) (cells []racktui.TextCell, cols, rows int, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := r.model()
	if r.value("power-sw") == "0" || !isTerminalModel(key) {
		return nil, 0, 0, false
	}
	w = min(max(w, textMinCols), textMaxCols)
	h = min(max(h, textMinRows), textMaxRows)
	switch key {
	case "desk":
		if r.deskStyle() != "flat" {
			return nil, 0, 0, false // a desktop in space is a picture
		}
		r.desk.sync()
		return r.desk.text(w, h), w, h, true
	case "hostterm", "terminal":
		sh := r.shellOf(key)
		if sh.term == nil {
			sh.start()
		}
		sh.resize(w, h)
		cells, cols, rows = sh.term.textCells()
		return cells, cols, rows, true
	default:
		a := r.animRunning()
		switch {
		case a.sim != nil:
			a.sim.SetSize(w, h)
			cells, cols, rows = simCells(a.sim)
		case a.term != nil:
			a.term.resize(w, h)
			cells, cols, rows = a.term.textCells()
		}
		return cells, cols, rows, true
	}
}

// resize makes the shell's terminal cols by rows, and its pty, which tells
// the shell.
func (sh *shellView) resize(cols, rows int) {
	sh.term.resize(cols, rows)
	if sh.pty != nil {
		// A pty gone with its shell has no size to set.
		sh.pty.use(func(f *os.File) { _ = setPtySize(f, cols, rows) }) //nolint:errcheck // nor an error worth one
	}
}

// deskStyle is the desk's style selector's, flat when there is none. Called
// with r.mu held.
func (r *Rack) deskStyle() string {
	if s := r.value("desk-style"); s != "" {
		return s
	}
	return "flat"
}

// resize makes the terminal cols by rows, and tells the program so.
func (v *vterm) resize(cols, rows int) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if cols == v.cols && rows == v.rows {
		return
	}
	v.term.Resize(cols, rows)
	v.cols, v.rows = cols, rows
	if v.resized != nil {
		select {
		case v.resized <- true:
		default: // one already waiting says as much
		}
	}
}

// textCells is the screen as it stands, as cells.
func (v *vterm) textCells() (cells []racktui.TextCell, cols, rows int) {
	v.mu.Lock()
	defer v.mu.Unlock()
	cells = make([]racktui.TextCell, v.cols*v.rows)
	for i := range cells {
		cells[i].Bg = color.RGBA{0, 0, 0, 255}
	}
	v.eachCell(func(x, y int, ch rune, fg, bg color.RGBA) {
		cells[y*v.cols+x] = racktui.TextCell{Ch: ch, Fg: fg, Bg: bg}
	})
	return cells, v.cols, v.rows
}
