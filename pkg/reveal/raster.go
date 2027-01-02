package reveal

import (
	"image"
	"math"
	"runtime"
	"sync"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

// Raster does a Step without a GPU, in steps that Shaders has too.
type Raster struct {
	wide, high    int
	across, up    int
	columns, rows int // of the parts
	cell          int
	// open is what is lit, four to a pixel: the near half, the far half, how near, and how
	// much the wipe has come. cells is the same by cells, and now the frame's own.
	open, cells, now, spare []uint8
	paint                   []uint8
	// relief is how near the surface is by cells, its weight, and whether there is any.
	relief, spread [][3]float32
	kept           [KeptCount][]uint8
	keptAt         int // the newest
	keptCount      int
}

// parallel calls do for parts of n rows, side by side.
func parallel(n int, do func(from, to int)) {
	parts := min(runtime.GOMAXPROCS(0), 8, n)
	if parts <= 1 {
		do(0, n)
		return
	}
	var all sync.WaitGroup
	for i := range parts {
		all.Go(func() { do(i*n/parts, (i+1)*n/parts) })
	}
	all.Wait()
}

func (r *Raster) fit(wide, high int) (anew bool) {
	if r.wide == wide && r.high == high {
		return false
	}
	*r = Raster{wide: wide, high: high, cell: Cell(high)}
	r.across, r.up = Cells(wide, high)
	r.open = make([]uint8, 4*wide*high)
	for _, c := range []*[]uint8{&r.cells, &r.now, &r.spare} {
		*c = make([]uint8, 4*r.across*r.up)
	}
	return true
}

// tile is a part of the frame with the whole picture on it, and where it has which pixel.
type tile struct {
	at            image.Rectangle
	first, second places
	keptX, keptY  []int
}

type places struct {
	of   *videoin.Frame
	x, y []int
}

func (p *places) color(x, y int) []uint8 { return p.of.Pix[4*(p.y[y]*p.of.W+p.x[x]):][:4] }

func placesOf(f *videoin.Frame, wide, high int) places {
	if f == nil || f.W <= 0 || f.H <= 0 {
		return places{}
	}
	sx, sy := videoin.CoverScale(float32(f.W)/float32(f.H), float32(wide)/float32(high))
	return places{f, PlacesOf(wide, f.W, sx, nil), PlacesOf(high, f.H, sy, nil)}
}

// Draw has out, which has what is behind, show st's effect of the pictures first and second.
// mask has the lines now: red or green where they are, and blue how near (linedraw's
// MaskSource). Each of parts, the whole frame or not, has the whole picture.
func (r *Raster) Draw(out, mask *image.RGBA, parts []image.Rectangle, first, second *videoin.Frame, st Step) {
	if first == nil || first.W <= 0 || first.H <= 0 {
		return
	}
	if second == nil {
		second = first
	}
	wide, high := mask.Rect.Dx(), mask.Rect.Dy()
	if r.fit(wide, high) {
		st.Clear = true
	}
	tiles := make([]tile, len(parts))
	r.columns = 0
	for i, at := range parts {
		t := tile{at: at, first: placesOf(first, at.Dx(), at.Dy()), second: placesOf(second, at.Dx(), at.Dy())}
		if st.Effect == Depth {
			sx, sy := videoin.CoverScale(float32(first.W)/float32(first.H), float32(at.Dx())/float32(at.Dy()))
			t.keptX, t.keptY = PlacesOf(at.Dx(), KeptWide, sx, nil), PlacesOf(at.Dy(), KeptHigh, sy, nil)
		}
		tiles[i] = t
		if at.Min.Y == parts[0].Min.Y {
			r.columns++
		}
	}
	r.rows = len(parts) / max(r.columns, 1)
	if !st.Resting {
		if st.Clear {
			clear(r.open)
			clear(r.cells)
			clear(r.paint)
			r.keptCount = 0
		}
		r.linesOpen(mask, tiles, &st)
		if st.Coarse() {
			r.cellsOpen(&st)
		}
		switch st.Effect {
		case Glass:
			r.reliefMake()
		case Depth:
			if st.Keep {
				r.keep(first)
			}
		case Brush:
			if r.paint == nil {
				r.paint = make([]uint8, 4*wide*high)
			}
		}
	}
	for i := range tiles {
		t := &tiles[i]
		parallel(t.at.Dy(), func(from, to int) {
			for y := from; y < to; y++ {
				r.row(out.Pix[out.PixOffset(out.Rect.Min.X+t.at.Min.X, out.Rect.Min.Y+t.at.Min.Y+y):], t, y, &st)
			}
		})
	}
}

// luma is how bright c is, from 0 to 255.
func luma(c []uint8) float64 {
	return 0.299*float64(c[0]) + 0.587*float64(c[1]) + 0.114*float64(c[2])
}

// gate is how much of light comes through where the picture is c.
func (s *Step) gate(light uint8, c []uint8) uint8 {
	if s.Gate < 0 || light == 0 {
		return light
	}
	return uint8(float64(light) * smooth(s.Gate-0.04, s.Gate+0.04, luma(c)/255))
}

func smooth(from, to, v float64) float64 {
	v = min(max((v-from)/(to-from), 0), 1)
	return v * v * (3 - 2*v)
}

// opens takes the mask's m into o, which fade has gone of.
func (s *Step) opens(o []uint8, light, near uint8) {
	half := 0
	if float64(near) < 255*s.Cut {
		half = 1
	}
	o[half], o[2] = max(o[half], light), near
}

func (s *Step) fades(o []uint8) {
	o[0], o[1] = uint8(max(int(o[0])-s.Fade, 0)), uint8(max(int(o[1])-s.Fade, 0)) //nolint:gosec // a byte less
}

func (s *Step) rises(o []uint8) {
	if o[0]|o[1] == 0 {
		o[3] = 0
	} else {
		o[3] = uint8(min(int(o[3])+s.Rise, lit)) //nolint:gosec // held to one
	}
}

// maskAt is the light of a pixel of the mask, and how near it is.
func maskAt(m []uint8) (light, near uint8) {
	light = max(m[0], m[1])
	if light == 0 || light == lit {
		return light, m[2]
	}
	return light, uint8(min(int(m[2])*lit/int(light), lit)) //nolint:gosec // held to one
}

// linesOpen opens the lines themselves.
func (r *Raster) linesOpen(mask *image.RGBA, tiles []tile, st *Step) {
	for i := range tiles {
		t := &tiles[i]
		parallel(t.at.Dy(), func(from, to int) {
			for y := from; y < to; y++ {
				at := 4 * ((t.at.Min.Y+y)*r.wide + t.at.Min.X)
				open, m := r.open[at:], mask.Pix[mask.PixOffset(mask.Rect.Min.X+t.at.Min.X, mask.Rect.Min.Y+t.at.Min.Y+y):]
				for x := range t.at.Dx() {
					o := open[4*x:][:4]
					st.fades(o)
					if light, near := maskAt(m[4*x:][:4]); light != 0 {
						if st.Gate >= 0 {
							light = st.gate(light, t.first.color(x, y))
						}
						if light != 0 {
							st.opens(o, light, near)
						}
					}
					st.rises(o)
				}
			}
		})
	}
}

// cellsOpen opens what is beside them.
func (r *Raster) cellsOpen(st *Step) {
	for i := 0; i < len(r.cells); i += 4 {
		st.fades(r.cells[i:][:4])
		if r.cells[i]|r.cells[i+1] == 0 {
			r.cells[i+2] = 0
		}
	}
	grow := func(by int) {
		if by > 0 {
			copy(r.spare, r.cells)
			r.grow(r.spare, r.cells, min(by, GrowMost))
		}
	}
	grow(st.Grow) // what was open first, as the shaders do
	if st.Gathers() {
		clear(r.now)
		parallel(r.up, func(top, bottom int) {
			for y := top * r.cell; y < min(bottom*r.cell, r.high); y++ {
				open, cells := r.open[4*y*r.wide:], r.now[4*(y/r.cell)*r.across:]
				for x := range r.wide {
					if o := open[4*x:][:4]; o[0]|o[1] != 0 {
						brighter(cells[4*(x/r.cell):][:4], o)
					}
				}
			}
		})
		r.grow(r.now, r.cells, st.Width)
	}
	for left := min(st.Grow, 8*GrowMost) - GrowMost; left > 0; left -= GrowMost {
		grow(left)
	}
	for i := 0; i < len(r.cells); i += 4 {
		if st.Full {
			r.cells[i] = lit
		}
		st.rises(r.cells[i:][:4])
	}
}

func brighter(c, o []uint8) { c[0], c[1], c[2] = max(c[0], o[0]), max(c[1], o[1]), max(c[2], o[2]) }

// grow lights to round every cell of from, as far as by, and leaves what is brighter.
func (r *Raster) grow(from, to []uint8, by int) {
	parallel(r.up, func(top, bottom int) {
		for y := max(top-by, 0); y < min(bottom+by, r.up); y++ {
			row := from[4*y*r.across:][:4*r.across]
			for x := range r.across {
				c := row[4*x:][:4]
				if c[0]|c[1] == 0 {
					continue
				}
				for v := max(y-by, top); v <= min(y+by, bottom-1); v++ {
					side := int(math.Sqrt(float64(by*by-(v-y)*(v-y)) + 0.5))
					left := max(x-side, 0)
					cells := to[4*(v*r.across+left):][:4*(min(x+side, r.across-1)-left+1)]
					for i := 0; i < len(cells); i += 4 {
						brighter(cells[i:][:4], c)
					}
				}
			}
		}
	})
}

// cellsAt is what is open of the cells round pixel x, y, as light between them.
func (r *Raster) cellsAt(x, y int) (out [4]uint8) {
	u := max((float32(x)+0.5)/float32(r.cell)-0.5, 0)
	v := max((float32(y)+0.5)/float32(r.cell)-0.5, 0)
	left, top := min(int(u), r.across-1), min(int(v), r.up-1)
	right, bottom := min(left+1, r.across-1), min(top+1, r.up-1)
	a, b := r.cells[4*(top*r.across+left):][:4], r.cells[4*(top*r.across+right):][:4]
	c, d := r.cells[4*(bottom*r.across+left):][:4], r.cells[4*(bottom*r.across+right):][:4]
	if a[0]|a[1]|b[0]|b[1]|c[0]|c[1]|d[0]|d[1] == 0 {
		return out
	}
	u, v = u-float32(left), v-float32(top)
	for i := range out {
		over, under := float32(a[i])*(1-u)+float32(b[i])*u, float32(c[i])*(1-u)+float32(d[i])*u
		out[i] = uint8(over*(1-v) + under*v + 0.5)
	}
	out[2] = max(a[2], b[2], c[2], d[2])
	return out
}

// keep keeps f, the oldest of the kept giving way.
func (r *Raster) keep(f *videoin.Frame) {
	r.keptAt = (r.keptAt + 1) % KeptCount
	r.keptCount = min(r.keptCount+1, KeptCount)
	to := r.kept[r.keptAt]
	if to == nil {
		to = make([]uint8, 4*KeptWide*KeptHigh)
		r.kept[r.keptAt] = to
	}
	for y := range KeptHigh {
		from := f.Pix[4*f.W*((2*y+1)*f.H/(2*KeptHigh)):]
		for x := range KeptWide {
			copy(to[4*(y*KeptWide+x):][:4], from[4*((2*x+1)*f.W/(2*KeptWide)):])
		}
	}
}

// older is the picture at x, y of t as it was age seconds ago.
func (r *Raster) older(t *tile, x, y int, age float64, st *Step) (out [3]float32) {
	color := func(k int) []uint8 {
		if k = min(k, r.keptCount-1); k < 0 {
			return t.first.color(x, y)
		}
		return r.kept[(r.keptAt-k+KeptCount)%KeptCount][4*(t.keptY[y]*KeptWide+t.keptX[x]):][:4]
	}
	k, part := KeptPlace(age, st.Since, st.Every, st.Blend)
	a, b := color(k), color(k+1)
	for i := range out {
		out[i] = float32(a[i])*float32(1-part) + float32(b[i])*float32(part)
	}
	return out
}

// KeptPlace is which of the kept is from age ago, the newest 0 and the live one -1, and how
// much of the one after it there is with it.
func KeptPlace(age, since, every, blend float64) (k int, part float64) {
	if every <= 0 {
		return -1, 0
	}
	switch {
	case age < since:
		k, part = -1, age/max(since, 1e-6)
	default:
		at := (age - since) / every
		k = int(at)
		part = at - float64(k)
	}
	return k, min(max((part-0.5)/max(blend, 0.02)+0.5, 0), 1)
}

const (
	reliefNear = 8.0 // how much more the nearer of two surfaces counts, in octaves
	reliefLens = 0.8 // the model is about this high, in the picture's height
	reliefMost = 0.5 // how far the glass has it from, in the same
)

const reliefReachMost = 16

// ReliefReach is how many cells the surface goes on between two lines.
func ReliefReach(up int) int { return min(max(up/16, 2), reliefReachMost) }

// reliefMake has the surface through the lines: near them it is where they are, and in the
// gaps between them, as far as ReliefReach.
func (r *Raster) reliefMake() {
	n := r.across * r.up
	if len(r.relief) != n {
		r.relief, r.spread = make([][3]float32, n), make([][3]float32, n)
	}
	for i := range n {
		c := r.cells[4*i:][:4]
		r.relief[i] = [3]float32{}
		if light := float32(max(c[0], c[1])) / lit; light > 0 {
			near := float64(c[2]) / lit
			w := light * float32(math.Exp2(reliefNear*(near-1)))
			r.relief[i] = [3]float32{w * float32(near), w, light}
		}
	}
	by := ReliefReach(r.up)
	weight := make([]float32, by+1)
	for i := range weight {
		weight[i] = float32(reliefWeight(i, by))
	}
	for pass := range 4 {
		step, size, parts := 1, r.across, r.columns
		if pass%2 == 1 {
			step, size, parts = r.across, r.up, r.rows
		}
		parallel(r.up, func(from, to int) {
			for y := from; y < to; y++ {
				for x := range r.across {
					at, place := y*r.across+x, x
					if pass%2 == 1 {
						place = y
					}
					low, high := partCells(place, size, parts)
					var out [3]float32
					for k := max(-by, low-place); k <= min(by, high-1-place); k++ {
						c, w := r.relief[at+k*step], weight[max(k, -k)]
						out[0], out[1] = out[0]+w*c[0], out[1]+w*c[1]
					}
					if out[2] = r.relief[at][2]; pass < 2 {
						out[2] = r.between(at, step, place-low, high-1-place, 2*by)
					}
					r.spread[at] = out
				}
			}
		})
		r.relief, r.spread = r.spread, r.relief
	}
}

// partCells are the cells from low to before high of the part that cell place is in, with
// size cells to all the parts.
func partCells(place, size, parts int) (low, high int) {
	part := place * parts / size
	return (part*size + parts - 1) / parts, ((part+1)*size + parts - 1) / parts
}

// between is the light of a cell, or of the lines that it is between if they are no more than
// gap cells apart, with back and on cells to either side.
func (r *Raster) between(at, step, back, on, gap int) float32 {
	var behind [2*reliefReachMost + 1]float32
	most := r.relief[at][2]
	for k := range gap + 1 {
		if k <= back {
			most = max(most, r.relief[at-k*step][2])
		}
		behind[k] = most //nolint:gosec // gap is twice ReliefReach at most
	}
	light := float32(0)
	most = r.relief[at][2]
	for k := range gap + 1 {
		if k <= on {
			most = max(most, r.relief[at+k*step][2])
		}
		light = max(light, min(most, behind[gap-k]))
	}
	return light
}

// reliefWeight is what a cell k away has of one, with reach by.
func reliefWeight(k, by int) float64 {
	d := 2 * float64(k) / float64(by)
	return math.Exp(-d * d / 2)
}

// bent is how far from x, y the glass has the picture from, in pixels, and its light there.
func (r *Raster) bent(x, y int, bend float64) (dx, dy int, light uint8) {
	cx, cy := x/r.cell, y/r.cell
	l := r.relief[cy*r.across+cx][2]
	if l <= 0 {
		return 0, 0, 0
	}
	// Between the cells, so that it does not go in steps.
	u, v := (float64(x)+0.5)/float64(r.cell)-0.5, (float64(y)+0.5)/float64(r.cell)-0.5
	slope := func(ax, ay float64) float64 {
		const over = 2
		return (r.nearAt(u+over*ax, v+over*ay) - r.nearAt(u-over*ax, v-over*ay)) / (2 * over) * reliefLens * float64(r.up)
	}
	sx, sy := slope(1, 0), slope(0, 1)
	k := bend * reliefMost * float64(r.high) / math.Sqrt(1+sx*sx+sy*sy)
	return int(math.Round(sx * k)), int(math.Round(sy * k)), uint8(l*lit + 0.5)
}

// nearAt is how near the surface is at cell u, v.
func (r *Raster) nearAt(u, v float64) float64 {
	u, v = min(max(u, 0), float64(r.across-1)), min(max(v, 0), float64(r.up-1))
	x, y := min(int(u), max(r.across-2, 0)), min(int(v), max(r.up-2, 0))
	u, v = u-float64(x), v-float64(y)
	sum, weight := 0.0, 0.0
	for i, w := range [4]float64{(1 - u) * (1 - v), u * (1 - v), (1 - u) * v, u * v} {
		c := r.relief[min(y+i/2, r.up-1)*r.across+min(x+i%2, r.across-1)]
		sum, weight = sum+w*float64(c[0]), weight+w*float64(c[1])
	}
	if weight < 1e-9 {
		return 0
	}
	return sum / weight
}

// row is row y of t.
func (r *Raster) row(out []uint8, t *tile, y int, st *Step) {
	coarse := st.Coarse() && !st.Resting
	for x := range t.at.Dx() {
		px := out[4*x:][:4]
		if st.Resting {
			copy(px[:3], t.first.color(x, y))
			px[3] = lit
			continue
		}
		fx, fy := t.at.Min.X+x, t.at.Min.Y+y
		o := [4]uint8(r.open[4*(fy*r.wide+fx):])
		if coarse {
			if c := r.cellsAt(fx, fy); c[0]|c[1] != 0 {
				if max(c[0], c[1]) > max(o[0], o[1]) {
					o[2] = c[2]
				}
				o[0], o[1], o[3] = max(o[0], c[0]), max(o[1], c[1]), max(o[3], c[3])
			}
		}
		switch st.Effect {
		case Iris:
			a, b, part := t.first.color(x, y), t.second.color(x, y), int(o[3])
			for i := range 3 {
				px[i] = uint8((int(a[i])*(lit-part) + int(b[i])*part) / lit) //nolint:gosec // a mean of bytes
			}
			px[3] = lit
			continue
		case Brush:
			r.painted(px, t, x, y, max(o[0], o[1]), st)
			continue
		}
		var front, back [3]float32
		of := func(c []uint8) [3]float32 { return [3]float32{float32(c[0]), float32(c[1]), float32(c[2])} }
		if st.Effect == Glass {
			dx, dy, light := r.bent(fx, fy, st.Bend)
			if light == 0 {
				continue
			}
			o[0], o[1] = light, 0
			front = of(t.first.color(min(max(x+dx, 0), t.at.Dx()-1), min(max(y+dy, 0), t.at.Dy()-1)))
			back = front
		} else if o[0]|o[1] == 0 {
			continue
		} else if st.Effect == Depth {
			front = r.older(t, x, y, (1-float64(o[2])/lit)*st.Every*(KeptCount-1), st)
			back = front
		} else {
			front = of(t.first.color(x, y))
			if back = front; st.Effect == Films {
				back = of(t.second.color(x, y))
			}
		}
		f, b := float32(o[0])/lit, float32(o[1])/lit
		b *= 1 - f
		for i := range 3 {
			c := back[i]
			if st.Negative {
				c = lit - c
			}
			px[i] = uint8(front[i]*f + c*b + float32(px[i])*(1-f-b) + 0.5)
		}
		px[3] = lit
	}
}

// painted has light of the brush at x, y of t be paint, and the paint there on px.
func (r *Raster) painted(px []uint8, t *tile, x, y int, light uint8, st *Step) {
	p := r.paint[4*((t.at.Min.Y+y)*r.wide+t.at.Min.X+x):][:4]
	if light > 0 {
		c, part := t.first.color(x, y), int(light)
		if p[3] == 0 {
			part = lit
		}
		for i := range 3 {
			p[i] = uint8((int(p[i])*(lit-part) + int(c[i])*part) / lit) //nolint:gosec // a mean of bytes
		}
	}
	if p[3] = max(uint8(max(int(p[3])-st.Dry, 0)), light); p[3] == 0 { //nolint:gosec // a byte less
		return
	}
	part := min(float32(p[3])/lit/float32(1-st.Hold), 1)
	for i := range 3 {
		px[i] = uint8(float32(p[i])*part + float32(px[i])*(1-part) + 0.5)
	}
	px[3] = lit
}

// Empty reports whether it holds nothing.
func (r *Raster) Empty() bool { return r.open == nil }
