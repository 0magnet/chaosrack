// Package observepic draws what an observation of the rack saw and heard as
// two pictures for an agent: a filmstrip of its frames in a grid, each
// labeled with its time, and a spectrogram of its sound over the same time,
// with the frames, the notes sent and the onsets heard marked on it.
package observepic

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"strconv"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"github.com/0magnet/chaosrack/pkg/listen"
)

// Frame is one picture of a filmstrip: packed RGB, W by H, and the label
// written under it.
type Frame struct {
	Px    []byte
	W, H  int
	Label string
}

// The pictures' sizes and colors.
const (
	// WidthMax is the widest picture drawn.
	WidthMax = 1600
	// SpectrogramHeight is the spectrogram picture's height.
	SpectrogramHeight = 300
	gap               = 4
	labelHeight       = 16
	nameWidth         = 120
)

var (
	paper     = color.NRGBA{16, 16, 20, 255}
	ink       = color.NRGBA{230, 230, 230, 255}
	inkDim    = color.NRGBA{150, 150, 160, 255}
	sentColor = color.NRGBA{80, 220, 255, 255}
	heardMark = color.NRGBA{255, 255, 255, 255}
	frameMark = color.NRGBA{120, 255, 120, 255}
)

// Columns is how many columns a filmstrip of n frames has: four up to
// sixteen frames, so a grid of them stays near the frames' own shape.
func Columns(n int) int {
	switch {
	case n <= 4:
		return max(n, 1)
	case n <= 9:
		return 3
	default:
		return 4
	}
}

// Filmstrip lays rows of frames out, each row a passage, with its name
// before it when names are given, in cols columns, no wider than width.
// A row longer than cols wraps onto the next line.
func Filmstrip(rows [][]Frame, names []string, cols, width int) *image.NRGBA {
	width = min(max(width, 200), WidthMax)
	left := 0
	if len(names) > 0 {
		left = nameWidth
	}
	cols = max(cols, 1)
	cellW := (width - left - gap*(cols+1)) / cols
	aspect := 9.0 / 16
	for _, r := range rows {
		if len(r) > 0 && r[0].W > 0 {
			aspect = float64(r[0].H) / float64(r[0].W)
			break
		}
	}
	cellH := max(int(math.Round(float64(cellW)*aspect)), 1)
	lines := 0
	for _, r := range rows {
		lines += max((len(r)+cols-1)/cols, 1)
	}
	h := gap + lines*(cellH+labelHeight+gap)
	img := image.NewNRGBA(image.Rect(0, 0, width, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{paper}, image.Point{}, draw.Src)
	y := gap
	for ri, r := range rows {
		if ri < len(names) {
			text(img, 6, y+cellH/2, names[ri], ink)
		}
		for i, f := range r {
			if i > 0 && i%cols == 0 {
				y += cellH + labelHeight + gap
			}
			x := left + gap + (i%cols)*(cellW+gap)
			cell := image.Rect(x, y, x+cellW, y+cellH)
			if f.W > 0 && f.H > 0 && len(f.Px) >= 3*f.W*f.H {
				xdraw.ApproxBiLinear.Scale(img, cell, rgbImage(f), image.Rect(0, 0, f.W, f.H), xdraw.Src, nil)
			}
			text(img, x+2, y+cellH+12, f.Label, ink)
		}
		y += cellH + labelHeight + gap
	}
	return img
}

// rgbImage is f as an image.
func rgbImage(f Frame) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, f.W, f.H))
	for i := range f.W * f.H {
		copy(m.Pix[4*i:4*i+3], f.Px[3*i:3*i+3])
		m.Pix[4*i+3] = 255
	}
	return m
}

// Marks are the times a spectrogram marks: the frames, numbered from 1 as
// the filmstrip labels them, the notes sent, and the onsets heard, in the
// spectrogram's clock seconds.
type Marks struct {
	Frames []float64
	Sent   []float64
	Heard  []float64
}

