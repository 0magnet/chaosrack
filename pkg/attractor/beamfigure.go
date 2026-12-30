package attractor

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// BeamFigure is a sound's figure drawn as the path of one beam, through the
// pipeline the flows have, or as a surface when its LOOK is solid.
type BeamFigure interface {
	SoundSurface
	// Beam puts the figure as it stands in path.
	Beam(path *beampath.Path)
	// Advance moves the figure on dt seconds.
	Advance(dt float64)
	// Press tells it which of the rack's keys are down, as MIDI keys, and
	// which have gone down since the last call, let go again or not.
	Press(held, struck []int)
	// SeenFrom tells it which side it is seen from, for what it writes.
	SeenFrom(v beampath.View)
	// beamed reports whether it is drawn by the beam now.
	beamed() bool
}

// beamLook is what a BeamFigure keeps for its LOOK.
type beamLook struct {
	solid bool
	path  beampath.Path
}

func (l *beamLook) beamed() bool { return !l.solid }

// next is f's path dt seconds after the last.
func (l *beamLook) next(f BeamFigure, dt float64) *beampath.Path {
	f.Advance(dt)
	f.Beam(&l.path)
	return &l.path
}

// figureNext is f as a Figure, dt seconds after the last.
func (l *beamLook) figureNext(f BeamFigure, dt float64) Figure {
	if l.solid {
		return surfaceFigure(f.SurfaceNext(dt), f.Reach())
	}
	return pathFigure(l.next(f, dt))
}

// SeenFrom does nothing for a figure that writes nothing.
func (*beamLook) SeenFrom(beampath.View) {}

// FigureSeenFrom tells f which side it is seen from, if it writes: across is
// where in the picture's own directions each of the model's axes goes, a row
// each for across, up and toward the viewer, and eye where the viewer is among them,
// or the middle for one very far off.
func FigureSeenFrom(f SoundFigure, rows [3][3]float64, eye [3]float64) {
	if b, ok := f.(BeamFigure); ok {
		b.SeenFrom(beampath.View{Across: rows[0], Up: rows[1], Toward: rows[2], Eye: eye})
	}
}

// pathFigure is a beam's path as a Figure.
func pathFigure(p *beampath.Path) Figure {
	n := p.Len()
	f := Figure{Kind: FigurePath, Points: make([][3]float64, n), Ages: make([]float32, n), Lights: append([]float32(nil), p.Lights...)}
	for i := range n {
		v := p.Vertices[4*i:]
		f.Points[i], f.Ages[i] = [3]float64{float64(v[0]), float64(v[1]), float64(v[2])}, v[3]
	}
	return f
}

// KeysPressed tells a sound's figure of the rack's keys, if it takes them.
func KeysPressed(f SoundFigure, held, struck []int) {
	if b, ok := f.(BeamFigure); ok {
		b.Press(held, struck)
	}
}

// FigureReadoutBlank is what a readout shows until there is something to say.
const FigureReadoutBlank = "--"

// ReadoutTexts is what the bands come to together.
func (b rubberBands) ReadoutTexts() []string {
	return []string{strconv.FormatFloat(b.Total(), 'f', 2, 64)}
}

// ReadoutTexts are the dots, the pairs one apart and the step.
func (u unitDistances) ReadoutTexts() []string {
	dots, pairs := u.Counts()
	return []string{strconv.Itoa(dots), strconv.Itoa(pairs), u.StepShown()}
}

// ReadoutTexts is how far apart the two are.
func (p *CoupledPair) ReadoutTexts() []string { return []string{coupledApartText(p.Apart())} }

// ReadoutTexts are the pieces, and how many of them fall on one of a shifted
// copy's.
func (c chairTiling) ReadoutTexts() []string {
	solids, repeating := c.Counts()
	fit := FigureReadoutBlank
	if c.Shifted() {
		fit = strconv.Itoa(100*repeating/solids) + "%"
	}
	return []string{strconv.Itoa(solids), fit}
}

// ReadoutTexts are the zeros passed and how near the path is to one.
func (z zetaPath) ReadoutTexts() []string {
	return []string{strconv.Itoa(z.Zeros()), strconv.FormatFloat(z.Nearest(), 'f', 2, 64)}
}

// ReadoutTexts is how many loops there are.
func (c coverLoops) ReadoutTexts() []string { return []string{strconv.Itoa(c.LoopCount())} }

// ReadoutTexts is how many pairs of rings are linked.
func (h hopfRings) ReadoutTexts() []string { return []string{strconv.Itoa(h.LinkCount())} }

// ReadoutTexts are the cells and how long the curve through them is.
func (h hilbertCurve) ReadoutTexts() []string {
	cells, long := h.Counts()
	return []string{strconv.Itoa(cells), strconv.FormatFloat(long, 'f', 1, 64)}
}

// ReadoutTexts is HOME.
func (b billiardBall) ReadoutTexts() []string { return billiardReadouts(b.Home()) }

// ReadoutTexts is HOME.
func (b billiardRoom) ReadoutTexts() []string { return billiardReadouts(b.Home()) }

// ReadoutTexts are the Elliptic Curve's: over a prime how many points there
// are and how many steps bring the point round, and over the real numbers how
// many degrees one step turns.
func (e ellipticAdder) ReadoutTexts() []string {
	points, order, turn, singular := e.Counts()
	switch {
	case singular:
		return []string{"sing", FigureReadoutBlank}
	case points == 0:
		return []string{"inf", strconv.FormatFloat(turn, 'f', 0, 64)}
	}
	return []string{strconv.Itoa(points), strconv.Itoa(order)}
}

// ReadoutTexts are how loud the flat chord gets and the one beside it, in
// their mean.
func (c flatChord) ReadoutTexts() []string {
	flat, beside := c.Peaks()
	out := []string{strconv.FormatFloat(flat, 'f', 2, 64), FigureReadoutBlank}
	if beside > 0 {
		out[1] = strconv.FormatFloat(beside, 'f', 2, 64)
	}
	return out
}

// billiardReadouts is HOME: after how many bounces the ball is back, if it is.
func billiardReadouts(home int) []string {
	if home > 0 {
		return []string{strconv.Itoa(home)}
	}
	return []string{FigureReadoutBlank}
}
