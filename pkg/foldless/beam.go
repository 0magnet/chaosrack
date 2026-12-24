package foldless

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

const (
	// Extent is half the side of the picture.
	Extent = 3.0
	// SheetsMax is the most of a Grid's Sheets.
	SheetsMax = 3
	// WideMin is the least of a Grid's Wide.
	WideMin = 0.1
	// WideMax is the most of it. The marked points are at 0 and at 1 to each side.
	WideMax = 1.06
)

// Grid is a grid of straight lines and what the map makes of it, at a panel's
// knobs.
type Grid struct {
	Listener *harmony.Listener
	Bend     float64 // 0 the plain grid, 1 the bent one
	Sheets   int
	Wide     float64 // how far the grid goes to each side, to WideMax

	heard float64
}

// NewGrid is a Grid that has heard nothing.
func NewGrid() *Grid {
	return &Grid{Listener: harmony.NewListener(), Bend: 1, Sheets: 1, Wide: 1.05}
}

// Hear takes the next samples of the signal, rate a second.
func (g *Grid) Hear(x []float32, rate int) { g.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (g *Grid) Press(held, struck []int) { g.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (g *Grid) Reach() float64 { return Extent }

// Advance moves the notes' light on dt seconds.
func (g *Grid) Advance(dt float64) {
	if dt <= 0 {
		return
	}
	g.Listener.Advance(min(dt, 0.25))
	g.heard = 0
	for _, l := range g.Listener.Level {
		g.heard = max(g.heard, l)
	}
}

// slanted is a place of the drawn grid as the map takes it. The grid's own
// directions are across, up and through, and are set so that the three points
// lie on its middle line. It is undone by straightened, both are polynomials,
// and neither changes a volume, so the drawn map is one that never folds too.
func slanted(g Point) Point {
	x := g[0]
	return Point{x, g[2] - 1.5*x, g[1] - 0.25 + 6.75*x*x}
}

func straightened(p Point) Point {
	x := p[0]
	return Point{x, p[2] + 0.25 - 6.75*x*x, p[1] + 1.5*x}
}

// How far the drawn grid goes up and through to each side.
const (
	gridUp      = 1.0
	gridThrough = 0.3
)

// plain is where a place of the grid is in the picture before it is bent, and
// bent is after: the map's three parts, turned and scaled to the picture's
// directions.
func plain(g Point) Point {
	return Point{g[0] * 2.5, g[1] * 1.25, g[2] * 4}
}

func bent(g Point) Point {
	f := MapAt(slanted(g))
	return Point{f[1] * 0.68, (f[0] - 0.5) * 1.4, -f[2] * 0.8}
}

// place is where a place of the grid is in the picture now.
func (g *Grid) place(at Point) Point {
	t := min(max(g.Bend, 0), 1)
	a, b := plain(at), bent(at)
	for k := range a {
		a[k] += t * (b[k] - a[k])
	}
	return a
}

// The grid: how many squares across and up, and the pieces a line across and
// one up are drawn in.
const (
	squaresAcross = 20
	squaresUp     = 6
	piecesAcross  = 160
	piecesUp      = 24
)

// The colors and the lights.
const (
	middleHue   = 0.5
	markHue     = 0.92
	restLight   = 0.95
	underNote   = 0.35
	middleLight = 1.7
	noteLight   = 1.9
)

// sheetAt is how far through sheet i of n is.
func sheetAt(i, n int) float64 {
	if n < 2 {
		return 0
	}
	return gridThrough * (2*float64(i)/float64(n-1) - 1)
}

// Beam puts the grid now in path.
func (g *Grid) Beam(path *beampath.Path) {
	path.Reset()
	sheets := min(max(g.Sheets, 1), SheetsMax)
	wide := min(max(g.Wide, WideMin), WideMax)
	rest := restLight + (underNote-restLight)*g.heard
	rest /= 1 + 0.25*float64(sheets-1)
	row := 0
	for i := range sheets {
		through := sheetAt(i, sheets)
		for j := range squaresUp + 1 {
			up := gridUp * (2*float64(j)/squaresUp - 1)
			hue := 0.05 + 0.35*float64(j)/squaresUp
			light := rest + noteLight*g.lit(row)
			g.line(path, Point{-wide, up, through}, Point{wide, up, through}, piecesAcross, hue, light)
			row++
		}
		for j := range squaresAcross + 1 {
			across := wide * (2*float64(j)/squaresAcross - 1)
			up := gridUp
			if j%2 == 1 { // up one and down the next
				up = -up
			}
			g.line(path, Point{across, -up, through}, Point{across, up, through}, piecesUp, 0.62+0.18*float64(j)/squaresAcross, 0.75*rest+0.8*noteLight*g.litUp(j))
		}
	}
	if sheets > 1 {
		for j := 0; j <= squaresUp; j += squaresUp / 2 {
			for k := 0; k <= squaresAcross; k += 2 {
				up, across := gridUp*(2*float64(j)/squaresUp-1), wide*(2*float64(k)/squaresAcross-1)
				g.line(path, Point{across, up, -gridThrough}, Point{across, up, gridThrough}, piecesUp, 0.7, 0.6*rest)
			}
		}
	}
	// The line the three points lie on.
	g.line(path, Point{-wide}, Point{wide}, piecesAcross, middleHue, middleLight-0.8*g.heard)
	for _, p := range Together {
		if at := straightened(p); math.Abs(at[0]) <= wide+1e-9 {
			path.Rest(g.place(at), Extent*0.022, markHue, 2.4)
		}
	}
}

// lit is how lit line number row is by the notes, C the first.
func (g *Grid) lit(row int) float64 {
	rows := (squaresUp + 1) * min(max(g.Sheets, 1), SheetsMax)
	most := 0.0
	for c, l := range g.Listener.Level {
		if row%harmony.Classes == c || rows < harmony.Classes && c%rows == row {
			most = max(most, l)
		}
	}
	return most
}

// line draws the grid's line from a to b as it is bent now.
func (g *Grid) line(path *beampath.Path, a, b Point, pieces int, hue, light float64) {
	for i := range pieces + 1 {
		part := float64(i) / float64(pieces)
		var at Point
		for k := range at {
			at[k] = a[k] + part*(b[k]-a[k])
		}
		if i == 0 {
			path.Begin(g.place(at), hue, light)
			continue
		}
		path.To(g.place(at), hue, light)
	}
}

// litUp is how lit the line up number column is by the notes, each of which has
// one, from C at the left to B at the right.
func (g *Grid) litUp(column int) float64 {
	for c, l := range g.Listener.Level {
		if (2*c*squaresAcross+harmony.Classes-1)/(2*(harmony.Classes-1)) == column {
			return l
		}
	}
	return 0
}