// Spectrogram draws sp, width by SpectrogramHeight, with its time along the
// bottom in milliseconds from its start and marks: each frame a numbered
// green line, each note sent a blue tick under the plot, each onset heard a
// white tick over it.
func Spectrogram(sp listen.Spectrogram, m Marks, width int) *image.NRGBA {
	width = min(max(width, 200), WidthMax)
	const top, bottom, left = 14, 40, 44
	img := image.NewNRGBA(image.Rect(0, 0, width, SpectrogramHeight))
	draw.Draw(img, img.Bounds(), &image.Uniform{paper}, image.Point{}, draw.Src)
	plot := image.Rect(left, top, width-8, SpectrogramHeight-bottom)
	pw, ph := plot.Dx(), plot.Dy()
	if sp.Cols > 0 && sp.Rows > 0 {
		for y := range ph {
			row := min((ph-1-y)*sp.Rows/ph, sp.Rows-1)
			for x := range pw {
				col := min(x*sp.Cols/pw, sp.Cols-1)
				img.SetNRGBA(plot.Min.X+x, plot.Min.Y+y, heat(float64(sp.Level[row*sp.Cols+col])))
			}
		}
	}
	span := sp.To - sp.From
	xOf := func(t float64) int {
		if span <= 0 {
			return plot.Min.X
		}
		return plot.Min.X + int(math.Round((t-sp.From)/span*float64(pw-1)))
	}
	in := func(x int) bool { return x >= plot.Min.X && x < plot.Max.X }
	// The frequency axis: a label at each octave of 100 Hz.
	for _, f := range []float64{100, 1000, 10000} {
		if f < sp.LowHz || f > sp.HighHz {
			continue
		}
		y := plot.Max.Y - 1 - int(math.Log(f/sp.LowHz)/math.Log(sp.HighHz/sp.LowHz)*float64(ph-1))
		name := strconv.Itoa(int(f)) + "Hz"
		if f >= 1000 {
			name = strconv.Itoa(int(f/1000)) + "k"
		}
		text(img, 4, y+4, name, inkDim)
		for x := plot.Min.X - 4; x < plot.Min.X; x++ {
			img.SetNRGBA(x, y, inkDim)
		}
	}
	// The time axis, every 250, 500 or 1000 ms by the span.
	step := 0.25
	for span/step > 12 {
		step *= 2
	}
	for t := 0.0; t <= span+1e-9; t += step {
		x := xOf(sp.From + t)
		for y := plot.Max.Y; y < plot.Max.Y+4; y++ {
			img.SetNRGBA(x, y, inkDim)
		}
		text(img, x-8, SpectrogramHeight-4, strconv.Itoa(int(math.Round(t*1000))), inkDim)
	}
	for i, t := range m.Frames {
		x := xOf(t)
		if !in(x) {
			continue
		}
		for y := plot.Min.Y; y < plot.Max.Y; y += 2 {
			img.SetNRGBA(x, y, frameMark)
		}
		text(img, x+2, top-2, strconv.Itoa(i+1), frameMark)
	}
	for _, t := range m.Heard {
		if x := xOf(t); in(x) {
			for y := plot.Min.Y; y < plot.Min.Y+10; y++ {
				img.SetNRGBA(x, y, heardMark)
			}
		}
	}
	for _, t := range m.Sent {
		if x := xOf(t); in(x) {
			for y := plot.Max.Y + 4; y < plot.Max.Y+14; y++ {
				img.SetNRGBA(x, y, sentColor)
			}
		}
	}
	return img
}

// heat is a level from 0 to 1 as a color from black through purple and
// orange to pale yellow.
func heat(v float64) color.NRGBA {
	v = min(max(v, 0), 1)
	stops := [...][3]float64{{0, 0, 4}, {40, 11, 84}, {120, 28, 109}, {200, 60, 70}, {245, 125, 21}, {250, 200, 60}, {252, 255, 164}}
	p := v * float64(len(stops)-1)
	i := min(int(p), len(stops)-2)
	f := p - float64(i)
	var c [3]uint8
	for k := range 3 {
		c[k] = uint8(math.Round(stops[i][k] + (stops[i+1][k]-stops[i][k])*f))
	}
	return color.NRGBA{c[0], c[1], c[2], 255}
}

// text writes s with its baseline at x, y.
func text(img draw.Image, x, y int, s string, c color.Color) {
	d := font.Drawer{Dst: img, Src: image.NewUniform(c), Face: basicfont.Face7x13, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

// Label writes s on img with its baseline at x, y, as the pictures label
// what they show.
func Label(img draw.Image, x, y int, s string) { text(img, x, y, s, ink) }
