package videoin

import (
	"encoding/binary"
	"math"
	"slices"
)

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
	n := r.LineCount()
	c := n * 2
	if h > 0 {
		c = int(math.Round(float64(n) * float64(w) / float64(h) * 1.5))
	}
	return min(max(c, 16), ruttEtraColumnsMax)
}

// lift is brightness l after Contrast.
func (r *RuttEtra) lift(l float32) float32 {
	contrast := r.Contrast
	if contrast <= 0 {
		contrast = 1
	}
	return min(max((l-0.5)*contrast+0.5, 0), 1)
}

// LineCount is Lines within its limits.
func (r RuttEtra) LineCount() int { return min(max(r.Lines, RuttEtraLinesMin), RuttEtraLinesMax) }

// begin empties dst for a picture aspect wide.
func (l *RuttEtraLines) begin(aspect float32) {
	l.Vertices, l.Indices, l.Colors, l.Ages, l.Hues = l.Vertices[:0], l.Indices[:0], l.Colors[:0], nil, nil
	l.Places, l.Aspect = l.Places[:0], aspect
}

// room makes room for n more points.
func (l *RuttEtraLines) room(n int, placed bool) {
	l.Vertices, l.Indices, l.Colors = slices.Grow(l.Vertices, 3*n), slices.Grow(l.Indices, 2*n), slices.Grow(l.Colors, n)
	if placed {
		l.Places = slices.Grow(l.Places, n)
	}
}

// put adds a point u across and y up that stands height out, joined to the last where
// that is beside it.
func (l *RuttEtraLines) put(u, y, height, displace float32, color [3]float32, joined bool) {
	n := len(l.Vertices) / 3
	l.Vertices = append(l.Vertices, (2*u-1)*l.Aspect, y, (height-0.5)*displace)
	l.Colors = append(l.Colors, color)
	if joined {
		l.Indices = append(l.Indices, uint16(n-1), uint16(n)) //nolint:gosec // at most RuttEtraLinesMax*ruttEtraColumnsMax points
	}
}

// raised is how far a point as bright as l after Contrast stands out, at u and v.
func (r *RuttEtra) raised(dst *RuttEtraLines, u, v, l float32) float32 {
	if r.Rise == nil {
		return l
	}
	height, place := r.Rise(RuttEtraPoint{U: u, V: v, Bright: l})
	if r.Placed {
		dst.Places = append(dst.Places, place)
	}
	return height
}

// scanShare is what the pixels of one point's share of the picture add up to.
type scanShare struct{ squares, red, green, blue uint32 }

// scanStep has a scan look at every pixel, or every second or fourth of a row where a
// point's share is this many across for each. Which they are goes by the row (scanFrom),
// so that no line is missed.
func scanStep(across, points int) int {
	const enough = 2.5
	step := 1
	for step < len(scanFrom) && float64(across) >= 2*enough*float64(step*points) {
		step *= 2
	}
	return step
}

var scanFrom = [4]int{0, 2, 1, 3}

// Scan scans f into dst, reusing its slices, and returns it. A point is as bright as all
// of its share of the picture is, across and down, by the root of the mean square. One
// pixel for each has thin lines and noise come and go, and a mean flattens thin lines.
func (r RuttEtra) Scan(f *Frame, dst *RuttEtraLines) *RuttEtraLines {
	if dst == nil {
		dst = &RuttEtraLines{}
	}
	if f == nil || f.W == 0 || f.H == 0 {
		dst.begin(0)
		return dst
	}
	dst.begin(float32(f.W) / float32(f.H))
	lines, cols := r.LineCount(), r.Columns(f.W, f.H)
	dst.room(lines*cols, r.Placed)
	step := scanStep(f.W, cols)
	var shares [ruttEtraColumnsMax]scanShare
	var ends [ruttEtraColumnsMax]int
	for ci := range cols {
		_, ends[ci] = shareOf(ci, cols, f.W/step)
	}
	for li := range lines {
		clear(shares[:cols])
		top, foot := shareOf(li, lines, f.H)
		for y := top; y < foot; y++ {
			f.sharesAdd(shares[:cols], ends[:cols], y, step)
		}
		v, joined := (float32(li)+0.5)/float32(lines), false
		for ci := range cols {
			l, color := float32(0), [3]float32{}
			if s := &shares[ci]; s.squares > 0 {
				from, to := shareOf(ci, cols, f.W/step)
				n := float32((foot - top) * (to - from))
				root := float32(math.Sqrt(float64(float32(s.squares) / n)))
				l = root / 255
				// Of the brighter pixels most, and as bright in all as the point is.
				by := 1 / (n * root * 255)
				color = [3]float32{float32(s.red) * by, float32(s.green) * by, float32(s.blue) * by}
			}
			lit := r.lift(l)
			if lit < r.Threshold {
				joined = false
				continue
			}
			u := float32(ci) / float32(cols-1)
			dst.put(u, 1-2*v, r.raised(dst, u, v, lit), r.Displace, color, joined)
			joined = true
		}
	}
	return dst
}

