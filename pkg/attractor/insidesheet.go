package attractor

import (
	"image"
	"image/color"
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/colormap"
	"github.com/0magnet/chaosrack/pkg/rasterview"

	sg "github.com/0magnet/audioprism-go/pkg/spectrogram"
)

// The analyzers that are flat pictures, as models inside (moduleinside.go): each
// measures the rack's sound for itself and paints it on a sheet, brighter where there is
// more of it, for the Rutt-Etra to lift its lines by.

// insideSheetMap is the colormap of those pictures. The rack's MAP is not asked: a
// rainbow, or audioprism's heat, is darker again where it is louder.
const insideSheetMap = 5 // magma

// insideSheetReader is one of the analyzers.
type insideSheetReader interface {
	Set(id string, v float32) bool
	// paint paints s after seconds more, of which fresh is the sound.
	paint(s *insideSheet, fresh [2][]float32, rate int, seconds float64)
}

// insideSheetReaders make them, by their models.
var insideSheetReaders = map[string]func() insideSheetReader{
	modelSpectrogram.Key: func() insideSheetReader {
		return &insideSpectrogram{ctl: NewSpectroControls(), feed: SpectroFeed{Relief: true}}
	},
	modelRecurrence.Key: func() insideSheetReader {
		r := &insideRecurrence{Recurrence: NewRecurrence()}
		r.Leveled = true
		return r
	},
	modelRTA.Key:      func() insideSheetReader { return &insideRTA{NewRTA()} },
	modelTransfer.Key: func() insideSheetReader { return &insideTransfer{NewTransfer()} },
}

// insideSheeted reports whether model is one of them.
func insideSheeted(model string) bool { return insideSheetReaders[model] != nil }

// insideHeardMost is how much of the sound a sheet keeps: the longest window read.
const insideHeardMost = max(RTAFFT, XferFFT)

// insideSheet is one of them as a sound's figure.
type insideSheet struct {
	reader  insideSheetReader
	half    [2]float64 // of the sheet
	surface rasterview.Surface
	levels  []uint8 // of each of the picture's places, from the top left
	rolls   bool    // the picture is a ring of columns (rolling), head the oldest
	head    int

	fresh [2][]float32
	heard [2][]float32 // the newest of the sound
	rate  int
	now   float64 // the seconds it has run
}

// The places that a sheet has across and up. A spectrogram has a column a place.
const (
	insideSheetWide = 640
	insideSheetHigh = 480
)

func newInsideSheet(model string) *insideSheet {
	reader := insideSheetReaders[model]
	if reader == nil {
		return nil
	}
	s := &insideSheet{reader: reader(), half: [2]float64{float64(insideSheetWide) / insideSheetHigh, 1}}
	if model == modelRecurrence.Key {
		s.half[0] = 1 // a square
	}
	w, h := float32(s.half[0]), float32(s.half[1])
	s.surface = rasterview.Surface{
		Verts: []float32{-w, -h, 0, 0, 0, w, -h, 0, 1, 0, w, h, 0, 1, 1, -w, h, 0, 0, 1},
		Faces: []uint16{0, 1, 2, 0, 2, 3},
	}
	s.sized(int(float64(insideSheetHigh)*s.half[0]), insideSheetHigh)
	return s
}

// sized gives the sheet a dark picture w by h.
func (s *insideSheet) sized(w, h int) {
	s.surface.Pic, s.levels = image.NewRGBA(image.Rect(0, 0, w, h)), make([]uint8, w*h)
	s.colored()
}

// Set turns the analyzer's knob id to v.
func (s *insideSheet) Set(id string, v float32) bool { return s.reader.Set(id, v) }

// Hear takes the next samples of the rack's sound.
func (s *insideSheet) Hear(signals [4][]float32, rate int) {
	s.rate = rate
	for c := range s.fresh {
		s.fresh[c] = append(s.fresh[c], signals[c]...)
		s.heard[c] = append(s.heard[c], signals[c]...)
		if over := len(s.heard[c]) - insideHeardMost; over > 0 {
			s.heard[c] = append(s.heard[c][:0], s.heard[c][over:]...)
		}
	}
}

