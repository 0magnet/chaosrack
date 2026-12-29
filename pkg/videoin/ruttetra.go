package videoin

import "math"

// The Rutt-Etra scan processor (Steve Rutt and Bill Etra, 1972) bent a
// raster's lines by the brightness of the video they carried. Here each
// scan line of a frame is a polyline in three dimensions, pushed toward
// the viewer by the brightness under it, so turning the model shows the
// picture as a relief.

// RuttEtra is how a frame is scanned.
type RuttEtra struct {
	// Lines is how many scan lines are drawn, top to bottom.
	Lines int
	// Displace is how far full brightness pushes a line, in the model's
	// units, where the picture is 2 high.
	Displace float32
	// Threshold blanks a line where the brightness, after Contrast, is
	// below it, as the scan processor's blanking did.
	Threshold float32
	// Contrast steepens the brightness about its middle before it
	// displaces: 1 leaves it.
	Contrast float32
	// Rise, where there is one, is how far a point stands out in place of its
	// brightness, 0 to 1, and the place on the ramp that colors it (Places).
	Rise func(RuttEtraPoint) (height, place float32)
	// Placed has Places be filled.
	Placed bool
}

// RuttEtraPoint is a point of a scan: how far it is across and down the picture, 0 to 1,
// how bright after Contrast, and the note of its line, for a sound's.
type RuttEtraPoint struct{ U, V, Bright, Hue float32 }

// RuttEtraLines is a frame scanned: the points of every line in the
// model's coordinates (x across, y up, z toward the viewer), the pairs of
// them joined, and each point's color in the picture.
type RuttEtraLines struct {
	Vertices []float32
	Indices  []uint16
	Colors   [][3]float32
	// Ages is each point's place in time, the newest line 0 and the oldest
	// 1, for lines that are moments of a sound (pkg/soundraster); else nil.
	Ages []float32
	// Hues is the note of each, C at 0 and round to C at 1, with Ages.
	Hues []float32
	// Places is each point's place on the color ramp, with a Rise that is Placed.
	Places []float32
	// Aspect is the picture's width over its height: x runs from -Aspect
	// to Aspect and y from -1 to 1.
	Aspect float32
}

// The limits a scan keeps to, so its points fit 16 bit indices.
const (
	RuttEtraLinesMin   = 4
	RuttEtraLinesMax   = 240
	ruttEtraColumnsMax = 256
)

// Columns is how many points a line of a w by h picture is sampled at.
func (r RuttEtra) Columns(w, h int) int {
	n := min(max(r.Lines, RuttEtraLinesMin), RuttEtraLinesMax)
	c := n * 2
	if h > 0 {
		c = int(math.Round(float64(n) * float64(w) / float64(h) * 1.5))
	}
	return min(max(c, 16), ruttEtraColumnsMax)
}

// Scan scans f into dst, reusing its slices, and returns it.
func (r RuttEtra) Scan(f *Frame, dst *RuttEtraLines) *RuttEtraLines {
	if dst == nil {
		dst = &RuttEtraLines{}
	}
	dst.Vertices, dst.Indices, dst.Colors, dst.Ages, dst.Hues = dst.Vertices[:0], dst.Indices[:0], dst.Colors[:0], nil, nil
	dst.Places = dst.Places[:0]
	if f == nil || f.W == 0 || f.H == 0 {
		return dst
	}
	lines := min(max(r.Lines, RuttEtraLinesMin), RuttEtraLinesMax)
	cols := r.Columns(f.W, f.H)
	aspect := float32(f.W) / float32(f.H)
	dst.Aspect = aspect
	contrast := r.Contrast
	if contrast <= 0 {
		contrast = 1
	}
	for li := range lines {
		v := (float32(li) + 0.5) / float32(lines)
		y := 1 - 2*v
		joined := false
		for ci := range cols {
			u := float32(ci) / float32(cols-1)
			c := f.At(u, v)
			l := 0.299*c[0] + 0.587*c[1] + 0.114*c[2]
			l = min(max((l-0.5)*contrast+0.5, 0), 1)
			if l < r.Threshold {
				joined = false
				continue
			}
			n, height := len(dst.Vertices)/3, l
			if r.Rise != nil {
				var place float32
				height, place = r.Rise(RuttEtraPoint{U: u, V: v, Bright: l})
				if r.Placed {
					dst.Places = append(dst.Places, place)
				}
			}
			dst.Vertices = append(dst.Vertices, (2*u-1)*aspect, y, (height-0.5)*r.Displace)
			dst.Colors = append(dst.Colors, c)
			if joined {
				dst.Indices = append(dst.Indices, uint16(n-1), uint16(n)) //nolint:gosec // at most RuttEtraLinesMax*ruttEtraColumnsMax points
			}
			joined = true
		}
	}
	return dst
}

// TestPicture is a picture that moves, w by h at t seconds: color bars
// under a bright disc going round, for a scan with no camera to read.
func TestPicture(t float64, w, h int, dst *Frame) *Frame {
	if dst == nil || dst.W != w || dst.H != h {
		dst = &Frame{W: w, H: h, Pix: make([]byte, 4*w*h)}
	}
	bars := [][3]byte{{235, 235, 235}, {235, 235, 16}, {16, 235, 235}, {16, 235, 16}, {235, 16, 235}, {235, 16, 16}, {16, 16, 235}}
	cx := float64(w) * (0.5 + 0.3*math.Cos(t*0.9))
	cy := float64(h) * (0.5 + 0.3*math.Sin(t*1.3))
	rad := float64(h) * 0.18
	for y := range h {
		for x := range w {
			c := bars[x*len(bars)/w]
			shade := 0.35 + 0.65*float64(y)/float64(h)
			r, g, b := float64(c[0])*shade, float64(c[1])*shade, float64(c[2])*shade
			dx, dy := float64(x)-cx, float64(y)-cy
			if d := math.Sqrt(dx*dx + dy*dy); d < rad {
				k := 1 - d/rad
				r, g, b = r+(255-r)*k, g+(255-g)*k, b+(255-b)*k
			}
			o := 4 * (y*w + x)
			dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = byte(r), byte(g), byte(b), 255
		}
	}
	dst.Seq++
	return dst
}
