package videoscope

import (
	"encoding/binary"
	"math"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The sizes of the two screens, in cells that count what falls on them.
const (
	WaveformWide = 256
	// WaveformHigh has two of a picture's 256 levels to a cell, so that an even
	// ramp is even.
	WaveformHigh = 153
	// VectorSize is odd, for gray to be at the middle of a cell.
	VectorSize = 201
)

const (
	// levelTop is the level at the upper edge of the waveform, and the lower edge is
	// as far below black as this is above white.
	levelTop = 280.5
	// levelsRow is the levels in a row.
	levelsRow = 2
	// vectorReach is the length of U and V at the vectorscope's edge, at a gain of 1.
	// Red at 100% is at 0.632, the farthest of SD's.
	vectorReach = 0.7
	// GainMost is the most that the vectorscope is turned up.
	GainMost = 8
	// samplesMost bounds how many of a picture's pixels are read. A larger picture
	// has some left out, others in each row.
	samplesMost = 1 << 16
)

// Show is what the waveform monitor shows of a picture.
type Show int

// What it shows: the brightness, red, green and blue side by side, or those three
// over each other.
const (
	ShowLuma Show = iota
	ShowParade
	ShowOverlay
	ShowCount
)

// Settings are the knobs of the scopes. At its zero they show the brightness of the
// whole picture.
type Settings struct {
	Show Show
	// Line is the one line of the picture to show, from 1 at the top, or 0 for all.
	Line int
	// HD is to use the HD matrix, not SD's.
	HD bool
	// Gain turns the vectorscope up, for a pale picture. 0 is 1.
	Gain float64
}

// Matrix is the one that s asks for.
func (s *Settings) Matrix() *Matrix {
	if s.HD {
		return &HD
	}
	return &SD
}

func (s *Settings) gain() float64 {
	if s.Gain <= 0 {
		return 1
	}
	return min(s.Gain, GainMost)
}

// A signal's row on the waveform and its place on the vectorscope lie in one number,
// 21 bits each with 10 of them for the part of a cell, so one sum makes all three.
const (
	laneBits  = 21
	laneParts = 10
	laneMask  = 1<<(laneBits-laneParts) - 1
	// laneMiddle is added to the place across and down the vectorscope, which keeps
	// what is off its screen above 0.
	laneMiddle = 1 << (laneBits - laneParts - 1)
)

// Scopes counts how often a picture has each brightness at each place, and each
// color. The zero is ready.
type Scopes struct {
	wave   [3][]uint32 // the waveform's cells, the first alone but for ShowOverlay
	vector []uint32
	read   Settings
	counts int // how many pixels were read

	// lanes are what a level of red, of green and of blue adds to the three places,
	// and rows the row of a level by itself.
	lanes    [3][256]uint64
	rows     [256]int
	lanesFor Settings

	places    []place
	placesFor int

	spots      spots
	wavesTone  [3]toneTable
	vectorTone toneTable
	tint       []byte // the color of each place on the vectorscope
	tintHD     bool
}

// place is where a pixel of a row begins in its bytes, and the waveform's column.
type place struct{ at, column int }

func (s *Scopes) start() {
	if s.vector != nil {
		return
	}
	for i := range s.wave {
		s.wave[i] = make([]uint32, WaveformWide*WaveformHigh)
	}
	s.vector = make([]uint32, VectorSize*VectorSize)
	for l := range s.rows {
		s.rows[l] = int((levelTop - float64(l)) / levelsRow)
	}
	s.lanesSet(Settings{})
}

// lanesSet works out the lanes for the matrix and gain of set.
func (s *Scopes) lanesSet(set Settings) {
	m, k := set.Matrix(), set.gain()*VectorSize/2/vectorReach
	for c := range s.lanes {
		for l := range 256 {
			var one [3]float64
			one[c] = float64(l) / 255
			y, u, v := m.YUV(one[0], one[1], one[2])
			row, across, down := -y*255/levelsRow, u*k, -v*k
			if c == 0 {
				row += levelTop / levelsRow
				across += laneMiddle + VectorSize/2.
				down += laneMiddle + VectorSize/2.
			}
			part := func(x float64) uint64 {
				return uint64(int64(math.Round(x * (1 << laneParts)))) //nolint:gosec // less than 0 is to wrap, for the sum to be right
			}
			s.lanes[c][l] = part(row) + part(across)<<laneBits + part(down)<<(2*laneBits)
		}
	}
	s.lanesFor = set
}

// placesSet lists the pixels of a row to read, wide of them, at least one for each
// column.
func (s *Scopes) placesSet(wide int) {
	if s.placesFor == wide {
		return
	}
	n := max(wide, WaveformWide)
	s.places, s.placesFor = make([]place, n), wide
	for i := range s.places {
		s.places[i] = place{4 * (i * wide / n), i * WaveformWide / n}
	}
}

// Read counts a picture, over what was read before. A part that is seen through is
// read as it is over black, as the monitor has it.
func (s *Scopes) Read(f *videoin.Frame, set Settings) {
	s.start()
	for i := range s.wave {
		if i == 0 || s.read.Show == ShowOverlay {
			clear(s.wave[i])
		}
	}
	clear(s.vector)
	s.read, s.counts = set, 0
	if f == nil || f.W <= 0 || f.H <= 0 || len(f.Pix) < 4*f.W*f.H {
		return
	}
	if set.HD != s.lanesFor.HD || set.gain() != s.lanesFor.gain() {
		s.lanesSet(set)
	}
	s.placesSet(f.W)
	from, to, step := 0, f.H, (len(s.places)*f.H+samplesMost-1)/samplesMost
	if set.Line > 0 {
		from = min(set.Line, f.H) - 1
		to, step = from+1, (len(s.places)+samplesMost-1)/samplesMost
	}
	for y := from; y < to; y++ {
		row := f.Pix[4*f.W*y : 4*f.W*(y+1)]
		switch set.Show {
		case ShowParade:
			s.rowParade(row, y%step, step)
		case ShowOverlay:
			s.rowOverlay(row, y%step, step)
		default:
			s.rowLuma(row, y%step, step)
		}
		if n := len(s.places) - y%step; n > 0 {
			s.counts += (n + step - 1) / step
		}
	}
}

func (s *Scopes) rowLuma(row []byte, i, step int) {
	wave, vector, red, green, blue := s.wave[0][:WaveformWide*WaveformHigh], s.vector[:VectorSize*VectorSize], &s.lanes[0], &s.lanes[1], &s.lanes[2]
	for ; i < len(s.places); i += step {
		at := s.places[i]
		c := binary.LittleEndian.Uint32(row[at.at:])
		sum := red[c&255] + green[c>>8&255] + blue[c>>16&255]
		wave[int(sum>>laneParts&laneMask)*WaveformWide+at.column]++
		across, down := uint32(sum>>(laneBits+laneParts)&laneMask)-laneMiddle, uint32(sum>>(2*laneBits+laneParts))-laneMiddle
		if across < VectorSize && down < VectorSize {
			vector[down*VectorSize+across]++
		}
	}
}

// paradeWide is how wide each of the three is, side by side.
const paradeWide = WaveformWide / 3

func (s *Scopes) rowParade(row []byte, i, step int) {
	wave := s.wave[0]
	for ; i < len(s.places); i += step {
		at := s.places[i]
		c := binary.LittleEndian.Uint32(row[at.at:])
		column := at.column * paradeWide / WaveformWide
		wave[s.rows[c&255]*WaveformWide+column]++
		wave[s.rows[c>>8&255]*WaveformWide+column+paradeWide]++
		wave[s.rows[c>>16&255]*WaveformWide+column+2*paradeWide]++
		s.vectorAdd(c)
	}
}

func (s *Scopes) rowOverlay(row []byte, i, step int) {
	for ; i < len(s.places); i += step {
		at := s.places[i]
		c := binary.LittleEndian.Uint32(row[at.at:])
		s.wave[0][s.rows[c&255]*WaveformWide+at.column]++
		s.wave[1][s.rows[c>>8&255]*WaveformWide+at.column]++
		s.wave[2][s.rows[c>>16&255]*WaveformWide+at.column]++
		s.vectorAdd(c)
	}
}

func (s *Scopes) vectorAdd(c uint32) {
	sum := s.lanes[0][c&255] + s.lanes[1][c>>8&255] + s.lanes[2][c>>16&255]
	across, down := uint32(sum>>(laneBits+laneParts)&laneMask)-laneMiddle, uint32(sum>>(2*laneBits+laneParts))-laneMiddle
	if across < VectorSize && down < VectorSize {
		s.vector[down*VectorSize+across]++
	}
}

// Trace is the level of each pixel of one line, 0 to 1, in dst grown to fit, to be drawn
// as a beam draws it. channel is 0 for the brightness, or 1, 2 or 3 for red, green, blue.
func Trace(f *videoin.Frame, line, channel int, m *Matrix, dst []float32) []float32 {
	dst = dst[:0]
	if f == nil || f.W <= 0 || f.H <= 0 || len(f.Pix) < 4*f.W*f.H {
		return dst
	}
	y := min(max(line, 1), f.H) - 1
	row := f.Pix[4*f.W*y : 4*f.W*(y+1)]
	for i := 0; i < len(row); i += 4 {
		if channel > 0 {
			dst = append(dst, float32(row[i+min(channel, 3)-1])/255)
			continue
		}
		l, _, _ := m.YUV(float64(row[i]), float64(row[i+1]), float64(row[i+2]))
		dst = append(dst, float32(l/255))
	}
	return dst
}