// SurfaceNext is the sheet dt seconds after the last.
func (s *insideSheet) SurfaceNext(dt float64) *rasterview.Surface {
	if dt > 0 {
		s.now += dt
		s.reader.paint(s, s.fresh, s.rate, dt)
		s.fresh[0], s.fresh[1] = s.fresh[0][:0], s.fresh[1][:0]
	}
	return &s.surface
}

// FigureNext is that as a figure.
func (s *insideSheet) FigureNext(dt float64) Figure {
	return surfaceFigure(s.SurfaceNext(dt), s.Reach())
}

// Reach is how far a corner is from the middle.
func (s *insideSheet) Reach() float64 { return math.Hypot(s.half[0], s.half[1]) }

// Outline is what it is framed by, which has it fill the picture to its edges.
func (s *insideSheet) Outline() [][3]float64 {
	x, y := s.half[0]*GridFill, s.half[1]*GridFill
	return [][3]float64{{-x, -y, 0}, {x, -y, 0}, {x, y, 0}, {-x, y, 0}}
}

// SpotSeen is the place at x, y of the sheet for the depth of the picture: as far toward
// the viewer as the brightest near it is bright.
func (s *insideSheet) SpotSeen(x, y float64) (at beampath.Point, seen bool) {
	across, up := s.size()
	reach := func(v float64, n int) (from, to int) {
		mid, half := (v+1)/2*float64(n), float64(n)/insideSpotsSide/2
		return max(int(mid-half), 0), min(int(math.Ceil(mid+half)), n)
	}
	left, right := reach(x, across)
	top, foot := reach(-y, up)
	level := uint8(0)
	for row := top; row < foot; row++ {
		for col := left; col < right; col++ {
			level = max(level, s.levels[s.place(col, row)])
		}
	}
	return beampath.Point{x * s.half[0], y * s.half[1], float64(level) / 255}, true
}

// insideSheetColors are insideSheetMap's, a level each.
var insideSheetColors = func() (out [256][4]uint8) {
	for i := range out {
		c := color.RGBAModel.Convert(colormap.At(insideSheetMap, float64(i)/255)).(color.RGBA) //nolint:errcheck // the model's own
		out[i] = [4]uint8{c.R, c.G, c.B, 255}
	}
	return out
}()

// colored paints the picture from its levels.
func (s *insideSheet) colored() {
	pix := s.surface.Pic.Pix
	for i, v := range s.levels {
		copy(pix[4*i:4*i+4], insideSheetColors[v][:])
	}
	s.surface.PicChange++
	s.surface.PicRows = [2]int{}
}

// line is a line between two places of the sheet, -1 to 1 each way, in a brush wide by
// high, as bright as its ends are green.
func (s *insideSheet) line(a, b PlotVertex, wide, high int) {
	size := s.surface.Pic.Rect.Size()
	at := func(p PlotVertex) (x, y float64) {
		return (float64(p.X)+1)/2*float64(size.X) - 0.5, (1-float64(p.Y))/2*float64(size.Y) - 0.5
	}
	ax, ay := at(a)
	bx, by := at(b)
	steps := max(math.Ceil(max(math.Abs(bx-ax), math.Abs(by-ay))), 1)
	for k := 0.0; k <= steps; k++ {
		t := k / steps
		level := uint8(255 * min(max(float64(a.C[1])*(1-t)+float64(b.C[1])*t, 0), 1))
		left, top := int(math.Round(ax+(bx-ax)*t))-(wide-1)/2, int(math.Round(ay+(by-ay)*t))-(high-1)/2
		for y := max(top, 0); y < min(top+high, size.Y); y++ {
			for x := max(left, 0); x < min(left+wide, size.X); x++ {
				s.levels[y*size.X+x] = max(s.levels[y*size.X+x], level)
			}
		}
	}
}

