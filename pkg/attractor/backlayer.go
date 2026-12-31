package attractor

import (
	"image/color"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/colormap"
	"github.com/0magnet/chaosrack/pkg/colorspace"
)

// The backdrop's own colors (backlayer_js.go applies them).
//
// A backdrop is a flat picture filling the canvas behind the model: the
// spectrogram, the xy scope, a terminal, an animation, the desk. Flat, and
// face-on, so turning it would only show its edge: the one thing about it
// worth setting apart from the model in front is its COLOR. It gets a palette
// of its own, and the rack does not get a second Colors module for it: the
// Back switch points the one it has at the backdrop, as the view focus
// points it at one view of a grid.

// flatBackdrops are the BEHIND positions that are pictures the palette can
// color, each also a model of the same name — so while Back is on, the MODEL
// knob and the bank show the backdrop's own controls. Water is not one: it is
// a lens drawn through the finished frame, not a picture behind it.
var flatBackdrops = []string{"spectrogram", "xy", "terminal", "termanim", "desk"}

// FlatBackdrop reports whether kind is a backdrop with colors of its own.
func FlatBackdrop(kind string) bool { return slices.Contains(flatBackdrops, kind) }

// BackdropRecolors reports whether a backdrop with source src is drawn through
// its palette. The spectrogram always is: its picture IS a magnitude through a
// map. The others have colors of their own — a terminal's, a window's, the
// scope's phosphor — which source OFF leaves alone and any other source
// replaces with the palette, by brightness.
func BackdropRecolors(kind string, src int) bool {
	return kind == "spectrogram" || src != GradientSourceOff
}

// LayerPalette is everything the Colors module sets that a layer can have
// its own of: what the color follows, the map, its three swatches and the
// window across it.
type LayerPalette struct {
	Source, Colors int
	Base, Mid, Top [3]float32
	Freq, Shift    float32
}

// Map is the palette as a value's map, which has no window (colormap.Map.At).
func (p LayerPalette) Map() colormap.Map {
	return colormap.Map{Colors: p.Colors, Base: p.Base, Mid: p.Mid, Top: p.Top, Freq: p.Freq}
}

// BackLayerModel is the model Back points the bank at: BEHIND's, where it
// is a flat backdrop, the shader or the Rutt-Etra, else the shader where SKIN wears it,
// else "". The shader is one, wherever it shows, so its knobs are reached
// from here whichever layer has it.
func BackLayerModel(behind, skin string) string {
	switch {
	case FlatBackdrop(behind) || behind == "shader" || behind == modelRuttEtra.Key:
		return behind
	case skin == "shader":
		return "shader"
	}
	return ""
}

// LinkBackPalette is the link key of the backdrop's palette.
const LinkBackPalette = "bk"

// DefaultBackPalette is a backdrop's palette until it is set: its own colors
// (source off), and a map that reads as a magnitude — the spectrogram's heat —
// from black, so a recolored terminal or desk keeps its dark ground.
var DefaultBackPalette = LayerPalette{
	Source: GradientSourceOff, Colors: colormap.First,
	Base: [3]float32{0, 0, 0}, Mid: [3]float32{0, 1, 0}, Top: [3]float32{0.2, 1, 0.4},
	Freq: 1,
}

// String is the palette as a link carries it: seven fields joined by "_".
func (p LayerPalette) String() string {
	hex := func(c [3]float32) string { return strings.TrimPrefix(colorspace.Hex(c), "#") }
	f := func(x float32) string { return strconv.FormatFloat(float64(x), 'g', 4, 32) }
	return strings.Join([]string{strconv.Itoa(p.Source), strconv.Itoa(p.Colors),
		hex(p.Base), hex(p.Mid), hex(p.Top), f(p.Freq), f(p.Shift)}, "_")
}

// ParseLayerPalette reads a palette back from its String; ok is false for
// anything that is not one.
func ParseLayerPalette(s string) (LayerPalette, bool) {
	fs := strings.Split(s, "_")
	if len(fs) != 7 {
		return LayerPalette{}, false
	}
	var p LayerPalette
	var err error
	if p.Source, err = strconv.Atoi(fs[0]); err != nil {
		return LayerPalette{}, false
	}
	if p.Colors, err = strconv.Atoi(fs[1]); err != nil {
		return LayerPalette{}, false
	}
	for i, c := range []*[3]float32{&p.Base, &p.Mid, &p.Top} {
		if len(fs[2+i]) != 6 {
			return LayerPalette{}, false
		}
		*c = colorspace.ParseHex("#" + fs[2+i])
	}
	for i, x := range []*float32{&p.Freq, &p.Shift} {
		v, err := strconv.ParseFloat(fs[5+i], 32)
		if err != nil {
			return LayerPalette{}, false
		}
		*x = float32(v)
	}
	return p, true
}

// MapTop is the top of m, the brightest thing it has to say: a trace's color
// as a backdrop in its palette.
func MapTop(m colormap.Map) [3]float32 { return rgbOf(m.At(1)) }

func rgbOf(c color.Color) [3]float32 {
	r, g, bl, _ := c.RGBA()
	return [3]float32{float32(r) / 0xffff, float32(g) / 0xffff, float32(bl) / 0xffff}
}
