package rackcanvas

import (
	"image"
	"image/color"
	"math"
)

// Seven segments, as the page's displays draw their text in the DSEG7
// Classic font (pkg/attractor/panel.css .led): each character a set of
// lit segments in the display's ink with a faint glow round them.

// The segments of a digit.
const (
	segA = 1 << iota // top
	segB             // upper right
	segC             // lower right
	segD             // bottom
	segE             // lower left
	segF             // upper left
	segG             // middle
)

// segmentGlyphs is what each character lights. Letters are left to the
// panel's font: seven segments make only some, and a word half in segments
// reads worse than one in letters.
var segmentGlyphs = map[rune]int{
	'0': segA | segB | segC | segD | segE | segF, '1': segB | segC,
	'2': segA | segB | segG | segE | segD, '3': segA | segB | segG | segC | segD,
	'4': segF | segG | segB | segC, '5': segA | segF | segG | segC | segD,
	'6': segA | segF | segG | segE | segD | segC, '7': segA | segB | segC,
	'8': segA | segB | segC | segD | segE | segF | segG, '9': segA | segB | segC | segD | segF | segG,
	'-': segG, '_': segD, '=': segD | segG, ' ': 0,
}

// segmentNarrow are the characters drawn between digits, narrow.
var segmentNarrow = map[rune]bool{'.': true, ':': true, '\'': true}

// segmentOf is what r lights, and whether seven segments can make it.
func segmentOf(r rune) (int, bool) {
	m, ok := segmentGlyphs[r]
	return m, ok
}

// segmentsFit reports whether seven segments can write all of s.
func segmentsFit(s string) bool {
	for _, r := range s {
		if _, ok := segmentOf(r); !ok && !segmentNarrow[r] {
			return false
		}
	}
	return true
}

// segmentsDraw writes s right-aligned in r, its characters as tall as r.
func segmentsDraw(img *image.RGBA, r image.Rectangle, s string, ink color.RGBA, clip image.Rectangle) {
	h := float64(r.Dy())
	w := math.Max(3, math.Round(h*0.5))
	t := math.Max(1, math.Round(h/9))
	gap := math.Max(1, math.Round(w/4))
	narrow := math.Max(2, math.Round(w/3))
	runes := []rune(s)
	total := 0.0
	for _, ch := range runes {
		if segmentNarrow[ch] {
			total += narrow
		} else {
			total += w + gap
		}
	}
	x := float64(r.Max.X) - total + gap
	y := float64(r.Min.Y)
	glow := color.RGBA{ink.R, ink.G, ink.B, 60}
	for _, ch := range runes {
		if segmentNarrow[ch] {
			dot := func(dy float64) {
				d := rectF(x-gap/2-t/2, dy, t, t)
				fill(img, d.Inset(-1).Intersect(clip), glow)
				fill(img, d.Intersect(clip), ink)
			}
			switch ch {
			case '.':
				dot(y + h - t)
			case ':':
				dot(y + h*0.3)
				dot(y + h*0.7 - t)
			}
			x += narrow
			continue
		}
		m, _ := segmentOf(ch)
		mid := y + math.Round((h-t)/2)
		segs := [7]image.Rectangle{
			rectF(x+t, y, w-2*t, t),             // a
			rectF(x+w-t, y+t, t, mid-y-t),       // b
			rectF(x+w-t, mid+t, t, y+h-mid-2*t), // c
			rectF(x+t, y+h-t, w-2*t, t),         // d
			rectF(x, mid+t, t, y+h-mid-2*t),     // e
			rectF(x, y+t, t, mid-y-t),           // f
			rectF(x+t, mid, w-2*t, t),           // g
		}
		for k, sr := range segs {
			if m&(1<<k) != 0 {
				fill(img, sr.Inset(-1).Intersect(clip), glow)
			}
		}
		for k, sr := range segs {
			if m&(1<<k) != 0 {
				fill(img, sr.Intersect(clip), ink)
			}
		}
		x += w + gap
	}
}

// rectF is the pixels of a box at x, y, w by h, rounded to the grid.
func rectF(x, y, w, h float64) image.Rectangle {
	return image.Rect(int(math.Round(x)), int(math.Round(y)), int(math.Round(x+w)), int(math.Round(y+h)))
}
