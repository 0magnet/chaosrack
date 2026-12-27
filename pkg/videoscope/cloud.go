package videoscope

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The scopes in three dimensions, for a model: points in the picture's own colors. Those
// that would lie on each other are one, a little brighter, so that no hole is burnt.

// Cloud is a picture as points in the model's coordinates, x across, y up and z
// toward the viewer.
type Cloud struct {
	Points []float32 // three numbers each
	Colors [][3]float32
	Lights []float32 // 0 to 1

	cells   []cell
	touched []int
	lights  [tones]float32 // the brightness of each weight, for whole
	whole   float64
	sheets  []sheet // of ShapeTime, the newest at next-1
	next    int
	waited  float64
}

// cell gathers the pixels that make one point.
type cell struct{ weight, red, green, blue uint32 }

func (c *cell) add(red, green, blue, weight uint32) {
	c.weight += weight
	c.red += red * weight
	c.green += green * weight
	c.blue += blue * weight
}

func (c *cell) color() [3]float32 {
	k := 1 / (255 * float32(c.weight))
	return [3]float32{float32(c.red) * k, float32(c.green) * k, float32(c.blue) * k}
}

const (
	// cloudSamples is the most pixels that a cloud is made of.
	cloudSamples = 1 << 14
	// pixelLight is how bright the point of a single pixel is.
	pixelLight = 0.4
	// cloudBits is how finely the color cloud keeps colors apart, in bits of each.
	cloudBits = 5
	// pixelWeight is what a pixel adds to a cell, for the beam on its way from one to
	// the next to add less.
	pixelWeight = 1 << 9
	// waySteps is the most places that are lit on that way.
	waySteps = 8
)

func (c *Cloud) empty() {
	c.Points, c.Colors, c.Lights, c.touched = c.Points[:0], c.Colors[:0], c.Lights[:0], c.touched[:0]
	if c.cells == nil {
		c.cells = make([]cell, 1<<(3*cloudBits))
	}
}

func (c *Cloud) put(x, y, z float32, color [3]float32, light float32) {
	c.Points = append(c.Points, x, y, z)
	c.Colors = append(c.Colors, color)
	c.Lights = append(c.Lights, light)
}

func (c *Cloud) cell(at int) *cell {
	one := &c.cells[at]
	if one.weight == 0 {
		c.touched = append(c.touched, at)
	}
	return one
}

// lightsFor has the brightness of every weight ready, where whole pixels at one place
// are full brightness: a pixel by itself is well seen, and many are not much more.
func (c *Cloud) lightsFor(whole float64) {
	if c.whole == whole {
		return
	}
	c.whole = whole
	for i := range c.lights {
		n := toneCount(i) / pixelWeight
		if n < 1 {
			c.lights[i] = float32(pixelLight * math.Sqrt(n))
			continue
		}
		c.lights[i] = float32(min(pixelLight+(1-pixelLight)*math.Log(n)/math.Log(max(whole, 2)), 1))
	}
}

// grid is how a picture is read at most most points, evenly and in its own shape.
func grid(f *videoin.Frame, most int) (across, down int) {
	if f == nil || f.W <= 0 || f.H <= 0 || len(f.Pix) < 4*f.W*f.H {
		return 0, 0
	}
	k := math.Sqrt(float64(most) / (float64(f.W) * float64(f.H)))
	if k >= 1 {
		return f.W, f.H
	}
	across = min(max(int(k*float64(f.W)), 1), most)
	return across, min(max(int(k*float64(f.H)), 1), most/across)
}

func pixel(f *videoin.Frame, i, across, j, down int) (r, g, b uint32) {
	at := 4 * ((2*j+1)*f.H/(2*down)*f.W + (2*i+1)*f.W/(2*across))
	p := f.Pix[at : at+3]
	return uint32(p[0]), uint32(p[1]), uint32(p[2])
}

