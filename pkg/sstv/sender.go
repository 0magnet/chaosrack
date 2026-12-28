package sstv

import (
	"image"
	"math"
)

// The header, in seconds: 300 ms of leader, a break of 10, 300 of leader, then a
// start bit, seven bits, their parity and a stop bit of 30 ms each.
const (
	leaderLong = 300 * ms
	breakLong  = 10 * ms
	bitLong    = 30 * ms
	bitsFrom   = 2*leaderLong + breakLong
	bitsLong   = 10 * bitLong
	headerLong = bitsFrom + bitsLong
)

const (
	// pauseLong is the silence after a picture, before the next one.
	pauseLong = 0.8
	// fadeLong is how long the sound takes to come up and to go.
	fadeLong = 5 * ms
)

// Sender makes the sound of one picture after another.
type Sender struct {
	// Take gives the picture for the next one, wide by high.
	Take func(wide, high int) *image.RGBA

	mode  *Mode
	pix   *image.RGBA
	at    float64 // seconds into the picture
	phase float64
	row   int // the line that lines is of, or -1
	lines [channels][]float32
}

// Start begins a picture in mode m with nothing before it.
func (s *Sender) Start(m *Mode) {
	s.mode, s.at, s.phase, s.row = m, 0, 0, -1
	s.pix = nil
	for c := range s.lines {
		s.lines[c] = make([]float32, m.Wide)
	}
}

// Mode is what it sends, or nil.
func (s *Sender) Mode() *Mode { return s.mode }

// Next makes the next samples of the sound, each step seconds of it after the last.
// A step longer than the sample's own is the sound of a tape that runs fast.
func (s *Sender) Next(out []float32, step float64) {
	if s.mode == nil {
		clear(out)
		return
	}
	end := s.mode.Seconds()
	for i := range out {
		if s.pix == nil {
			s.pix = s.Take(s.mode.Wide, s.mode.High)
		}
		out[i] = 0
		if s.at < end {
			loud := min(s.at/fadeLong, (end-s.at)/fadeLong, 1)
			s.phase += s.frequency(s.at) * step
			s.phase -= math.Floor(s.phase)
			out[i] = float32(loud * math.Sin(2*math.Pi*s.phase))
		}
		if s.at += step; s.at >= end+pauseLong {
			s.at, s.row, s.pix = 0, -1, nil
		}
	}
}

// frequency is the tone at seconds t of the picture.
func (s *Sender) frequency(t float64) float64 {
	m := s.mode
	if t < headerLong {
		return headerTone(m, t)
	}
	if t -= headerLong + m.first; t < 0 {
		return toneSync
	}
	row := min(int(t/m.line), m.High/m.rows-1)
	t -= float64(row) * m.line
	if row != s.row {
		s.row = row
		s.lineRead()
	}
	for i := range m.scans {
		if c := &m.scans[i]; t >= c.from && t < c.from+c.long {
			channel := c.channel
			if m.halved && channel == channelRedLess && row%2 == 1 {
				channel = channelBlueLess
			}
			line := s.lines[channel]
			return float64(line[min(int((t-c.from)/c.long*float64(m.Wide)), m.Wide-1)])
		}
	}
	for i := range m.tones {
		if c := &m.tones[i]; t < c.from+c.long {
			if m.halved && row%2 == 1 && c.from > m.scans[0].from && c.frequency == toneBlack {
				return toneWhite
			}
			return c.frequency
		}
	}
	return toneBlack
}

// headerTone is the tone of the header of m at seconds t.
func headerTone(m *Mode, t float64) float64 {
	switch {
	case t < leaderLong:
		return toneLeader
	case t < leaderLong+breakLong:
		return toneSync
	case t < bitsFrom:
		return toneLeader
	}
	switch bit := int((t - bitsFrom) / bitLong); bit {
	case 0, 9:
		return toneSync
	default:
		if (m.parity()<<7|m.code)>>(bit-1)&1 == 1 {
			return toneOne
		}
		return toneZero
	}
}

// parity is the bit that makes the ones of code even.
func parity(code byte) byte {
	code &= 0x7f
	code ^= code >> 4
	code ^= code >> 2
	code ^= code >> 1
	return code & 1
}

// lineRead has the tones of the line row in lines.
func (s *Sender) lineRead() {
	m := s.mode
	at := func(x, y int) (r, g, b float64) {
		p := s.pix.Pix[s.pix.PixOffset(s.pix.Rect.Min.X+x, s.pix.Rect.Min.Y+min(y, m.High-1)):]
		return float64(p[0]), float64(p[1]), float64(p[2])
	}
	for x := range m.Wide {
		r, g, b := at(x, s.row*m.rows)
		switch m.coding {
		case codingGray:
			s.lines[channelLuma][x] = pitch(luma(r, g, b))
		case codingRGB:
			s.lines[channelRed][x], s.lines[channelGreen][x], s.lines[channelBlue][x] = pitch(r), pitch(g), pitch(b)
		case codingYUV:
			s.lines[channelLuma][x] = pitch(studioLuma(r, g, b))
			// Color is the mean of two rows where two share it.
			switch {
			case m.rows == 2:
				r2, g2, b2 := at(x, s.row*2+1)
				s.lines[channelLumaSecond][x] = pitch(studioLuma(r2, g2, b2))
				r, g, b = (r+r2)/2, (g+g2)/2, (b+b2)/2
			case m.halved:
				r2, g2, b2 := at(x, s.row^1)
				r, g, b = (r+r2)/2, (g+g2)/2, (b+b2)/2
			}
			red, blue := lessLuma(r, g, b)
			s.lines[channelRedLess][x], s.lines[channelBlueLess][x] = pitch(red), pitch(blue)
		}
	}
}

// pitch is the tone of a level from 0 to 255.
func pitch(level float64) float32 {
	return float32(toneBlack + min(max(level, 0), 255)*(toneWhite-toneBlack)/255)
}

// parity is the bit of the header after the code.
func (m *Mode) parity() byte {
	if m.odd {
		return parity(m.code) ^ 1
	}
	return parity(m.code)
}