// insideGray has the bands be as bright as they are high: colormap 2 is grayscale.
var insideGray = AnalyzerColors{Map: 2, Mapped: true}

// insideSpectrogram is the spectrogram, a column of the picture a column of it.
type insideSpectrogram struct {
	ctl    *SpectroControls
	feed   SpectroFeed
	size   int // of the transform
	rows   int
	queued [][]byte
}

// Set turns one of the spectrogram's knobs.
func (p *insideSpectrogram) Set(id string, v float32) bool { return p.ctl.Set(id, v) }

// insideLevel is a magnitude as a level, 0 to 255 between MIN and MAX.
func insideLevel(mag float64) color.Color {
	v := sg.Normalize(spectMagnitude(mag), spectMagMin(), spectMagMax())
	return color.Gray{Y: uint8(255 * min(max(v, 0), 1))}
}

func (p *insideSpectrogram) paint(s *insideSheet, fresh [2][]float32, rate int, _ float64) {
	p.ctl.Apply()
	if size, rows := SpectroSize(), p.ctl.Rows(); size != p.size || rows != p.rows {
		p.size, p.rows = size, rows
		p.feed.Reset(size)
		s.rolling()
	}
	x := p.ctl.Fold(fresh[0], fresh[1])
	p.feed.Add(x[max(len(x)-p.feed.Room(), 0):], rate)
	p.feed.Step(p.ctl, insideLevel)
	p.queued = p.queued[:0]
	p.feed.Flush(s.now*1000, func(col []byte) { p.queued = append(p.queued, col) })
	if len(p.queued) > 0 {
		s.scroll(p.queued)
	}
}

// rolling makes the sheet one that scroll adds to: its picture has a row for each column
// of the sheet, and the oldest is written over, so that few of them change.
func (s *insideSheet) rolling() {
	s.rolls, s.head = true, 0
	s.sized(insideSheetHigh, insideSheetWide)
	s.facesRolled()
}

// size is how many places the sheet has across and up.
func (s *insideSheet) size() (across, up int) {
	size := s.surface.Pic.Rect.Size()
	if s.rolls {
		return size.Y, size.X
	}
	return size.X, size.Y
}

// place is which of levels is at x from the left and y from the top.
func (s *insideSheet) place(x, y int) int {
	if !s.rolls {
		return y*s.surface.Pic.Rect.Dx() + x
	}
	if x += s.head; x >= insideSheetWide {
		x -= insideSheetWide
	}
	return x*insideSheetHigh + insideSheetHigh - 1 - y
}

// facesRolled has the sheet show the picture's rows from head to the last, and then those
// before it.
func (s *insideSheet) facesRolled() {
	w, h, n := float32(s.half[0]), float32(s.half[1]), float32(insideSheetWide)
	const inset = 0.5 // of a row, so that the newest does not shine into the oldest
	head := float32(s.head)
	seam, from, to := w-2*w*head/n, 1-(head+inset)/n, 1-max(head-inset, 0)/n
	s.surface.Verts = append(s.surface.Verts[:0],
		-w, -h, 0, 0, from, seam, -h, 0, 0, 0, seam, h, 0, 1, 0, -w, h, 0, 1, from,
		seam, -h, 0, 0, 1, w, -h, 0, 0, to, w, h, 0, 1, to, seam, h, 0, 1, 1)
	s.surface.Faces = append(s.surface.Faces[:0], 0, 1, 2, 0, 2, 3, 4, 5, 6, 4, 6, 7)
}