// ReadColors makes c the picture's colors in space: from above the vectorscope, with black
// at the bottom. ways, 0 to 1, is how bright the beam is on its way from pixel to pixel.
func (c *Cloud) ReadColors(f *videoin.Frame, set Settings, ways float64) {
	c.empty()
	across, down := grid(f, cloudSamples)
	way := uint32(min(max(ways, 0), 1) * pixelWeight / 8)
	at := func(r, g, b uint32) int {
		const off = 8 - cloudBits
		return int(r>>off<<(2*cloudBits) | g>>off<<cloudBits | b>>off)
	}
	for j := range down {
		// The places on the way are others in each row, so that all of it is lit.
		phase := uint32(j) * 159 & 255 // the golden part of 256
		var r0, g0, b0 uint32
		for i := range across {
			r, g, b := pixel(f, i, across, j, down)
			c.cell(at(r, g, b)).add(r, g, b, pixelWeight)
			if i > 0 && way > 0 {
				most := max(apart(r, r0), apart(g, g0), apart(b, b0))
				if n := min(most>>(8-cloudBits), waySteps); n > 1 {
					for k := range n {
						t := (k<<8 + phase) / n
						rk, gk, bk := (r0*(256-t)+r*t)>>8, (g0*(256-t)+g*t)>>8, (b0*(256-t)+b*t)>>8
						c.cell(at(rk, gk, bk)).add(rk, gk, bk, max(way/n, 1))
					}
				}
			}
			r0, g0, b0 = r, g, b
		}
	}
	m, k := set.Matrix(), set.gain()
	c.lightsFor(float64(across * down))
	for _, at := range c.touched {
		one := &c.cells[at]
		color := one.color()
		x, y, z := m.space(float64(color[0]), float64(color[1]), float64(color[2]), k)
		c.put(x, y, z, color, c.lights[toneOf(one.weight)])
		*one = cell{}
	}
}

func apart(a, b uint32) uint32 { return max(a, b) - min(a, b) }

// space is where the color cloud has a color: the brightness is 2 high, U to the
// right and V away from the viewer, to the same scale.
func (m *Matrix) space(r, g, b, gain float64) (x, y, z float32) {
	l, u, v := m.YUV(r, g, b)
	return float32(2 * gain * u), float32(2*l - 1), float32(-2 * gain * v)
}

// ColorAt is the color that the color cloud has at a place, which a shader can work
// out as well as be told.
func (m *Matrix) ColorAt(x, y, z, gain float64) (r, g, b float64) {
	return m.RGB((y+1)/2, x/2/gain, -z/2/gain)
}

// Cage is the twelve edges of all the colors there are, six numbers each, in the space of
// ReadColors: at a gain of 1 no color leaves it.
func (m *Matrix) Cage(gain float64) []float32 {
	out := make([]float32, 0, 72)
	for from := range 8 {
		for bit := 1; bit < 8; bit <<= 1 {
			if from&bit != 0 {
				continue
			}
			for _, k := range [2]int{from, from | bit} {
				x, y, z := m.space(float64(k&1), float64(k>>1&1), float64(k>>2&1), gain)
				out = append(out, x, y, z)
			}
		}
	}
	return out
}

// WaveformHalfWide is the most of a waveform's half width, that of a picture 16 to 9.
const WaveformHalfWide = 16. / 9

// Shape is what the waveform has as its depth.
type Shape int

// The shapes, each the waveform from the front.
const (
	// ShapeLines has the picture's lines behind each other, the top one the
	// farthest: from above it is the picture itself.
	ShapeLines Shape = iota
	// ShapeParade has red in front, green and blue.
	ShapeParade
	// ShapeTime has the waveforms of the last seconds, the newest in front.
	ShapeTime
	ShapeCount
)

const (
	sheetWide, sheetHigh = 128, 64
	timeWide             = 96
	timeSheets           = 24
	// timeStep is the seconds from a sheet to the next.
	timeStep = 0.1
	// thinSheets is how many sheets go by for one point fewer to be left of each.
	thinSheets = 5
)

// sheet is the points of one waveform, without their depth.
type sheet struct {
	at     [][2]float32
	colors [][3]float32
	lights []float32
}

