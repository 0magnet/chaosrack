package rackhost

import (
	"image"
	"slices"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The Rutt-Etra behind the model, natively (attractor/ruttbehind.go).

// ruttBehindStage is the place of its lines' colors among the cells'.
const ruttBehindStage = attractor.GridMax + 1

// ruttBehindNow reports whether BEHIND shows it behind the model that is on. Called with
// r.mu held.
func (r *Rack) ruttBehindNow() bool {
	return attractor.RuttBehindShown(r.value("bg-visual"), r.model()) && !fillsScene(r.model())
}

// ruttBehindColors are attractor.RuttBehindColors as the rack is set, within nil with it
// not behind the model. Called with r.mu held.
func (r *Rack) ruttBehindColors() (lines attractor.LayerPalette, within *attractor.LayerPalette) {
	if !r.ruttBehindNow() {
		return lines, nil
	}
	inside := ""
	if r.videoIn.inside.on {
		inside = r.videoIn.inside.model
	}
	return attractor.RuttBehindColors(r.backPalette(), inside, r.number)
}

// ruttBehindShown is the lines last drawn behind and their picture, given again while
// they are the same.
type ruttBehindShown struct {
	of     backdropOf
	thick  int
	points [][3]float64
	colors [][3]float32
	ages   []float32
	pic    *image.RGBA
}

// ruttBehind is the picture of the lines that of asks for. Called with r.mu held.
func (r *Rack) ruttBehind(of backdropOf) *image.RGBA {
	lines, _ := r.ruttBehindColors()
	g := lines.Gradient()
	setSource(&g, lines.Source)
	fig, _ := r.ruttColoredBy(ruttColors{src: lines.Source, gradient: func() rasterview.Gradient { return g }})
	if g.Source == rasterview.SourceCamera {
		if f := r.camFrame(); f != nil && f.H > 0 { // the sound's lines have the picture where they land on it
			g.Camera = f.RGBA()
		}
	}
	model := r.color.model
	r.color.model = "ruttetra"
	fig = r.audioColored(fig, &g, lines.Source, ruttBehindStage)
	r.color.model = model

	w, h := of.size.X, of.size.Y
	wide := float64(w) / float64(max(h, 1))
	v := attractor.RuttBehindViewOf(float64(r.cam.lines.Aspect), wide, r.number(attractor.RuttDisplace), attractor.RuttListens(r.number))
	size := attractor.RuttBehindEye / v.Dist
	for i, p := range fig.Points {
		for a := range p {
			fig.Points[i][a] = (p[a] - v.Mid[a]) * size
		}
	}
	was, thick := &r.behindLines, lineWidth(r.look().line, w)
	if was.pic != nil && g.Camera == nil && was.of == of && was.thick == thick && slices.Equal(was.points, fig.Points) &&
		slices.Equal(was.colors, fig.Colors) && slices.Equal(was.ages, fig.Ages) {
		return was.pic
	}
	*was = ruttBehindShown{of: of, thick: thick, points: fig.Points, colors: fig.Colors, ages: fig.Ages}
	was.pic = attractor.DrawFigure(fig, 0, len(fig.Points), attractor.DrawOptions{
		Width: w, Height: h, Gradient: g, Background: of.ground, Fit: fitAround([3]float64{}, 1),
		View: rasterview.View{
			AngleX: v.Pose[0], AngleY: v.Pose[1], AngleZ: v.Pose[2], PixelAspect: 1, LineWidth: thick,
			Lens: attractor.ViewTan, Scale: 1 / (attractor.ViewTan * attractor.RuttBehindEye * min(wide, 1)),
		},
	})
	return was.pic
}
