package rackhost

import (
	"encoding/base64"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/looper"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The Looper in the picture: its cells lit where a layer holds a note, the
// light that crosses them, the big button in the color of what it is doing,
// and the words over them. The catalog marks each cell "loop L C", and the
// colors are panel.css's (.loop-cell, .loop-press).

const (
	loopCellHead   = 0x39434d
	loopCellHeadOn = 0xf4fff8
	loopHeadEdge   = 0x8a97a3
	loopHeadOnEdge = 0xffffff
)

// loopStruckColor and loopHeldColor are a layer's cells as a note is struck
// and as it is held.
var (
	loopStruckColor = [looper.LayersMost]int{0x26ff74, 0xff8a26, 0x4a9bff, 0xff5fd0}
	loopHeldColor   = [looper.LayersMost]int{0x0e6b30, 0x743a08, 0x163f78, 0x74205a}
)

// loopPressColor is the big button's shading while it records and plays.
var loopPressColor = map[looper.State][2]int{
	looper.Recording: {0xff6a5a, 0x8e1208}, looper.Layering: {0xff6a5a, 0x8e1208}, looper.Playing: {0x59e08e, 0x0f6a34},
}

// loopPic is where the Looper's parts are in the picture and what they show.
type loopPic struct {
	cell  [looper.LayersMost][looper.PictureColumns]int // plus one, 0 for none
	press int                                           // plus one
	idle  rackpic.Item
	shown [looper.LayersMost][looper.PictureColumns]looper.Cell
	head  int
	edits int
	state looper.State
	drawn bool
}

// findLooper finds the Looper's parts among the items outside the bank.
func (r *Rack) findLooper() {
	lp := &r.loopPic
	for i, it := range r.pic.Items[:r.outside] {
		if it == nil {
			continue
		}
		if it.Mark == "set "+looper.ControlPress+"=1" {
			lp.press, lp.idle = i+1, *it
			continue
		}
		s, ok := strings.CutPrefix(it.Mark, "loop ")
		if !ok {
			continue
		}
		layer, column, _ := strings.Cut(s, " ")
		l, err1 := strconv.Atoi(layer)
		c, err2 := strconv.Atoi(column)
		if err1 == nil && err2 == nil && l >= 0 && l < looper.LayersMost && c >= 0 && c < looper.PictureColumns {
			lp.cell[l][c] = i + 1
		}
	}
}

// showLooper brings the Looper's picture up to the sound. Called with r.mu
// held.
func (r *Rack) showLooper() {
	lp := &r.loopPic
	if lp.press == 0 {
		return
	}
	s := r.sound
	s.mu.Lock()
	loop := &s.loop.loop
	state, status, head, edits := loop.State(), loop.Status(), -1, loop.Edits()
	if loop.Sounding() {
		at := s.player.now() - float64(s.heardLead)/sampleRate
		head = min(int(loop.Position(at)*looper.PictureColumns), looper.PictureColumns-1)
	}
	cells := lp.shown
	if !lp.drawn || edits != lp.edits || state == looper.Recording || state == looper.Layering {
		for i := range cells {
			loop.Cells(i, cells[i][:])
		}
	}
	s.mu.Unlock()
	for l := range cells {
		for c, v := range cells[l] {
			if !lp.drawn || v != lp.shown[l][c] || head != lp.head && (c == head || c == lp.head) {
				fill, edge := loopCellLook(l, v, c == head)
				r.paint(lp.cell[l][c], fill, &edge)
			}
		}
	}
	if !lp.drawn || state != lp.state {
		it := lp.idle
		if g, ok := loopPressColor[state]; ok {
			it.Fill, it.Gradient = &g[1], []int{g[0], g[1]}
		}
		r.setItem(lp.press-1, &it)
	}
	if i, ok := r.meters.item[looper.ControlStatus]; ok {
		r.write(i, status)
	}
	lp.shown, lp.head, lp.edits, lp.state, lp.drawn = cells, head, edits, state, true
}

// loopCellLook is a cell's color and its edge's: layer l's, holding v, with
// the loop there now or not.
func loopCellLook(l int, v looper.Cell, now bool) (fill, edge int) {
	switch {
	case now && v != looper.CellNone:
		return loopCellHeadOn, loopHeadOnEdge
	case now:
		return loopCellHead, loopHeadEdge
	case v == looper.CellStruck:
		return loopStruckColor[l], loopStruckColor[l]
	case v == looper.CellHeld:
		return loopHeldColor[l], loopHeldColor[l]
	}
	return padOff, padEdge
}

// linkLoopLoad loads the loop a link carries, stopped. The loop already here
// plays on.
func (r *Rack) linkLoopLoad(v string) error {
	b, err := base64.RawURLEncoding.DecodeString(v)
	if err != nil {
		return err
	}
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	if loop := &s.loop.loop; loop.State() == looper.Empty || string(loop.Encode()) != string(b) {
		s.loopPress(looper.ControlClear)
		return loop.Decode(b)
	}
	return nil
}
