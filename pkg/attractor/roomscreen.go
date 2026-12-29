package attractor

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/0magnet/chaosrack/pkg/dotmatrix"
)

// roomColumns and roomRows are the characters of the Measure module's display. The last
// row is the slots.
const (
	roomColumns = 27
	roomRows    = 6
	roomNames   = 6 // the characters of a row's name and the space after it
)

// RoomDraw draws the display f all over m, in the panel's LED color.
func RoomDraw(m *image.RGBA, f RoomFace, lit, dark color.RGBA) {
	draw.Draw(m, m.Rect, image.NewUniform(dark), image.Point{}, draw.Src)
	const wide = roomColumns*(dotmatrix.Cols+dotmatrix.Gap) - dotmatrix.Gap
	const rowHigh = dotmatrix.Rows + 3
	dot := min(float64(m.Rect.Dx())/(wide+6), float64(m.Rect.Dy())/(roomRows*rowHigh+3))
	left := float64(m.Rect.Min.X) + (float64(m.Rect.Dx())-dot*wide)/2
	top := float64(m.Rect.Min.Y) + (float64(m.Rect.Dy())-dot*(roomRows*rowHigh-3))/2
	at := func(column, row int) (x, y float64) {
		return left + dot*float64(column*(dotmatrix.Cols+dotmatrix.Gap)), top + dot*float64(row*rowHigh)
	}
	faint := lit
	faint.A = 140
	for row, words := range [roomRows - 1][2]string{{"", f.State}, {"RT60", f.Reverb}, {"DELAY", f.Delay}, {"LEVEL", f.Level}, {"CAL", f.Mic}} {
		column := 0
		if words[0] != "" {
			x, y := at(0, row)
			dotTextDraw(m, x, y, dot, words[0], faint)
			column = roomNames
		}
		text := []rune(words[1])
		text = text[:min(len(text), roomColumns-column)]
		x, y := at(column, row)
		dotTextDraw(m, x, y, dot, string(text), lit)
	}
	x, y := at(0, roomRows-1)
	dotTextDraw(m, x, y, dot, "SLOTS", faint)
	for i, full := range f.Full {
		c := roomSlotColors[i]
		slot := color.RGBA{uint8(255 * c[0]), uint8(255 * c[1]), uint8(255 * c[2]), 255}
		if !full {
			slot.A = 70
		}
		column := roomNames + 3*i
		x, y := at(column, roomRows-1)
		dotTextDraw(m, x, y, dot, string(rune('1'+i)), slot)
		if i == f.Slot {
			x, _ := at(column+1, roomRows-1)
			dotTextDraw(m, x, y, dot, "<", lit)
		}
	}
}

// dotTextDraw draws text in dots dot apart from x, y.
func dotTextDraw(m *image.RGBA, x, y, dot float64, text string, c color.RGBA) {
	for i, r := range []rune(text) {
		if r != ' ' && !dotmatrix.Has(r) {
			r = '-' // a file's name can have any
		}
		for row, bits := range dotmatrix.Glyph(r) {
			for col := range dotmatrix.Cols {
				if bits>>(dotmatrix.Cols-1-col)&1 != 0 {
					dotDraw(m, x+dot*float64(i*(dotmatrix.Cols+dotmatrix.Gap)+col), y+dot*float64(row), dot*0.88, c)
				}
			}
		}
	}
}

// dotDraw lays c at its own alpha over a square side wide from x, y, its edges shared
// with the pixels they cross.
func dotDraw(m *image.RGBA, x, y, side float64, c color.RGBA) {
	cover := func(p int, from float64) float64 {
		return max(0, min(float64(p+1), from+side)-max(float64(p), from))
	}
	box := image.Rect(int(x), int(y), int(math.Ceil(x+side)), int(math.Ceil(y+side))).Intersect(m.Rect)
	for py := box.Min.Y; py < box.Max.Y; py++ {
		for px := box.Min.X; px < box.Max.X; px++ {
			a := cover(px, x) * cover(py, y) * float64(c.A) / 255
			o := m.PixOffset(px, py)
			for k, v := range [3]uint8{c.R, c.G, c.B} {
				was := float64(m.Pix[o+k])
				m.Pix[o+k] = uint8(math.Round(was + a*(float64(v)-was)))
			}
		}
	}
}
