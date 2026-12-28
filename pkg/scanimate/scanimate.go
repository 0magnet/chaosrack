// Package scanimate bends the raster a picture is drawn with, as the Scanimate
// did (Lee Harrison III, Computer Image Corporation, US patent 3,700,792, filed
// in 1969). A camera's picture was drawn again on a tube whose deflection three
// oscillators bent, one across, one up and one that sized the picture, each
// locked to the line or to the field, and the raster could be cut into sections
// that were moved apart. With a sound in the place of the oscillators it is the
// Wobbulator of Nam June Paik and Shuya Abe (1972), a television set with more
// deflection coils round its neck, fed by audio amplifiers.
package scanimate

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

// Wave is what the oscillators make.
type Wave int

// The waves. With WaveSound the rack's sound bends the raster instead: the left
// channel across, the right one up and down, and both together its size.
const (
	WaveSine Wave = iota
	WaveTriangle
	WaveSquare
	WaveSound
)

// WaveNames are the waves in order.
var WaveNames = []string{"sine", "tri", "squar", "sound"}

// Oscillator is one of the three.
type Oscillator struct {
	Amount float64
	// Waves is how many waves there are down the field, or below 0 how many
	// along each line. At 0 it is the same everywhere.
	Waves float64
}

// Tint is what a point's Key says.
type Tint int

const (
	// TintPicture has it be the picture's own color, as linedraw.OwnColorSource
	// takes it, at full light.
	TintPicture Tint = iota
	// TintBrightness has it be the beam's brightness, 0 to 1.
	TintBrightness
	// TintField has it be when the beam is there, 0 at the first line and 1 at the last.
	TintField
)

// The limits of a raster. The whole of it is one path of points that a 16 bit
// index can name.
const (
	LinesMin = 10
	LinesMax = 240
	// Columns is how many points a line has, besides the two where the beam is blanked.
	Columns     = 240
	SectionsMax = 5
	WavesMax    = 16
)

// SoundSeconds is how much sound one wave stands for with WaveSound: a field of
// American television, so a 60 Hz tone is one wave down the picture.
const SoundSeconds = 1.0 / 60

// soundGain has music, which is seldom at full scale, bend as far as an oscillator.
const soundGain = 2

// Settings are the machine's knobs.
type Settings struct {
	Lines            int
	Wave             Wave
	Across, Up, Size Oscillator
	// Dim is how far the size's oscillator darkens the beam, 0 to 1.
	Dim      float64
	Sections int
	// Phase turns all the oscillators, in waves.
	Phase float64
	// Still says that a frame is never changed once it is given to Scan.
	Still bool
}

// Sound is a stretch of the rack's sound, oldest first.
type Sound struct {
	Left, Right []float32
	Rate        int
}

// SoundNeed is how many samples at rate Scan reads with WaveSound.
func (s *Settings) SoundNeed(rate int) int {
	if s.Wave != WaveSound {
		return 0
	}
	waves := max(math.Abs(s.Across.Waves), math.Abs(s.Up.Waves), math.Abs(s.Size.Waves))
	return int((waves+2)*SoundSeconds*float64(rate)) + 2
}

// Raster is a picture drawn by one beam, line by line.
type Raster struct {
	// Vertices are x, y, z and Key of every point, and Lights how bright the
	// beam is there: 0 from the end of a line to the start of the next.
	Vertices []float32
	Lights   []float32

	across, up, size [Columns]float32 // along the line that is drawn
	// light is the picture at each point, columns where on its line that is, and
	// starts the first point of each line.
	light   []float32
	columns []int
	starts  []int
	seen    scanned
}

// scanned is what a raster was drawn from.
type scanned struct {
	f                  *videoin.Frame
	lines              int
	tint               Tint
	s                  Settings
	halfWide, halfHigh float64
}

// Scan draws f on a tube where it is halfWide by halfHigh either side of the middle.
func (r *Raster) Scan(f *videoin.Frame, s Settings, sound Sound, halfWide, halfHigh float64, tint Tint) {
	if f == nil || f.W == 0 || f.H == 0 {
		r.Vertices, r.Lights, r.seen = r.Vertices[:0], r.Lights[:0], scanned{}
		return
	}
	lines := min(max(s.Lines, LinesMin), LinesMax)
	now := scanned{f, lines, tint, s, halfWide, halfHigh}
	if s.Still && now == r.seen && s.Wave != WaveSound {
		return // a picture that stands is drawn once
	}
	if !s.Still || now.f != r.seen.f || lines != r.seen.lines || tint != r.seen.tint {
		r.look(f, lines, tint)
	}
	r.seen = now
	sections := min(max(s.Sections, 1), SectionsMax)
	section, middle := -1, 0.0
	var phase float64
	for li := range lines {
		v := (float64(li) + 0.5) / float64(lines)
		if now := int(v * float64(sections)); now != section {
			section = now
			phase = s.Phase + float64(section)/float64(sections)
			middle = halfHigh * (1 - 2*(float64(section)+0.5)/float64(sections))
			for ci := range Columns {
				along := float64(ci) / (Columns - 1)
				if s.Across.Waves < 0 {
					r.across[ci] = float32(halfHigh * s.Across.Amount * s.bend(s.Across, along, phase, sound.Left, nil, sound.Rate))
				}
				if s.Up.Waves < 0 {
					r.up[ci] = float32(halfHigh * s.Up.Amount * s.bend(s.Up, along, phase+0.25, sound.Right, nil, sound.Rate))
				}
				if s.Size.Waves < 0 {
					r.size[ci] = float32(s.bend(s.Size, along, phase, sound.Left, sound.Right, sound.Rate))
				}
			}
		}
		down := v*float64(sections) - float64(section)
		if s.Across.Waves >= 0 {
			fill(&r.across, halfHigh*s.Across.Amount*s.bend(s.Across, down, phase, sound.Left, nil, sound.Rate))
		}
		if s.Up.Waves >= 0 {
			fill(&r.up, halfHigh*s.Up.Amount*s.bend(s.Up, down, phase+0.25, sound.Right, nil, sound.Rate))
		}
		if s.Size.Waves >= 0 {
			fill(&r.size, s.bend(s.Size, down, phase, sound.Left, sound.Right, sound.Rate))
		}
		y, mid, amount, dim := float32(halfHigh*(1-2*v)-middle), float32(middle), float32(s.Size.Amount), float32(s.Dim/2)
		left, step := float32(-halfWide), float32(2*halfWide/(Columns-1))
		for at := r.starts[li]; at < r.starts[li+1]; at++ {
			ci := r.columns[at]
			size := r.size[ci]
			scale := 1 + amount*size
			p := r.Vertices[4*at : 4*at+4]
			p[0] = (left+step*float32(ci))*scale + r.across[ci]
			p[1] = mid + y*scale + r.up[ci]
			light := r.light[at] * (1 - dim*(1-size))
			r.Lights[at] = light
			if tint == TintBrightness {
				p[3] = light // the colorizer saw the tube
			}
		}
	}
}

