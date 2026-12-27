package attractor

import (
	"image/color"

	"github.com/0magnet/chaosrack/pkg/scope"
	"github.com/0magnet/chaosrack/pkg/testpattern"
	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoscope"
)

// The Video scopes: a waveform monitor and a vectorscope (pkg/videoscope) on the
// Video bay's picture, as the effects leave it, and that picture beside them. The last
// two knobs are the test patterns' (pkg/testpattern), which TUNE has on the band TEST.

// The module's screens.
const (
	VideoWaveformScreen = "vsc-wf-screen"
	VideoVectorScreen   = "vsc-vs-screen"
	VideoPictureScreen  = "vsc-picture"
)

// The module's controls.
const (
	videoScopeShow       = "vsc-wf-show"
	videoScopeWaveGain   = "vsc-wf-gain"
	videoScopePosition   = "vsc-wf-pos"
	videoScopeWaveBeam   = "vsc-wf-beam"
	videoScopeGain       = "vsc-vs-gain"
	videoScopeTurn       = "vsc-vs-turn"
	videoScopeVectorBeam = "vsc-vs-beam"
	videoScopeTint       = "vsc-vs-tint"
	videoScopeLine       = "vsc-line"
	videoScopeMatrix     = "vsc-matrix"
	VideoTestLevel       = "vsc-level"
	VideoTestRate        = "vsc-rate"
)

// The positions of its selectors that are not the first.
const (
	videoScopeParade  = "parade"
	videoScopeOverlay = "overlay"
	videoScopePicture = "picture"
	videoScopeHD      = "hd"
)

// videoScopeLines is how many lines LINE has: a television picture's.
const videoScopeLines = 480

// VideoScopeBeam is the color of the phosphor.
var VideoScopeBeam = [3]byte{120, 255, 160}

var moduleVideoScope = RackModule{
	Title: "Video scopes", Section: secVideo, Page: "play", ID: "vscope-module", Doc: "video-scopes", Standard: true,
	Screens: []ModuleScreen{{ID: VideoWaveformScreen}, {ID: VideoVectorScreen}, {ID: VideoPictureScreen}},
	Cells: []ControlDesc{
		{ID: videoScopeShow, Label: "show", IsSelect: true, SelectDef: "luma", PermaKey: "vws", Options: []ControlOption{
			{Value: "luma", Text: "luma"}, {Value: videoScopeParade, Text: "parade"}, {Value: videoScopeOverlay, Text: "overlay"},
		}},
		{ID: videoScopeWaveGain, Label: "gain", Min: 0.5, Max: videoscope.WaveGainMost, Step: 0.05, Def: 1, PermaKey: "vwg"},
		{ID: videoScopePosition, Label: "pos", Min: -1, Max: 1, Step: 0.01, Signed: true, PermaKey: "vwp"},
		{ID: videoScopeWaveBeam, Label: "beam", Max: 2, Step: 0.05, Def: 1, PermaKey: "vwb"},

		{ID: videoScopeGain, Label: "gain", Min: 0.5, Max: videoscope.GainMost, Step: 0.05, Def: 1, PermaKey: "vvg"},
		{ID: videoScopeTurn, Label: "turn", Min: -180, Max: 180, Step: 1, Signed: true, PermaKey: "vvt"},
		{ID: videoScopeVectorBeam, Label: "beam", Max: 2, Step: 0.05, Def: 1, PermaKey: "vvb"},
		{ID: videoScopeTint, Label: "tint", IsSelect: true, SelectDef: "green", PermaKey: "vvc", Options: []ControlOption{
			{Value: "green", Text: "green"}, {Value: videoScopePicture, Text: "picture"},
		}},

		{ID: videoScopeLine, Label: "line", Max: videoScopeLines, Step: 1, PermaKey: "vln", Words: []ControlOption{{Value: "0", Text: "all"}}},
		{ID: videoScopeMatrix, Label: "matrix", IsSelect: true, SelectDef: "sd", PermaKey: "vmx", Options: []ControlOption{
			{Value: "sd", Text: "sd"}, {Value: videoScopeHD, Text: "hd"},
		}},
		{ID: VideoTestLevel, Label: "level", Max: 100, Step: 1, Def: 100, PermaKey: "vlv"},
		{ID: VideoTestRate, Label: "rate", Min: -testpattern.RateMost, Max: testpattern.RateMost, Step: 0.01, Signed: true, PermaKey: "vrt"},
	},
}

