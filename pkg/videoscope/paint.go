package videoscope

import (
	"encoding/binary"
	"math"
	"math/bits"
)

// Look is how a screen is painted.
type Look struct {
	// Beam is how bright the beam is: 1 as it should be, 0 off.
	Beam float64
	// Color is the phosphor's.
	Color [3]byte
	// Tinted has the vectorscope show each place in the color it stands for.
	Tinted bool
}

// The colors of the parade's three, light enough to be read on black.
var channelColors = [3][3]byte{{255, 72, 60}, {70, 235, 90}, {80, 130, 255}}

// How far down the counts are seen: the brightness goes by their logarithm, so that one
// line among 480 shows beside a field all of one color, which would else burn a hole.
const (
	waveformRange = 5000.
	vectorRange   = 50000.
)

// spotSide is how much of the beam falls on the cell beside the one it is on, as a
// part of an eighth.
const spotSide = 3

// toneSteps is how many brightnesses there are to each doubling of the count.
const toneSteps = 16

const tones = 33 * toneSteps

// toneOf is the place of a count in a table of tones.
func toneOf(count uint32) int {
	n := bits.Len32(count)
	return n*toneSteps + int(count<<(33-n)>>28)
}

// toneCount is the least count that has its tone at i.
func toneCount(i int) float64 {
	n := i / toneSteps
	if n == 0 {
		return 0
	}
	return math.Ldexp(1+float64(i%toneSteps)/toneSteps, n-1)
}

// toneFor is what a tone table is made for.
type toneFor struct {
	color              [3]byte
	beam, whole, reach float64
}

// toneTable has the color of every count, as made for its settings.
type toneTable struct {
	of   [tones]uint32
	made toneFor
}

// set fills t, where all of whole counts at one place are full brightness.
func (t *toneTable) set(want toneFor) {
	if t.made == want {
		return
	}
	t.made = want
	full := math.Log1p(want.reach)
	for i := range t.of {
		t.of[i] = black
		if i < toneSteps || !(want.beam > 0) || want.whole <= 0 {
			continue
		}
		b := min(math.Log1p(want.reach*want.beam*toneCount(i)/want.whole)/full, 1)
		// The brightest goes toward white, as a phosphor driven hard does.
		white := 0.6 * max(b-0.75, 0) / 0.25
		for c, v := range want.color {
			x := float64(v) * b
			t.of[i] |= uint32(x+(255-x)*white*white) << (8 * c)
		}
	}
}

const black = 255 << 24

// spotWhole is what the spread cells of one count come to at its middle.
const spotWhole = 1 << (2 * spotSide)

// spots spreads the counts of a screen over the beam's spot, a row at a time.
type spots struct {
	across [max(WaveformHigh, VectorSize) + 2][]uint32 // from the row above the top
	lit    [max(WaveformHigh, VectorSize) + 2]bool
	row    []uint32
	wide   int
}

func (s *spots) set(cells []uint32, wide, high int) {
	if s.row == nil {
		s.row = make([]uint32, max(WaveformWide, VectorSize))
		for i := range s.across {
			s.across[i] = make([]uint32, len(s.row))
		}
	}
	s.wide = wide
	clear(s.across[0])
	clear(s.across[high+1])
	s.lit[0], s.lit[high+1] = false, false
	for y := range high {
		row, dst := cells[y*wide:(y+1)*wide], s.across[y+1][:wide]
		left, here, on := uint32(0), row[0], row[0]
		for x, right := range row[1:] {
			dst[x] = left + here<<spotSide + right
			left, here = here, right
			on |= right
		}
		dst[wide-1] = left + here<<spotSide
		s.lit[y+1] = on != 0
	}
}

// at is row y of the screen spread, or nil if it is dark. The next call changes it.
func (s *spots) at(y int) []uint32 {
	if !s.lit[y] && !s.lit[y+1] && !s.lit[y+2] {
		return nil
	}
	above, here, below, row := s.across[y][:s.wide], s.across[y+1][:s.wide], s.across[y+2][:s.wide], s.row[:s.wide]
	for x := range row {
		row[x] = above[x] + here[x]<<spotSide + below[x]
	}
	return row
}

func sized(dst []byte, n int) []byte {
	if cap(dst) < n {
		return make([]byte, n)
	}
	return dst[:n]
}

func blacken(dst []byte) {
	for i := 0; i+4 <= len(dst); i += 4 {
		binary.LittleEndian.PutUint32(dst[i:], black)
	}
}

