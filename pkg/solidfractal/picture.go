package solidfractal

import (
	"image"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// Sighting is what a Picture is of.
type Sighting struct {
	Shape Shape
	View  View
}

// Texel is a pixel as it is found, here or on a graphics card: its place along the
// colors, how bright it is, and how far under the ball's nearest point what is seen
// there lies, in two bytes, the larger first and both 0 where nothing is.
type Texel [4]uint8

// deep is how many heights are told apart.
const deep = 65534

// texelOf is a hit so high toward the eye.
func texelOf(place, lit, high float64) Texel {
	under := 1 + int(min(max((1-high)/2, 0), 1)*deep+0.5)
	return Texel{uint8(255*place + 0.5), uint8(255*lit + 0.5), uint8(under >> 8), uint8(under & 255)} //nolint:gosec // 0 to 1 all, and 65535 at the most
}

// high is how high what is seen lies toward the eye, if anything is.
func (t Texel) high() (high float64, seen bool) {
	under := int(t[2])<<8 | int(t[3])
	return 1 - 2*float64(under-1)/deep, under > 0
}

// Picture is a solid from one side, coarse at first and then finer.
type Picture struct {
	Of Sighting
	// Side is how many pixels there are across and up now, and Most in the end.
	Side, Most int
	Texels     []Texel // by rows from the top

	law  Law
	fine bool // this round has several lines of sight for a pixel
	done bool
	next int // the next pixel to find, along the rows
	left int
	out  int // how many are being found (Next) and not back yet (Put)

	begun  bool
	sketch bool         // one round is all there is of it
	spots  [][3]float32 // where what is seen is, where it was found here
	cloud  *cloud       // what it was put together of, and what was found since
	gaps   []int32      // the pixels that were only guessed (Turned)
	moved  bool         // it was made by a turn, and not looked at since
	again  int          // how many pixels turns have had found once more, one here and one there

	pic     *image.RGBA
	colors  [256][3]float32
	fresh   [2]int // the rows found since pic, from and to
	painted int
}

// Span is some of a Picture's pixels: Count from the one numbered From, along the
// rows, each by several lines of sight if Fine.
type Span struct {
	Side, From, Count int
	Fine              bool
}

// NewPicture is a picture with most pixels a side in the end, begun with first.
func NewPicture(of Sighting, most, first int) *Picture {
	p := &Picture{Of: of, Most: most, law: of.Shape.Law()}
	p.round(min(first, most), false)
	return p
}

// round has every pixel be found, side across and up. Until they are, each is what
// the nearest was in the last round.
func (p *Picture) round(side int, fine bool) {
	p.next, p.left, p.out, p.fine = 0, side*side, 0, fine
	if side == p.Side {
		return
	}
	texels := make([]Texel, side*side)
	var spots [][3]float32
	if p.spots != nil {
		spots = make([][3]float32, side*side)
	}
	if p.Side > 0 {
		for i := range texels {
			from := i/side*p.Side/side*p.Side + i%side*p.Side/side
			texels[i] = p.Texels[from]
			if spots != nil {
				spots[i] = p.spots[from]
			}
		}
	}
	p.Side, p.Texels, p.pic, p.spots = side, texels, nil, spots
	p.fresh = [2]int{0, side}
}

// Finished reports whether it is as fine as it gets.
func (p *Picture) Finished() bool { return p.done }

// Begun is whether there is a whole picture, however coarse.
func (p *Picture) Begun() bool { return p.begun }

// Waiting is how many pixels of this round are to be asked for yet.
func (p *Picture) Waiting() int { return p.left }

// Next is the next count pixels to find, or fewer where a round of them ends.
func (p *Picture) Next(count int) Span {
	s := Span{p.Side, p.next, min(count, p.left), p.fine}
	p.next += s.Count
	p.left -= s.Count
	p.out += s.Count
	return s
}

// Put has the pixels of s be what was found.
func (p *Picture) Put(s Span, found []Texel) {
	if s.Side != p.Side || s.Fine != p.fine || s.Count == 0 {
		return
	}
	p.cloud = nil // it shows more now than was carried here
	copy(p.Texels[s.From:s.From+s.Count], found)
	p.changed(s.From/p.Side, (s.From+s.Count-1)/p.Side+1)
	p.out -= s.Count
	if p.left > 0 || p.out > 0 {
		return
	}
	p.begun = true
	switch {
	case p.sketch:
		p.done = true
	case p.Side < p.Most:
		p.round(min(2*p.Side, p.Most), false)
	case !p.fine:
		p.round(p.Side, true)
	default:
		p.done = true
	}
}

// Again has s be asked for again, for one that will not come back.
func (p *Picture) Again(s Span) {
	if s.Side == p.Side && s.Fine == p.fine {
		p.round(p.Side, p.fine)
	}
}

func (p *Picture) changed(from, to int) {
	if p.fresh[0] >= p.fresh[1] {
		p.fresh = [2]int{from, to}
	}
	p.fresh = [2]int{min(p.fresh[0], from), max(p.fresh[1], to)}
}

// fineWays are where in a pixel its lines of sight go when there are several, in
// pixels from its middle.
var fineWays = [4][2]float64{{-0.375, -0.125}, {0.125, -0.375}, {0.375, 0.125}, {-0.125, 0.375}}

// find is pixel i, and where what is seen in it is.
func (p *Picture) find(i int, fine bool) (Texel, [3]float32) {
	k := 2 / float64(p.Side)
	x, y := (float64(i%p.Side)+0.5)*k-1, 1-(float64(i/p.Side)+0.5)*k
	near := 0.5 * k * p.Of.View.Half()
	if !fine {
		return p.sight(x, y, near)
	}
	var place, lit, hits float64
	var out Texel
	var spot [3]float32
	for _, w := range fineWays {
		t, at := p.sight(x+w[0]*k, y+w[1]*k, 0.7*near)
		if t[2]|t[3] == 0 {
			continue
		}
		if hits == 0 {
			out, spot = t, at
		}
		hits++
		place += float64(t[0])
		lit += float64(t[1])
	}
	if hits > 0 {
		out[0], out[1] = uint8(place/hits+0.5), uint8(lit/float64(len(fineWays))+0.5) // an edge is half as bright and not a stair
	}
	return out, spot
}

func (p *Picture) sight(x, y, near float64) (Texel, [3]float32) {
	from, way := p.Of.View.Sight(x, y)
	h := p.law.March(from, way, near)
	if !h.Found {
		return Texel{}, [3]float32{}
	}
	return texelOf(h.Place, h.Lit, dot(h.At, p.Of.View.Toward)), [3]float32{float32(h.At[0]), float32(h.At[1]), float32(h.At[2])}
}

// Work finds pixels for about as long as given, and until there is a whole picture.
func (p *Picture) Work(long time.Duration) {
	begin := time.Now()
	if p.spots == nil {
		p.spots = make([][3]float32, len(p.Texels))
	}
	these := make([]int32, 0, workMost)
	for !p.done {
		switch n := len(p.gaps); {
		case n > 0:
			from := max(n-workMost, 0)
			these = append(these[:0], p.gaps[from:]...)
			p.gaps = p.gaps[:from]
			p.mend(these)
		case p.moved:
			// It may be turned on and on: every pixel has its turn now and then.
			these = these[:0]
			for range workMost {
				p.again++
				these = append(these, int32(p.again*againStride%len(p.Texels))) //nolint:gosec // a side squared
			}
			p.mend(these)
		default:
			s := p.Next(workMost)
			found := make([]Texel, s.Count)
			spread(s.Count, func(k int) { found[k], p.spots[s.From+k] = p.find(s.From+k, s.Fine) })
			p.Put(s, found)
		}
		if p.begun && time.Since(begin) > long {
			break
		}
	}
	p.moved = false
}

// againStride is how far apart pixels are that are found once more.
const againStride = 39119

// mend finds the pixels these.
func (p *Picture) mend(these []int32) {
	spread(len(these), func(k int) {
		i := these[k]
		p.Texels[i], p.spots[i] = p.find(int(i), false)
	})
	if p.cloud != nil {
		for _, i := range these {
			p.cloud.add(p.spots[i], p.Texels[i])
		}
	}
	p.changed(0, p.Side)
}

// workMost is how many pixels are found between two looks at the clock.
const workMost = 128

// spread does work for 0 to n on all the machine's cores.
func spread(n int, work func(i int)) {
	workers := min(runtime.GOMAXPROCS(0), n)
	if workers <= 1 {
		for i := range n {
			work(i)
		}
		return
	}
	var all sync.WaitGroup
	for w := range workers {
		all.Go(func() {
			for i := w; i < n; i += workers {
				work(i)
			}
		})
	}
	all.Wait()
}

func under(t Texel) int { return int(t[2])<<8 | int(t[3]) }

const (
	// guessBehind is how far behind those beside it, of deep, a place is that is
	// seen through a gap between them.
	guessBehind = deep / 14
	// guessBeside is how many of the eight beside a pixel make one of it.
	guessBeside = 3
)

// guess fills the gaps a turn has left, and notes them. was is the picture before.
func (p *Picture) guess(was *Picture) {
	side := p.Side
	texels := slices.Clone(p.Texels)
	guessed, empty := make([][]int32, side), make([][]int32, side)
	spread(side-2, func(line int) {
		row := line + 1
		for col := 1; col < side-1; col++ {
			i := row*side + col
			own := under(texels[i])
			nearer, best := 0, 1<<16
			from := i
			for _, k := range [8]int{i - side - 1, i - side, i - side + 1, i - 1, i + 1, i + side - 1, i + side, i + side + 1} {
				u := under(texels[k])
				if u == 0 || own != 0 && u > own-guessBehind {
					continue
				}
				nearer++
				if u < best {
					best, from = u, k
				}
			}
			switch {
			case nearer >= guessBeside && (own == 0 || nearer > 2*guessBeside-2):
				p.Texels[i], p.spots[i] = texels[from], notFound
				guessed[row] = append(guessed[row], int32(i)) //nolint:gosec // a side squared
			case own == 0 && (nearer > 0 || under(was.Texels[row*was.Side/side*was.Side+col*was.Side/side]) != 0):
				empty[row] = append(empty[row], int32(i)) //nolint:gosec // a side squared
			}
		}
	})
	// The empty ones are the last and so found first, and either are in an order that
	// has them all over the picture, however few there is time for.
	for _, some := range [2][][]int32{guessed, empty} {
		gaps := slices.Concat(some...)
		for i := range gaps {
			k := (i*gapStride + 7) % len(gaps)
			gaps[i], gaps[k] = gaps[k], gaps[i]
		}
		p.gaps = append(p.gaps, gaps...)
	}
}

// gapStride is how far apart gaps are that are found one after another.
const gapStride = 7919

// shine is how bright a place is from which on it turns white.
const shine = 0.86

// Paint is the picture in g's colors, clear where nothing is, and another number
// whenever it is another. It is painted over the last one with again set, where
// nobody is still reading that.
func (p *Picture) Paint(g rasterview.Gradient, again bool) (*image.RGBA, int) {
	var colors [256][3]float32
	for i := range colors {
		t := float32(i) / 255
		colors[i] = g.ColorAt(t, t, t, [3]float32{}, [3]float32{1, 1, 1}, t)
		for k, c := range colors[i] {
			colors[i][k] = 255 * min(max(c, 0), 1)
		}
	}
	if p.pic == nil {
		p.pic = image.NewRGBA(image.Rect(0, 0, p.Side, p.Side))
		p.fresh = [2]int{0, p.Side}
	}
	if colors != p.colors {
		p.colors, p.fresh = colors, [2]int{0, p.Side}
	}
	if p.fresh[0] >= p.fresh[1] {
		return p.pic, p.painted
	}
	if !again && p.painted > 0 {
		p.pic = &image.RGBA{Pix: slices.Clone(p.pic.Pix), Stride: p.pic.Stride, Rect: p.pic.Rect}
	}
	from, to := p.fresh[0]*p.Side, p.fresh[1]*p.Side
	p.fresh = [2]int{}
	p.painted++
	var lights, whites [256]float32
	for i := range lights {
		lit := float32(i) / 255
		white := max(lit-shine, 0) / (1 - shine)
		white *= 0.6 * white
		lights[i], whites[i] = min(lit/shine, 1)*(1-white), 255*white
	}
	pix := p.pic.Pix[4*from : 4*to]
	for i, t := range p.Texels[from:to] {
		o := pix[4*i : 4*i+4 : 4*i+4]
		if t[2]|t[3] == 0 {
			o[0], o[1], o[2], o[3] = 0, 0, 0, 0
			continue
		}
		c, light, white := &colors[t[0]], lights[t[1]], whites[t[1]]
		o[0], o[1], o[2], o[3] = uint8(c[0]*light+white), uint8(c[1]*light+white), uint8(c[2]*light+white), 255
	}
	return p.pic, p.painted
}

// Spot is the place that is seen at x, y of the sheet, if one is.
func (p *Picture) Spot(x, y float64) (at beampath.Point, seen bool) {
	col, row := int((x+1)/2*float64(p.Side)), int((1-y)/2*float64(p.Side))
	if !(x > -1 && x < 1 && y > -1 && y < 1) || col >= p.Side || row >= p.Side {
		return at, false
	}
	high, seen := p.Texels[row*p.Side+col].high()
	if !seen {
		return at, false
	}
	return p.Of.View.At(x, y, high), true
}