// videoTestRouting are the test patterns' knobs that a route of the Mod matrix can turn.
var videoTestRouting = func() EffectRoutes {
	out := EffectRoutes{Switch: "video-band", On: videodeck.BandTest}
	for _, k := range [][2]string{{VideoTestLevel, "tst lvl"}, {VideoTestRate, "tst rate"}} {
		d := moduleVideoScope.control(k[0])
		out.Knobs = append(out.Knobs, modelKnob(k[0], k[1], float32(d.Def), float32(d.Min), float32(d.Max), float32(d.Step)))
	}
	return out
}()

// VideoScopeSettings is how the module's knobs stand: what the scopes read, and how the
// two are painted. LINE's number is of videoScopeLines, wherever the picture has more.
type VideoScopeSettings struct {
	videoscope.Settings
	Waveform, Vector videoscope.Look
}

// VideoScopeSettingsFrom are they as the rack has them, by a knob's number and a
// selector's position.
func VideoScopeSettingsFrom(number func(id string) float64, choice func(id string) string) (s VideoScopeSettings) {
	switch choice(videoScopeShow) {
	case videoScopeParade:
		s.Show = videoscope.ShowParade
	case videoScopeOverlay:
		s.Show = videoscope.ShowOverlay
	}
	s.WaveGain, s.WavePosition = number(videoScopeWaveGain), number(videoScopePosition)
	s.Gain, s.Turn = number(videoScopeGain), number(videoScopeTurn)
	s.Line, s.HD = int(number(videoScopeLine)), choice(videoScopeMatrix) == videoScopeHD
	s.Waveform = videoscope.Look{Beam: number(videoScopeWaveBeam), Color: VideoScopeBeam}
	s.Vector = videoscope.Look{Beam: number(videoScopeVectorBeam), Color: VideoScopeBeam, Tinted: choice(videoScopeTint) == videoScopePicture}
	return s
}

// Of is s for a picture high rows high.
func (s VideoScopeSettings) Of(high int) VideoScopeSettings {
	if s.Line > 0 {
		s.Line = 1 + (s.Line-1)*high/videoScopeLines
	}
	return s
}

// VideoScopeLineY is how far down a picture of high rows its line is, at its middle, as
// a part of the height.
func VideoScopeLineY(line, high int) float64 { return (float64(line) - 0.5) / float64(max(high, 1)) }

// VideoScopeFit is where a picture w by h stands in the middle of a screen, whole.
func VideoScopeFit(w, h int, wide, high float64) (x, y, dw, dh float64) {
	if w <= 0 || h <= 0 {
		return 0, 0, wide, high
	}
	k := min(wide/float64(w), high/float64(h))
	dw, dh = k*float64(w), k*float64(h)
	return (wide - dw) / 2, (high - dh) / 2, dw, dh
}

// The colors of the screens' print, for the page's canvas and the native rack.
var (
	VideoScopeInks = map[scope.Weight]color.NRGBA{
		scope.WeightTick: {150, 165, 180, 100},
		scope.WeightDiv:  {150, 165, 180, 70},
		scope.WeightAxis: {190, 200, 170, 150},
	}
	VideoScopeInk   = color.NRGBA{200, 210, 180, 200}
	VideoScopeMark  = color.NRGBA{255, 210, 90, 255}
	VideoScopeShade = color.NRGBA{0, 0, 0, 120}
	VideoScopeGlass = color.RGBA{5, 7, 10, 255}
)