// PaintWaveform is the waveform last read, WaveformWide by WaveformHigh in RGBA, in dst
// grown to fit. The parade and the overlay have colors of their own.
func (s *Scopes) PaintWaveform(dst []byte, look Look) []byte {
	s.start()
	dst = sized(dst, 4*WaveformWide*WaveformHigh)
	blacken(dst)
	look.Beam = max(look.Beam, 0) // and no NaN, which is like nothing
	want := toneFor{look.Color, look.Beam, spotWhole * float64(s.counts) / WaveformWide, waveformRange}
	parts := 1
	if s.read.Show == ShowParade {
		want.whole, parts = spotWhole*float64(s.counts)/paradeWide, 3
	}
	layers := 1
	if s.read.Show == ShowOverlay {
		layers = 3
	}
	for c := range max(parts, layers) {
		if parts+layers > 2 {
			want.color = channelColors[c]
		}
		s.wavesTone[c].set(want)
	}
	for layer := range layers {
		s.spots.set(s.wave[layer], WaveformWide, WaveformHigh)
		for y := range WaveformHigh {
			row := s.spots.at(y)
			if row == nil {
				continue
			}
			out := dst[4*WaveformWide*y : 4*WaveformWide*(y+1)]
			if layers == 1 {
				for part := range parts {
					from, to := part*paradeWide, (part+1)*paradeWide
					if part == parts-1 {
						to = WaveformWide
					}
					tone := &s.wavesTone[part].of
					for x := from; x < to; x++ {
						if n := row[x]; n != 0 {
							binary.LittleEndian.PutUint32(out[4*x:], tone[toneOf(n)])
						}
					}
				}
				continue
			}
			tone := &s.wavesTone[layer].of
			for x, n := range row {
				if n == 0 {
					continue
				}
				p := out[4*x : 4*x+4]
				add := tone[toneOf(n)]
				p[0] = byte(min(uint32(p[0])+add&255, 255))
				p[1] = byte(min(uint32(p[1])+add>>8&255, 255))
				p[2] = byte(min(uint32(p[2])+add>>16&255, 255))
			}
		}
	}
	return dst
}

// PaintVector is the vectorscope as it was last read, VectorSize a side in RGBA with
// row 0 the top, in dst grown to fit.
func (s *Scopes) PaintVector(dst []byte, look Look) []byte {
	s.start()
	dst = sized(dst, 4*VectorSize*VectorSize)
	blacken(dst)
	want := toneFor{look.Color, max(look.Beam, 0), spotWhole * float64(s.counts), vectorRange}
	if look.Tinted {
		want.color = [3]byte{255, 255, 255}
		s.tintSet(s.read)
	}
	s.vectorTone.set(want)
	s.spots.set(s.vector, VectorSize, VectorSize)
	tone := &s.vectorTone.of
	for y := range VectorSize {
		row := s.spots.at(y)
		if row == nil {
			continue
		}
		out := dst[4*VectorSize*y : 4*VectorSize*(y+1)]
		for x, n := range row {
			if n == 0 {
				continue
			}
			c := tone[toneOf(n)]
			if look.Tinted {
				at := 3 * (y*VectorSize + x)
				t, b := s.tint[at:at+3], c&255
				c = black | uint32(t[0])*b/255 | uint32(t[1])*b/255<<8 | uint32(t[2])*b/255<<16
			}
			binary.LittleEndian.PutUint32(out[4*x:], c)
		}
	}
	return dst
}

// tintSet works out the color of each place on the vectorscope: its hue as bright as
// a screen has it, paler toward the middle. It turns with the picture.
func (s *Scopes) tintSet(set Settings) {
	if s.tint != nil && s.tintFor.HD == set.HD && s.tintFor.Turn == set.Turn {
		return
	}
	if s.tint == nil {
		s.tint = make([]byte, 3*VectorSize*VectorSize)
	}
	s.tintFor = set
	m := set.Matrix()
	turn, up := math.Sincos(set.Turn * math.Pi / 180)
	for i := range VectorSize * VectorSize {
		u := (float64(i%VectorSize) - VectorSize/2) / (VectorSize / 2)
		v := (VectorSize/2 - float64(i/VectorSize)) / (VectorSize / 2)
		r, g, b := m.RGB(0, u*up+v*turn, v*up-u*turn)
		low := min(r, g, b)
		wide := max(r, g, b) - low
		pale := 1 - min(math.Hypot(u, v)*2.5, 0.85)
		for c, x := range [3]float64{r, g, b} {
			if wide > 0 {
				x = (x - low) / wide
			}
			s.tint[3*i+c] = byte(255 * (pale + (1-pale)*x))
		}
	}
}
