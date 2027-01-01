package attractor

import (
	"math"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Inside module and the band MODEL of the Video bay: a model of the rack drawn out
// of sight, which is the bay's picture as a station or a file is. It runs as a Grid
// cell's own model does (GridModel), with its knobs where the model has them at first.

// The module's controls.
const (
	InsideModel = "inside-model"
	InsideSize  = "inside-size"
	InsideFrame = "inside-frame"
	InsideX     = "inside-x"
	InsideY     = "inside-y"
	InsideZ     = "inside-z"
	InsideLayer = "inside-layer"
	InsidePosX  = "inside-pos-x"
	InsidePosY  = "inside-pos-y"
)

// The positions of its selectors that have a meaning in code.
const (
	InsideOff      = "off"
	insideByRack   = "rack"
	insidePictured = "picture"
)

// insidePlaceMost is as far as POS goes, in percent of half the picture's height.
const insidePlaceMost = 200

// The picture's size in pixels: about as high as the view is, so that a line a pixel
// wide in it is about that on the screen.
const (
	InsideWide = 1280
	InsideHigh = 960
)

// InsideLine is how many pixels a line is across in a picture high pixels high, to be
// line pixels across where the picture fills a view of viewHigh.
func InsideLine(line, high, viewHigh int) int {
	if viewHigh <= 0 {
		return max(line, 1)
	}
	return max(int(math.Round(float64(line)*float64(high)/float64(viewHigh))), 1)
}

var moduleInside = RackModule{
	Title: "Inside", Section: secInside, Page: "play", ID: "inside-module", Doc: "inside", Standard: true,
	Cells: []ControlDesc{
		{ID: InsideModel, Label: "model", IsSelect: true, SelectDef: InsideOff, PermaKey: "ivm", Options: insideOptions()},
		{ID: InsideSize, Label: "zoom", Min: 10, Max: 400, Step: 1, Def: 100, PermaKey: "ivs"},
		{ID: InsideFrame, Label: "frame", IsSelect: true, SelectDef: insideByRack, PermaKey: "ivf", Options: []ControlOption{
			{Value: insideByRack, Text: "rack"}, {Value: insidePictured, Text: "picture"},
		}},
		insideAngle(InsideX, "x", "ivx", "ivrx"),
		insideAngle(InsideY, "y", "ivy", "ivry"),
		insideAngle(InsideZ, "z", "ivz", "ivrz"),
		{ID: InsideLayer, Label: "layer", IsSelect: true, SelectDef: InsideLayerOuter, PermaKey: "ivh", Options: []ControlOption{
			{Value: InsideLayerOuter, Text: "1 outer"}, {Value: InsideLayerInner, Text: "2 inner"},
		}},
		{ID: InsidePosX, Label: "pos x", Min: -insidePlaceMost, Max: insidePlaceMost, Step: 1, Signed: true, PermaKey: "ivpx"},
		{ID: InsidePosY, Label: "pos y", Min: -insidePlaceMost, Max: insidePlaceMost, Step: 1, Signed: true, PermaKey: "ivpy"},
	},
}

// insideRouting are the module's knobs that a route of the Mod matrix can turn.
var insideRouting = func() EffectRoutes {
	out := EffectRoutes{Switch: "video-band", On: videodeck.BandModel}
	for _, k := range [][2]string{{InsideX, "in x"}, {InsideY, "in y"}, {InsideZ, "in z"}, {InsideSize, "in zoom"}, {InsidePosX, "in px"}, {InsidePosY, "in py"}} {
		d := moduleInside.control(k[0])
		out.Knobs = append(out.Knobs, modelKnob(k[0], k[1], float32(d.Def), float32(d.Min), float32(d.Max), float32(d.Step)))
	}
	return out
}()

// InsideControl reports whether id is one of the module's controls.
func InsideControl(id string) bool { return moduleInside.Has(id) }

// InsideStands reports whether model can be the picture: those that a Grid cell can
// have for its own and the flat analyzers (insidesheet.go), but not one that is drawn
// from that picture, nor Popcorn, which walks out of any frame.
func InsideStands(model string) bool {
	return insideSheeted(model) || GridModelStands(model) && !PictureClouded(model) && model != "popcorn" && model != modelVideoCube.Key
}

// InsideGroup is a category of the MODEL knob and those of its models that can be the
// picture.
type InsideGroup struct {
	Label  string
	Models []string
}

// InsideGroups are the categories that have any, in the MODEL knob's order.
var InsideGroups = func() (out []InsideGroup) {
	for _, g := range modeGroups {
		var models []string
		for _, key := range g.Keys {
			if InsideStands(key) {
				models = append(models, key)
			}
		}
		if len(models) > 0 {
			out = append(out, InsideGroup{g.Label, models})
		}
	}
	return out
}()

// InsideModels are the models of the category label, or of all with "".
func InsideModels(label string) (out []string) {
	for _, g := range InsideGroups {
		if label == "" || g.Label == label {
			out = append(out, g.Models...)
		}
	}
	return out
}

// insideDoc is the manual's entry of model. Sprott's flows, all but the first, share one.
func insideDoc(model string) string {
	if letter, one := strings.CutPrefix(model, "sprott"); one && len(letter) == 1 && letter != "a" {
		return "model.sprott"
	}
	return "model." + model
}

func insideOptions() []ControlOption {
	out := []ControlOption{{Value: InsideOff, Text: "off"}}
	for _, key := range InsideModels("") {
		out = append(out, ControlOption{Value: key, Text: modeLabel(key), Doc: insideDoc(key)})
	}
	return out
}

// InsideKnob is where knob id of the model stands: where the model has it at first.
func InsideKnob(model string) func(id string) float64 {
	knobs := ModelOf(model).Knobs
	return func(id string) float64 {
		for i := range knobs {
			if knobs[i].ID == id {
				return float64(knobs[i].Def)
			}
		}
		return 0
	}
}

// InsideKnobsShared reports whether model has the rack's own settings of it inside too:
// the spectrogram, whose knobs are at hand under every model.
func InsideKnobsShared(model string) bool { return model == modelSpectrogram.Key }

// InsideColors are the positions of SRC and MAP that model opens with.
func InsideColors(model string) (src, colors int) {
	c := ModelColorsNow(model, true)
	src, _ = strconv.Atoi(c.Src)    //nolint:errcheck // a position's number
	colors, _ = strconv.Atoi(c.Map) //nolint:errcheck // a position's number
	return src, colors
}

// Turn is a rotation, by rows: of a place in a model, how far across, up and toward the
// viewer it is.
type Turn [3][3]float64

// turnIdentity is none.
var turnIdentity = Turn{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}

// After is the turn that does first and then t.
func (t Turn) After(first Turn) (out Turn) {
	for i := range 3 {
		for j := range 3 {
			for k := range 3 {
				out[i][j] += t[i][k] * first[k][j]
			}
		}
	}
	return out
}

// Back undoes t.
func (t Turn) Back() (out Turn) {
	for i := range 3 {
		for j := range 3 {
			out[i][j] = t[j][i]
		}
	}
	return out
}

// Of is place p turned.
func (t Turn) Of(p [3]float64) (out [3]float64) {
	for i := range 3 {
		out[i] = t[i][0]*p[0] + t[i][1]*p[1] + t[i][2]*p[2]
	}
	return out
}

// TurnOf is a turn about Z, then Y, then X, in radians, as the View module's is.
func TurnOf(angles [3]float64) Turn {
	sx, cx := math.Sincos(angles[0])
	sy, cy := math.Sincos(angles[1])
	sz, cz := math.Sincos(angles[2])
	about := func(a, b int, s, c float64) Turn {
		t := turnIdentity
		t[a][a], t[a][b], t[b][a], t[b][b] = c, -s, s, c
		return t
	}
	return about(1, 2, sx, cx).After(about(2, 0, sy, cy)).After(about(0, 1, sz, cz))
}

// InsideContains reports whether model shows the bay's picture on something that turns:
// the Video plane unless it fills the screen, the Video Cube, and the Rutt-Etra scanning it.
func InsideContains(model string, filled bool, knob func(id string) float64) bool {
	switch model {
	case modelVideo.Key:
		return !filled
	case modelVideoCube.Key:
		return true
	case modelRuttEtra.Key:
		return !RuttListens(knob)
	}
	return false
}

// InsideView is how the model inside is turned and how large it is.
type InsideView struct {
	Angles [3]float64 // X, Y and Z in degrees, from the pose it opens in
	Size   float64    // in percent
	Place  [2]float64 // right and up, in percent of half the picture's height
	// ByRack has it stand still in the rack while what shows the picture turns.
	ByRack bool
	// Knob is where the knobs of the model stand, or nil where it has them at first.
	Knob func(id string) float64
	// Pose is the one the angles are from in place of the model's own, or nil (InsidePose).
	Pose *Turn
}

// InsideViewOf is the view the module's knobs ask for.
func InsideViewOf(number func(id string) float64, frame string) InsideView {
	return InsideView{
		Angles: [3]float64{number(InsideX), number(InsideY), number(InsideZ)},
		Place:  [2]float64{number(InsidePosX), number(InsidePosY)},
		Size:   number(InsideSize), ByRack: frame != insidePictured,
	}
}

// Turn is how model is turned in the picture. outer is how the plane or the relief that
// shows the picture is turned in the rack, and the picture is then of the model as it
// stands there, seen square to that plane. A flat analyzer is a picture and no thing in
// the rack, and stands so whatever FRAME is on.
func (v InsideView) Turn(model string, outer Turn) Turn {
	t := v.own(model)
	if v.racked(model) {
		t = outer.Back().After(t)
	}
	return t
}

// racked reports whether model stands still in the rack.
func (v InsideView) racked(model string) bool { return v.ByRack && !insideSheeted(model) }

// own is how the knobs turn model, in the rack or in the picture.
func (v InsideView) own(model string) Turn {
	knob := v.Knob
	if knob == nil {
		knob = InsideKnob(model)
	}
	opens, _ := OpeningPose(model, GridModelFlat(model, knob))
	pose := TurnOf(opens)
	if v.Pose != nil {
		pose = *v.Pose
	}
	return TurnOf(v.radians()).After(pose)
}

func (v InsideView) radians() (out [3]float64) {
	for i, deg := range v.Angles {
		out[i] = deg * math.Pi / 180
	}
	return out
}

// Fit is model's fit at the view's size and place.
func (v InsideView) Fit(model string, fit GridModelFit) GridModelFit {
	k := 100 / max(v.Size, 1)
	fit.Reach *= k
	fit.Half[0] *= k
	fit.Half[1] *= k
	if v.Place == [2]float64{} {
		return fit
	}
	by := fit.Span(insideAspect) / 100
	for i, d := range v.own(model).Back().Of([3]float64{v.Place[0] * by, v.Place[1] * by, 0}) {
		fit.Mid[i] -= d
	}
	return fit
}

// InsideNoPicture is the picture of a model inside that would show one: none.
func InsideNoPicture() *videoin.Frame { return videoin.TestPicture(0, 160, 120, nil) }

// InsideListens reports whether model is drawn from the sound as the model inside, which
// then has to be listened for though the model on the screen is not.
func InsideListens(model string) bool {
	return ModelOf(model).Sound || GridModelHears(model) || model == OscilloscopeModel
}
