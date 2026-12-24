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
// each for across, up and toward the viewer.
func FigureSeenFrom(f SoundFigure, rows [3][3]float64) {
	if b, ok := f.(BeamFigure); ok {
		b.SeenFrom(beampath.View{Across: rows[0], Up: rows[1], Toward: rows[2]})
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

// FigureReadouts are the readouts of model key's figure, by their labels: what
// it counts, beside the picture and not in it.
func FigureReadouts(key string) []string {
	switch key {
	case "bands":
		return []string{"cost"}
	case "unitdist":
		return []string{"pts", "pair", "step"}
	case modelCoupledPair.Key:
		return []string{"apart"}
	case "chair":
		return []string{"pcs", "fit"}
	case "zeta":
		return []string{"zero", "gap"}
	case "elliptic":
		return []string{"pts", "turn"}
	case "billiard", "billiard3":
		return []string{"home"}
	case "flatchord":
		return []string{"peak", "side"}
	case "dcover":
		return []string{"loops"}
	case "mandelbrot":
		return []string{"loop", "out"}
	case "hopf":
		return []string{"links"}
	case "hilbert":
		return []string{"cells", "long"}
	}
	return nil
}

// FigureReadoutBlank is what a readout shows until there is something to say.
const FigureReadoutBlank = "--"

// FigureReadoutTexts are what f's readouts say now, in FigureReadouts' order.
func FigureReadoutTexts(f SoundFigure) []string {
	switch f := f.(type) {
	case rubberBands:
		return []string{strconv.FormatFloat(f.Total(), 'f', 2, 64)}
	case unitDistances:
		dots, pairs := f.Counts()
		return []string{strconv.Itoa(dots), strconv.Itoa(pairs), f.StepShown()}
	case *CoupledPair:
		return []string{coupledApartText(f.Apart())}
	case chairTiling:
		solids, repeating := f.Counts()
		fit := FigureReadoutBlank
		if f.Shifted() {
			fit = strconv.Itoa(100*repeating/solids) + "%"
		}
		return []string{strconv.Itoa(solids), fit}
	case zetaPath:
		return []string{strconv.Itoa(f.Zeros()), strconv.FormatFloat(f.Nearest(), 'f', 2, 64)}
	case ellipticAdder:
		return ellipticReadouts(f)
	case flatChord:
		return flatChordReadouts(f)
	case coverLoops:
		return []string{strconv.Itoa(f.LoopCount())}
	case mandelbrotOrbit:
		return mandelbrotReadouts(f)
	case hopfRings:
		return []string{strconv.Itoa(f.LinkCount())}
	case hilbertCurve:
		cells, long := f.Counts()
		return []string{strconv.Itoa(cells), strconv.FormatFloat(long, 'f', 1, 64)}
	case billiardBall:
		return billiardReadouts(f.Home())
	case billiardRoom:
		return billiardReadouts(f.Home())
	}
	return nil
}

// ellipticReadouts are the Elliptic Curve's: over a prime how many points there
// are and how many steps bring the point round, and over the real numbers how
// many degrees one step turns.
func ellipticReadouts(e ellipticAdder) []string {
	points, order, turn, singular := e.Counts()
	switch {
	case singular:
		return []string{"sing", FigureReadoutBlank}
	case points == 0:
		return []string{"inf", strconv.FormatFloat(turn, 'f', 0, 64)}
	}
	return []string{strconv.Itoa(points), strconv.Itoa(order)}
}

// flatChordReadouts are how loud the flat chord gets and the one beside it, in
// their mean.
func flatChordReadouts(c flatChord) []string {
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
