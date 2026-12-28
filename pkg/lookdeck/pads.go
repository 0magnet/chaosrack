package lookdeck

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/draw"

	"github.com/0magnet/chaosrack/pkg/dotmatrix"
)

// Face is all that the picture of a bank's pads shows: which bank, the pad that is on
// and the one that comes, both by their numbers over all banks, how the displays are
// lit, and whether the next pad pressed is stored on or cleared.
type Face struct {
	Bank, On, Next int
	Led            color.RGBA // the lit dots
	LedDark        color.RGBA // the display behind them
	Armed          bool
	Unlit          bool // the rack has no power
}

// The colors of a pad. A rim is in the light of what the pad is.
var (
	padBay    = color.RGBA{12, 16, 21, 255}
	padBody   = color.RGBA{27, 34, 41, 255}
	padEdge   = color.RGBA{55, 67, 79, 255}
	padGlass  = color.RGBA{3, 5, 7, 255}
	padOn     = color.RGBA{70, 224, 138, 255}
	padNext   = color.RGBA{255, 176, 46, 255}
	padArmed  = color.RGBA{255, 59, 47, 255}
	ledBorder = color.RGBA{58, 0, 0, 255}
)

// PadBox is where pad i of a bank stands in a picture of the pads wide by high.
func PadBox(i, wide, high int) image.Rectangle {
	cw, ch := float64(wide)/PadColumns, float64(high)/PadRows
	x, y := float64(i%PadColumns)*cw, float64(i/PadColumns)*ch
	gap := max(3, cw*0.05)
	return image.Rect(int(math.Round(x+gap)), int(math.Round(y+gap)), int(math.Round(x+cw-gap)), int(math.Round(y+ch-gap)))
}

// PadAt is the pad of a bank at x, y of a picture of the pads wide by high.
func PadAt(x, y float64, wide, high int) int {
	if x < 0 || y < 0 || x >= float64(wide) || y >= float64(high) || wide <= 0 || high <= 0 {
		return PadNone
	}
	return int(x*PadColumns/float64(wide)) + PadColumns*int(y*PadRows/float64(high))
}

// PadsDraw is the picture of a bank's pads, all over m.
func PadsDraw(m *image.RGBA, f Face, book *Book) {
	draw.Draw(m, m.Rect, image.NewUniform(padBay), image.Point{}, draw.Src)
	for i := range BankPads {
		pad := f.Bank*BankPads + i
		padDraw(m, PadBox(i, m.Rect.Dx(), m.Rect.Dy()).Add(m.Rect.Min), f, pad, book.Pad(pad))
	}
}

func padDraw(m *image.RGBA, box image.Rectangle, f Face, pad int, l Look) {
	if box.Dx() < 12 || box.Dy() < 24 {
		return
	}
	radius := float64(box.Dx()) * 0.05
	rim, lit := padEdge, false
	switch {
	case f.Unlit:
	case pad == f.On:
		rim, lit = padOn, true
	case pad == f.Next:
		rim, lit = padNext, true
	case f.Armed:
		rim, lit = padArmed, false
	}
	if lit {
		glow := rim
		for i, a := range []uint8{38, 90} {
			glow.A = a
			roundFill(m, box.Inset(i-2), radius+2, glow)
		}
	}
	roundFill(m, box, radius, rim)
	width := 1
	if lit {
		width = 3
	}
	roundFill(m, box.Inset(width), radius-1, padBody)

	margin := max(4, box.Dx()/18)
	in := box.Inset(margin)
	led := max(13, box.Dx()/6)
	still := image.Rect(in.Min.X, in.Min.Y, in.Max.X, in.Max.Y-led-margin/2)
	draw.Draw(m, still, image.NewUniform(padGlass), image.Point{}, draw.Src)
	if l.Still != nil && !f.Unlit {
		stillDraw(m, still, l.Still)
	}
	nameDraw(m, image.Rect(in.Min.X, in.Max.Y-led, in.Max.X, in.Max.Y), f, l)
}

// stillDraw has the middle of s cover box.
func stillDraw(m *image.RGBA, box image.Rectangle, s *image.RGBA) {
	w, h := s.Rect.Dx(), s.Rect.Dy()
	if w*box.Dy() > h*box.Dx() {
		w = max(1, h*box.Dx()/box.Dy())
	} else {
		h = max(1, w*box.Dy()/box.Dx())
	}
	from := image.Rect(0, 0, w, h).Add(image.Pt((s.Rect.Dx()-w)/2, (s.Rect.Dy()-h)/2))
	draw.ApproxBiLinear.Scale(m, box, s, from, draw.Src, nil)
}