// shareOf is which of wide pixels are point i's of n.
func shareOf(i, n, wide int) (from, to int) {
	from = i * wide / n
	return from, max((i+1)*wide/n, from+1)
}

// sharesAdd adds every step-th pixel of row y to the share of the row it is in, which are
// up to ends of them.
func (f *Frame) sharesAdd(shares []scanShare, ends []int, y, step int) {
	const rgb = 0xffffff
	row := f.Pix[4*y*f.W : 4*(y+1)*f.W]
	x, first := 0, scanFrom[y%4]%step
	for i, end := range ends {
		s := shares[i]
		if len(ends)*step > f.W {
			x = min(x, end-1) // fewer pixels than points, which share them
		}
		for ; x < end; x++ {
			at := 4 * (x*step + first)
			pix := binary.LittleEndian.Uint32(row[at : at+4])
			if pix&rgb == 0 {
				continue
			}
			red, green, blue := pix&255, pix>>8&255, pix>>16&255
			l := (77*red + 150*green + 29*blue + 128) >> 8 // Rec. 601
			s.squares += l * l
			s.red += red * l
			s.green += green * l
			s.blue += blue * l
		}
		shares[i] = s
	}
}

// RuttEtraLevels is a picture that is levels and no pixels, for ScanLevels: Lines lines
// of a level at each place of Across, 0 to 1 over the picture.
type RuttEtraLevels struct {
	Lines  int
	Levels []uint8 // line by line from the top
	// Across may begin before the picture's left edge and end before its right one. The
	// lines are cut at the one and go on to the other as they were last.
	Across []float32
	Aspect float32
	Colors *[256][4]uint8 // of each level
	// Deep has the lines stand out from the middle, and none go below it.
	Deep bool
}

// scanLevel is what one level is on the lines: as bright as lit after Contrast, or
// blanked.
type scanLevel struct {
	bright, height float32
	lit            bool
	color          [3]float32
}

// levelsOf is that of each of l's.
func (r *RuttEtra) levelsOf(l *RuttEtraLevels) (out [256]scanLevel) {
	for i := range out {
		c, s := &l.Colors[i], &out[i]
		s.bright = r.lift(float32(i) / 255)
		s.lit, s.height = s.bright >= r.Threshold, s.bright
		if l.Deep {
			contrast := r.Contrast
			if contrast <= 0 {
				contrast = 1
			}
			s.height = min(0.5+0.5*contrast*float32(i)/255, 1)
		}
		s.color = [3]float32{float32(c[0]) / 255, float32(c[1]) / 255, float32(c[2]) / 255}
	}
	return out
}

// ScanLevels is Scan of l, whose Lines are the scan's. A Rise has no say in a Deep one.
func (r RuttEtra) ScanLevels(l *RuttEtraLevels, dst *RuttEtraLines) *RuttEtraLines {
	if dst == nil {
		dst = &RuttEtraLines{}
	}
	if l.Deep {
		r.Rise = nil
	}
	dst.begin(l.Aspect)
	dst.room(l.Lines*(len(l.Across)+1), r.Placed)
	of, first := r.levelsOf(l), 0 // the first that is not before the left edge
	for first < len(l.Across) && l.Across[first] < 0 {
		first++
	}
	for li := range l.Lines {
		row, v, joined := l.Levels[li*len(l.Across):][:len(l.Across)], (float32(li)+0.5)/float32(l.Lines), false
		if first > 0 && first < len(row) && l.Across[first] > 0 {
			joined = r.edgePut(dst, l, first, v, &of[row[first-1]], &of[row[first]])
		}
		for i := first; i < len(row); i++ {
			s := &of[row[i]]
			if !s.lit {
				joined = false
				continue
			}
			height := s.height
			if r.Rise != nil {
				height = r.raised(dst, l.Across[i], v, s.bright)
			}
			dst.put(l.Across[i], 1-2*v, height, r.Displace, s.color, joined)
			joined = true
		}
		if n := len(row); joined && l.Across[n-1] < 1 {
			s := &of[row[n-1]]
			height := s.height
			if r.Rise != nil {
				height = r.raised(dst, 1, v, s.bright)
			}
			dst.put(1, 1-2*v, height, r.Displace, s.color, true)
		}
	}
	return dst
}

// edgePut puts the point where the left edge cuts the line from a, which is before it, to
// b at place i, and reports whether both are lit.
func (r *RuttEtra) edgePut(dst *RuttEtraLines, l *RuttEtraLevels, i int, v float32, a, b *scanLevel) bool {
	if !a.lit || !b.lit {
		return false
	}
	by := -l.Across[i-1] / (l.Across[i] - l.Across[i-1])
	mid := func(from, to float32) float32 { return from + (to-from)*by }
	height := mid(a.height, b.height)
	if r.Rise != nil {
		height = r.raised(dst, 0, v, mid(a.bright, b.bright))
	}
	var color [3]float32
	for k := range color {
		color[k] = mid(a.color[k], b.color[k])
	}
	dst.put(0, 1-2*v, height, r.Displace, color, false)
	return true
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
