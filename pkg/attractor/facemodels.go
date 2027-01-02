package attractor

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// A model of its own on each face of the Video Solids, however many faces there are: the
// chaotic flows first, then the maps, and then what else draws a figure by itself.

// FaceModels are those, in that order.
var FaceModels = func() []string {
	var flows, maps, rest []string
	for _, g := range InsideGroups {
		for _, m := range g.Models {
			_, flow := dynamics.FlowFor4(m)
			switch {
			case dynamics.IsMap(m):
				maps = append(maps, m)
			case flow && GridPathed(m):
				flows = append(flows, m)
			case ModelOf(m).Lines != nil || ModelOf(m).Figure != nil:
				rest = append(rest, m)
			}
		}
	}
	return slices.Concat(flows, maps, rest)
}()

// faceModelPoints is how many points one is drawn with.
const faceModelPoints = 2400

// FaceFigure is a model's figure in a ball of 1 about the origin.
type FaceFigure struct {
	Kind   FigureKind
	Points [][3]float32 // for FigureLines both ends of each
	// Light is how bright it is drawn: the longer its line, the less.
	Light float64
}

// FaceFigureOf is model's, as its knobs open.
func FaceFigureOf(model string) (out FaceFigure) {
	var pts [][3]float64
	fit := GridPathFit{}
	switch {
	case dynamics.IsMap(model):
		out.Kind = FigurePoints
		m, _ := dynamics.MapFor(model)
		pts, fit = gridMapRun(model, m), GridPathAlone(GridPathBoxOf(model))
	case GridPathed(model):
		out.Kind = FigurePath
		box := GridPathBoxOf(model)
		fit = GridPathAlone(box)
		if pts = box.Way; pts == nil {
			o := dynamics.DefaultTrajectoryFor(model)
			o.Duration *= faceModelPoints / float64(o.MaxPoints)
			o.MaxPoints = faceModelPoints
			pts = dynamics.Trajectory(model, o)
		}
	default:
		g := NewGridModel(model)
		if g == nil {
			return out
		}
		fig := g.Next(&GridModelFrame{Cells: 1, Trail: faceModelPoints, Rate: 48000, Sweep: -1}, InsideKnob(model))
		out.Kind, pts = fig.Kind, fig.Points
		if fig.Kind == FigureLines {
			pts = nil
			for _, i := range fig.Edges {
				pts = append(pts, fig.Points[i])
			}
		}
		if f := g.Fit(); f.Reach > 0 {
			fit = GridPathFit{From: f.Mid, Scale: 1 / f.Reach}
		}
	}
	if len(pts) > faceModelPoints && out.Kind != FigureLines {
		pts = pts[len(pts)-faceModelPoints:]
	}
	for _, p := range pts {
		q := fit.Point(p)
		if math.IsNaN(q[0]+q[1]+q[2]) || vecLength(q) > gridPathStray {
			if out.Kind == FigurePoints {
				continue
			}
			q = [3]float64{}
		}
		out.Points = append(out.Points, [3]float32{float32(q[0]), float32(q[1]), float32(q[2])})
	}
	out.framed()
	return out
}

// faceFigureFill is the share of a figure's points that are to be on its face: a few far
// ones would leave the rest small.
const faceFigureFill = 0.97

// framed has the figure face the eye with its broadest side, its own up still up, and
// fill a ball of 1 with nearly all of it.
func (f *FaceFigure) framed() {
	if len(f.Points) == 0 {
		return
	}
	turn := turnIdentity
	if f.Kind == FigurePath {
		turn = faceFigureTurn(f.Points)
	}
	at, far := make([][3]float64, len(f.Points)), make([]float64, len(f.Points))
	for i, p := range f.Points {
		at[i] = turn.Of([3]float64{float64(p[0]), float64(p[1]), float64(p[2])})
	}
	out := 0. // the share left out on either side
	if f.Kind == FigurePath {
		out = (1 - faceFigureFill) / 2
	}
	var mid [3]float64
	last := float64(len(at) - 1)
	for k := range 3 {
		for i, p := range at {
			far[i] = p[k]
		}
		slices.Sort(far)
		mid[k] = (far[int(last*out)] + far[int(last*(1-out))]) / 2
	}
	for i, p := range at {
		far[i] = gridPathApart(p, mid)
	}
	slices.Sort(far)
	reach := max(far[int(last*(1-2*out))], 1e-9)
	for i, p := range at {
		for k := range 3 {
			f.Points[i][k] = float32((p[k] - mid[k]) / reach)
		}
	}
	long := 0.
	for i := 1; i < len(f.Points); i++ {
		if a, b := f.Points[i-1], f.Points[i]; f.Kind == FigurePath || i%2 == 1 {
			long += math.Hypot(math.Hypot(float64(a[0]-b[0]), float64(a[1]-b[1])), float64(a[2]-b[2]))
		}
	}
	if f.Light = 0.6; f.Kind != FigurePoints {
		f.Light = min(max(130/max(long, 1), 0.3), 1)
	}
}

// faceFigureTurn has the direction that pts are thinnest in be the eye's.
func faceFigureTurn(pts [][3]float32) Turn {
	var mean [3]float64
	for _, p := range pts {
		for k := range 3 {
			mean[k] += float64(p[k]) / float64(len(pts))
		}
	}
	var wide [3][3]float64
	total := 1e-12
	for _, p := range pts {
		for a := range 3 {
			for b := range 3 {
				wide[a][b] += (float64(p[a]) - mean[a]) * (float64(p[b]) - mean[b]) / float64(len(pts))
			}
			total += (float64(p[a]) - mean[a]) * (float64(p[a]) - mean[a]) / float64(len(pts))
		}
	}
	// What the spread leaves of the total grows fastest along the thinnest direction.
	thin := [3]float64{0.3, 0.5, 0.8}
	for range 200 {
		var next [3]float64
		for a := range 3 {
			next[a] = total*thin[a] - vecDot(wide[a], thin)
		}
		thin = vecScaled(next, 1/max(vecLength(next), 1e-12))
	}
	up := [3]float64{0, 0, 1}
	if math.Abs(thin[2]) > 0.8 {
		up = [3]float64{0, 1, 0}
	}
	d := vecDot(up, thin)
	for k := range 3 {
		up[k] -= d * thin[k]
	}
	up = vecScaled(up, 1/vecLength(up))
	return Turn{vecCross(up, thin), up, thin}
}
