//go:build canvasonly && !sceneplayer

package rackhost

import (
	"image"
	"image/color"
	"sync"

	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// shellAbsentLines are what the shell models and the desk show in the
// canvas-only rack.
var shellAbsentLines = []string{
	"The terminals and the desk are not in",
	"the canvas-only rack.",
	"",
	"The full page at / has them.",
}

// shellAbsentPicture is shellAbsentLines on a terminal's screen.
var shellAbsentPicture = sync.OnceValue(func() *image.RGBA {
	const cols, rows = 41, 6
	m := cellPicture(cols, rows)
	fg, bg := color.RGBA{217, 217, 217, 255}, color.RGBA{0, 0, 0, 255}
	for y := range rows {
		for x := range cols {
			ch := ' '
			if l := y - 1; l >= 0 && l < len(shellAbsentLines) && x >= 2 && x-2 < len(shellAbsentLines[l]) {
				ch = rune(shellAbsentLines[l][x-2])
			}
			paintCell(m, x, y, ch, fg, bg)
		}
	}
	return m
})

// shellAbsent is the screen that says a shell model is not here.
func shellAbsent() *rasterview.Quad { return termQuad(shellAbsentPicture()) }