// scroll moves the sheet to the left by cols, which come in at its right: RGBA from the
// lowest row up, their red the level.
func (s *insideSheet) scroll(cols [][]byte) {
	const w, h = insideSheetWide, insideSheetHigh
	cols = cols[max(len(cols)-w, 0):]
	first := s.head
	for _, col := range cols {
		rows, pix := len(col)/4, s.surface.Pic.Pix[4*h*s.head:]
		for up := range h {
			// The loudest of the rows that fall in this one: a thin tone is not lost.
			from, level := up*rows/h, uint8(0)
			for r := from; r < min(max((up+1)*rows/h, from+1), rows); r++ {
				level = max(level, col[4*r])
			}
			s.levels[h*s.head+up] = level
			copy(pix[4*up:4*up+4], insideSheetColors[level][:])
		}
		s.head = (s.head + 1) % w
	}
	s.surface.PicChange++
	if s.surface.PicRows = [2]int{first, first + len(cols)}; first+len(cols) > w {
		s.surface.PicRows = [2]int{}
	}
	s.facesRolled()
}

// insideRecurrence is the recurrence plot of the sound.
type insideRecurrence struct {
	*Recurrence
	tau float32
}

// Set turns one of its knobs, or τ.
func (r *insideRecurrence) Set(id string, v float32) bool {
	if id == knobTakensTau.ID {
		r.tau = v
		return true
	}
	return r.Recurrence.Set(id, v)
}

func (r *insideRecurrence) paint(s *insideSheet, _ [2][]float32, rate int, _ float64) {
	x := FoldChan(0, s.heard[0], s.heard[1])
	if !r.FromAudio(x, len(x), rate, r.tau) {
		return
	}
	if s.surface.Pic.Rect.Dx() != RecurrenceSide {
		s.sized(RecurrenceSide, RecurrenceSide)
	}
	// Its first row is the oldest moment, at the bottom.
	mat := r.Matrix()
	for y := range RecurrenceSide {
		copy(s.levels[y*RecurrenceSide:(y+1)*RecurrenceSide], mat[(RecurrenceSide-1-y)*RecurrenceSide:])
	}
	s.colored()
}

// insideRTA is the octave bands, each a block as high as it is loud.
type insideRTA struct{ *RTA }

func (r *insideRTA) paint(s *insideSheet, _ [2][]float32, rate int, seconds float64) {
	if l, rt := s.newest(RTAFFT); l != nil {
		r.Analyze(r.Fold(l, rt), rate, s.now*1000)
	}
	r.Advance(min(seconds*60, 60))
	clear(s.levels)
	bars, marks := r.Lines(insideGray)
	wide := max(insideSheetWide*3/2/max(len(bars), 1), 1)
	for i := 1; i < len(bars); i += 2 {
		if bars[i].Y > bars[i-1].Y {
			s.line(bars[i-1], bars[i], wide, 1)
			s.line(marks[i-1], marks[i], 1, 3)
		}
	}
	s.colored()
}

// insideTransfer is the curves between the left and the right.
type insideTransfer struct{ *Transfer }

func (t *insideTransfer) paint(s *insideSheet, _ [2][]float32, rate int, _ float64) {
	if l, r := s.newest(XferFFT); l != nil && t.Due(s.now*1000) {
		t.Analyze(l, r, rate)
	}
	clear(s.levels)
	lines := t.Lines(AnalyzerColors{Flat: [3]float32{1, 1, 1}})
	for i := 1; i < len(lines); i += 2 {
		s.line(lines[i-1], lines[i], 3, 3)
	}
	s.colored()
}

// newest is the newest n samples of the left and the right, or nil before there are.
func (s *insideSheet) newest(n int) (left, right []float32) {
	if len(s.heard[0]) < n {
		return nil, nil
	}
	return s.heard[0][len(s.heard[0])-n:], s.heard[1][len(s.heard[1])-n:]
}

// NewInsideModel is model for the picture: a Grid cell's own, or one of the sheets.
func NewInsideModel(model string) *GridModel {
	if s := newInsideSheet(model); s != nil {
		return &GridModel{Model: model, Sound: s}
	}
	return NewGridModel(model)
}