// ReadWaveform makes c the waveform of a picture as shape says, seconds after the
// last. It is 2 high, and as wide as the picture then is, up to WaveformHalfWide.
func (c *Cloud) ReadWaveform(f *videoin.Frame, set Settings, shape Shape, seconds float64) {
	c.empty()
	m := set.Matrix()
	switch shape {
	case ShapeParade:
		across, down := grid(f, cloudSamples/2)
		for channel := range 3 {
			c.sheet(f, m, channel+1, sheetWide, across, down, func(x, y float32, color [3]float32, light float32) {
				c.put(x, y, float32(1-channel)*0.8, color, light)
			})
		}
	case ShapeTime:
		c.time(f, m, seconds)
	default:
		across, down := grid(f, cloudSamples)
		wide := aspect(f)
		for j := range down {
			for i := range across {
				r, g, b := pixel(f, i, across, j, down)
				color := [3]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255}
				l := m.level(color[0], color[1], color[2], 0)
				c.put(wide*(float32(2*i+1)/float32(across)-1), 2*l-1, float32(2*j+1)/float32(down)-1, color, 1)
			}
		}
	}
}

// aspect is half the waveform's width, a unit for half its height.
func aspect(f *videoin.Frame) float32 {
	if f == nil || f.H <= 0 {
		return 1
	}
	return min(float32(f.W)/float32(f.H), WaveformHalfWide)
}

// time keeps a sheet each timeStep, and puts them all.
func (c *Cloud) time(f *videoin.Frame, m *Matrix, seconds float64) {
	if c.sheets == nil {
		c.sheets, c.waited = make([]sheet, timeSheets), timeStep
	}
	c.waited += min(max(seconds, 0), 1)
	if c.waited >= timeStep {
		c.waited = math.Mod(c.waited, timeStep)
		c.next = (c.next + 1) % timeSheets
	}
	s := &c.sheets[c.next]
	s.at, s.colors, s.lights = s.at[:0], s.colors[:0], s.lights[:0]
	across, down := grid(f, cloudSamples/4)
	c.sheet(f, m, 0, timeWide, across, down, func(x, y float32, color [3]float32, light float32) {
		s.at, s.colors, s.lights = append(s.at, [2]float32{x, y}), append(s.colors, color), append(s.lights, light)
	})
	for age := range timeSheets {
		s := &c.sheets[(c.next-age+timeSheets)%timeSheets]
		z := 1 - 2*float32(age)/(timeSheets-1)
		// An older one is dimmer, and has only each second point, then each third.
		fresh, every := 1-float32(age)/timeSheets, 1+age/thinSheets
		if age > 0 {
			fresh *= 0.7 * fresh
		}
		for i := age % every; i < len(s.at); i += every {
			c.put(s.at[i][0], s.at[i][1], z, s.colors[i], s.lights[i]*fresh)
		}
	}
}

// sheet gives put each point of one waveform, wide across, of the brightness at
// channel 0, or else of red, green or blue in that color.
func (c *Cloud) sheet(f *videoin.Frame, m *Matrix, channel, wide, across, down int, put func(x, y float32, color [3]float32, light float32)) {
	c.touched, wide = c.touched[:0], min(wide, max(across, 1))
	for j := range down {
		for i := range across {
			r, g, b := pixel(f, i, across, j, down)
			row := int(m.level(float32(r), float32(g), float32(b), channel) * (sheetHigh - 1) / 255)
			c.cell(row*wide+(2*i+1)*wide/(2*across)).add(r, g, b, pixelWeight)
		}
	}
	size := aspect(f)
	c.lightsFor(float64(across*down) / float64(wide))
	for _, at := range c.touched {
		one := &c.cells[at]
		color := one.color()
		y := 2*m.level(color[0], color[1], color[2], channel) - 1
		if channel > 0 {
			for i, v := range channelColors[channel-1] {
				color[i] = float32(v) / 255
			}
		}
		put(size*(2*(float32(at%wide)+0.5)/float32(wide)-1), y, color, c.lights[toneOf(one.weight)])
		*one = cell{}
	}
}

func (m *Matrix) level(r, g, b float32, channel int) float32 {
	switch channel {
	case 1:
		return r
	case 2:
		return g
	case 3:
		return b
	}
	return float32(m.red)*r + float32(m.green)*g + float32(m.blue)*b
}