// PadEmpty is what the display of a pad without a look says.
const PadEmpty = "empty"

// padDots is how bright a dot that is not lit is, of 255, and padFaint those of an empty
// pad's word.
const (
	padDots  = 18
	padFaint = 90
)

// nameDraw is a pad's character display with its name, NameMost characters of dots.
func nameDraw(m *image.RGBA, box image.Rectangle, f Face, l Look) {
	draw.Draw(m, box, image.NewUniform(ledBorder), image.Point{}, draw.Src)
	in := box.Inset(1)
	draw.Draw(m, in, image.NewUniform(f.LedDark), image.Point{}, draw.Src)
	name, bright := []rune(l.Name), uint8(255)
	if !l.Filled() {
		name, bright = []rune(PadEmpty), padFaint
	}
	const pitchChar = dotmatrix.Cols + dotmatrix.Gap
	dot := min(float64(in.Dx()-4)/(NameMost*pitchChar), float64(in.Dy()-2)/dotmatrix.Rows)
	if dot <= 0 {
		return
	}
	x0 := float64(in.Min.X) + (float64(in.Dx())-dot*(NameMost*pitchChar-dotmatrix.Gap))/2
	y0 := float64(in.Min.Y) + (float64(in.Dy())-dot*dotmatrix.Rows)/2
	for i := range NameMost {
		var glyph [dotmatrix.Rows]uint8
		if i < len(name) {
			glyph = dotmatrix.Glyph(name[i])
		}
		for row, bits := range glyph {
			for col := range dotmatrix.Cols {
				c := f.Led
				if c.A = padDots; !f.Unlit && bits>>(dotmatrix.Cols-1-col)&1 != 0 {
					c.A = bright
				}
				squareFill(m, x0+dot*float64(i*pitchChar+col), y0+dot*float64(row), dot*0.86, c)
			}
		}
	}
}

// squareFill lays c, at its own alpha, over a square side wide from x, y, its edges
// shared with the pixels they cross.
func squareFill(m *image.RGBA, x, y, side float64, c color.RGBA) {
	cover := func(p int, from float64) float64 {
		return max(0, min(float64(p+1), from+side)-max(float64(p), from))
	}
	for py := int(y); float64(py) < y+side; py++ {
		for px := int(x); float64(px) < x+side; px++ {
			lay(m, px, py, c, cover(px, x)*cover(py, y))
		}
	}
}

// roundFill lays c, at its own alpha, over box with round corners.
func roundFill(m *image.RGBA, box image.Rectangle, radius float64, c color.RGBA) {
	radius = max(radius, 0)
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			dx := max(float64(box.Min.X)+radius-(float64(x)+0.5), float64(x)+0.5-(float64(box.Max.X)-radius), 0)
			dy := max(float64(box.Min.Y)+radius-(float64(y)+0.5), float64(y)+0.5-(float64(box.Max.Y)-radius), 0)
			share := 1.0
			if dx > 0 && dy > 0 {
				share = min(max(radius-math.Hypot(dx, dy)+0.5, 0), 1)
			}
			lay(m, x, y, c, share)
		}
	}
}

// lay mixes share of c, by its alpha too, over a pixel of m.
func lay(m *image.RGBA, x, y int, c color.RGBA, share float64) {
	if !(image.Point{X: x, Y: y}).In(m.Rect) || share <= 0 {
		return
	}
	k := min(share, 1) * float64(c.A) / 255
	p := m.Pix[m.PixOffset(x, y):]
	for i, v := range [3]uint8{c.R, c.G, c.B} {
		p[i] = uint8(float64(p[i])*(1-k) + float64(v)*k + 0.5)
	}
	p[3] = 255
}

// Dimmed darkens an RGB picture, three bytes a pixel, by dim from 0 to 1.
func Dimmed(px []byte, dim float64) {
	if dim <= 0 {
		return
	}
	k := 1 - min(dim, 1)
	var to [256]byte
	for i := range to {
		to[i] = byte(float64(i)*k + 0.5)
	}
	for i, v := range px {
		px[i] = to[v]
	}
}