// look reads the picture's light and color at the points of the raster. Of a dark
// stretch it keeps the two ends, where the beam is blanked.
func (r *Raster) look(f *videoin.Frame, lines int, tint Tint) {
	r.Vertices, r.light, r.columns, r.starts = r.Vertices[:0], r.light[:0], r.columns[:0], append(r.starts[:0], 0)
	put := func(ci int, key, light float32) {
		r.Vertices = append(r.Vertices, 0, 0, 0, key)
		r.light = append(r.light, light)
		r.columns = append(r.columns, ci)
	}
	for li := range lines {
		v := (float64(li) + 0.5) / float64(lines)
		row := f.Pix[4*f.W*min(int(v*float64(f.H)), f.H-1):]
		lit := false
		var before float32 // the key of the point before
		for ci := range Columns {
			at := 4 * min(ci*f.W/(Columns-1), f.W-1)
			key, light := pointTint(row[at], row[at+1], row[at+2], tint, float32(v))
			switch {
			case light > 0 && !lit && (len(r.columns) == r.starts[li] || r.columns[len(r.columns)-1] != ci-1):
				put(max(ci-1, 0), key, 0)
			case light == 0 && lit:
				put(ci, before, 0)
			}
			if lit = light > 0; lit {
				put(ci, key, light)
			}
			before = key
		}
		if lit {
			put(Columns-1, before, 0)
		}
		r.starts = append(r.starts, len(r.light))
	}
	if cap(r.Lights) < len(r.light) {
		r.Lights = make([]float32, len(r.light), cap(r.light))
	}
	r.Lights = r.Lights[:len(r.light)]
}

func fill(line *[Columns]float32, v float64) {
	for i := range line {
		line[i] = float32(v)
	}
}

// bend is o's signal at a place along its sweep, 0 to 1, from -1 to 1.
func (s *Settings) bend(o Oscillator, along, phase float64, one, other []float32, rate int) float64 {
	at := math.Abs(o.Waves)*along + phase
	switch s.Wave {
	case WaveTriangle:
		at -= math.Floor(at)
		switch {
		case at < 0.25:
			return 4 * at
		case at < 0.75:
			return 2 - 4*at
		}
		return 4*at - 4
	case WaveSquare:
		if at-math.Floor(at) < 0.5 {
			return 1
		}
		return -1
	case WaveSound:
		at -= math.Floor(phase) // PHASE is a delay of one wave at most
		v := soundAt(one, at*SoundSeconds*float64(rate))
		if other != nil {
			v = (v + soundAt(other, at*SoundSeconds*float64(rate))) / 2
		}
		return min(max(soundGain*v, -1), 1)
	}
	return math.Sin(2 * math.Pi * at)
}

// soundAt is x at a place between its samples, 0 where there are none.
func soundAt(x []float32, at float64) float64 {
	i := int(at)
	if i < 0 || i+1 >= len(x) {
		return 0
	}
	t := at - float64(i)
	return float64(x[i])*(1-t) + float64(x[i+1])*t
}

// pointTint is the Key of a point of the picture, and the beam's light there.
func pointTint(red, green, blue byte, tint Tint, field float32) (key, light float32) {
	if tint != TintPicture {
		light = float32(299*int(red)+587*int(green)+114*int(blue)) / 255000
		if tint == TintBrightness {
			return light, light
		}
		return field, light
	}
	most := int(max(red, green, blue))
	if most == 0 {
		return 0, 0
	}
	full := func(v byte) int { return (int(v)*255 + most/2) / most }
	return float32(full(red)<<16 | full(green)<<8 | full(blue)), float32(most) / 255
}

// Color is a Key of TintPicture as red, green and blue.
func Color(key float32) [3]float32 {
	n := int(key)
	return [3]float32{float32(n>>16) / 255, float32(n>>8&255) / 255, float32(n&255) / 255}
}

// Drift is how far RATE has carried the oscillators from their lock, in waves.
type Drift struct{ at float64 }

// lockSeconds is how long an oscillator takes to fall back into lock.
const lockSeconds = 0.25

// Step is the drift after seconds more at rate waves a second. At a rate of 0 the
// oscillators are locked, and it goes to the nearest whole wave, which is none.
func (d *Drift) Step(seconds, rate float64) float64 {
	d.at += seconds * rate
	d.at -= math.Round(d.at)
	if rate == 0 {
		if d.at *= math.Exp(-seconds / lockSeconds * 3); math.Abs(d.at) < 1e-3 {
			d.at = 0
		}
	}
	return d.at
}
