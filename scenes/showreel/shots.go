package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// shot is one picture of the reel, from a beat to the next one's.
type shot struct {
	from   float64
	model  string
	colors palette
	// pose is how it stands as it comes, and turn how far it goes round each
	// axis in a beat, in radians.
	pose, turn [3]float64
	draw       func(m moment, set map[string]any, out *scenekit.Out)
	enter      *scenekit.Transition // a quick dissolve when nil
}

// moment is where a shot is: beats since it came, the share of it that is over
// and how hard the drums have just struck.
type moment struct {
	beat, share float64
	kick, clap  float64
}

// palette is three hues mixed along what source follows, or a map of the
// rack's own.
type palette struct {
	hues   [3]float64
	source int
	ramp   int // the MAP position, 3 being the three hues
	level  float64
}

// The gradient sources a palette follows.
const (
	alongX     = 0
	alongY     = 1
	alongZ     = 2
	alongTrail = 3
	alongNote  = 15
)

const (
	mapThree = 3
	mapHue   = 4
	mapTurbo = 8
)

func (p palette) set(set map[string]any, m moment) {
	ramp := p.ramp
	if ramp == 0 {
		ramp = mapThree
	}
	level := p.level
	if level == 0 {
		level = 54
	}
	set["gradient-source"], set["gradient-colors"] = p.source, ramp
	for i, part := range []string{"base", "mid", "top"} {
		set["ck-color-"+part+"-hue"] = math.Mod(p.hues[i]+360, 360)
		set["ck-color-"+part+"-lvl"] = math.Round(min(level+12*m.kick, 85))
	}
}

// The palettes: fire at the drop, the deep sea after it, a lime dawn for the
// music and gold for the mathematics.
var (
	fire = [3]float64{335, 12, 48}
	sea  = [3]float64{265, 205, 165}
	dawn = [3]float64{150, 60, 28}
	gold = [3]float64{45, 330, 200}
)

func at(bar, beat float64) float64 { return bar*4 + beat }

func maskIn(shape string, seconds float64) *scenekit.Transition {
	return &scenekit.Transition{Kind: scenekit.TransitionMask, Seconds: seconds, Mask: &scenekit.Mask{Shape: shape, Soft: 0.08}}
}

var shots = []shot{
	{from: 0, model: "xy", draw: scope},

	// The attractors.
	// Chosen in the silence before the drop, which it then need not wait for.
	{from: dropFrom - 1, model: "lorenz", colors: palette{hues: fire, source: alongX}, pose: [3]float64{-1.57, 0, 1.35}, turn: [3]float64{0.03, 0, 0.08}, enter: cut(), draw: func(m moment, set map[string]any, out *scenekit.Out) {
		set["camera-zoom"], set["trail-slider"] = 42, 9000
		out.FX.Feedback, out.FX.Zoom = 0.75*math.Exp(-(m.beat-1)/1.5), 1.03
	}},
	// A cut to between its eyes, drifting back out.
	{from: at(9, 0), model: "lorenz", colors: palette{hues: [3]float64{290, 335, 20}, source: alongX}, pose: [3]float64{-1.05, 0, 1.6}, turn: [3]float64{0.03, 0, 0.05}, enter: cut(), draw: func(m moment, set map[string]any, _ *scenekit.Out) {
		set["camera-zoom"], set["trail-slider"] = math.Round(72-40*smooth(m.share)), 9000
	}},
	{from: at(10, 0), model: "aizawa", colors: palette{hues: fire, source: alongZ}, pose: [3]float64{0.5, 0.2, 0}, turn: [3]float64{0.06, 0.12, 0}, draw: longTrail(12000, 18)},
	{from: at(11, 0), model: "halvorsen", colors: palette{hues: [3]float64{310, 345, 35}, source: alongX}, pose: [3]float64{0.615, -0.785, 0}, turn: [3]float64{0, 0, 0.12}, draw: longTrail(14000, 22)},
	{from: at(12, 0), model: "thomas", colors: palette{hues: sea, source: alongZ}, pose: [3]float64{0.6, 0.78, 0}, turn: [3]float64{0.05, 0.1, 0}, draw: longTrail(8000, 18)},
	{from: at(12, 2), model: "chua", colors: palette{hues: sea, source: alongX}, pose: [3]float64{0.75, 0.8, 0}, turn: [3]float64{0.03, 0.1, 0}, draw: longTrail(9000, 38)},
	{from: at(13, 0), model: "threescroll", colors: palette{hues: [3]float64{285, 230, 180}, source: alongX}, pose: [3]float64{0.5, 0.6, 0}, turn: [3]float64{0.03, 0.08, 0}, draw: threeScrollLoop},
	{from: at(13, 2), model: "rossler", colors: palette{hues: [3]float64{230, 190, 140}, source: alongX}, pose: [3]float64{3.0, 0, 0}, turn: [3]float64{0.03, 0, 0.12}, draw: longTrail(12000, 40)},
	// A map's sixty thousand points, other numbers on every half beat.
	{from: at(14, 0), model: "clifford", draw: func(m moment, set map[string]any, out *scenekit.Out) {
		step := int(2*m.beat + 1e-6)
		i := min(step/4, len(cliffords)-1)
		for k, id := range []string{"clifford-a", "clifford-b", "clifford-c", "clifford-d"} {
			set[id] = cliffords[i][k] + float64(step%4)*cliffordWays[i][k]
		}
		hue := []float64{320, 20, 170, 45}[i] + 12*float64(step%4)
		palette{hues: [3]float64{hue, hue + 40, hue + 80}, source: alongX, level: 58}.set(set, m)
		set["trail-slider"], set["camera-zoom"] = 60000, 22
		out.FX.Bloom = 0.9
	}},

	// The music draws itself.
	{from: at(barTakens, 0), model: "takens", colors: palette{hues: dawn, source: alongTrail, level: 62}, pose: [3]float64{0.615, -0.785, 0}, turn: [3]float64{0, 0.015, 0}, draw: solo(0)},
	{from: at(barTakens+1, 0), model: "takens", colors: palette{hues: [3]float64{330, 20, 50}, source: alongTrail, level: 62}, pose: [3]float64{0.2, -0.35, 0}, turn: [3]float64{0, 0.03, 0}, enter: cut(), draw: solo(4)},
	{from: at(barHarmony, 0), model: "harmony", colors: palette{ramp: mapHue}, pose: [3]float64{1.0, 0, 0}, turn: [3]float64{0, 0, 0.1}, enter: cut(), draw: zoomed(20)},
	{from: at(barHarmony+1, 0), model: "harmony", colors: palette{ramp: mapHue}, pose: [3]float64{0.35, 0, 0.6}, turn: [3]float64{0, 0, 0.1}, enter: cut(), draw: zoomed(66)},
	{from: at(barSpiral, 0), model: "pitchspiral", colors: palette{source: alongNote, ramp: mapHue}, pose: [3]float64{0.8, 0, 0}, turn: [3]float64{0.096, 0, 0}, enter: cut(), draw: zoomed(60)},
	{from: at(barSpiral+1, 0), model: "pitchspiral", colors: palette{source: alongNote, ramp: mapHue}, pose: [3]float64{0.1, 0, 0}, turn: [3]float64{0.03, 0, 0.1}, enter: cut(), draw: zoomed(66)},
	{from: at(barSphere, 0), model: "songsphere", colors: palette{ramp: mapHue}, pose: [3]float64{0.3, 0, 0}, turn: [3]float64{0, 0.08, 0}, enter: cut(), draw: sphere(15)},
	{from: at(barSphere+1, 0), model: "songsphere", colors: palette{ramp: mapHue}, pose: [3]float64{0.9, 0.9, 0}, turn: [3]float64{0, 0.08, 0}, enter: cut(), draw: sphere(30)},

	// Four pieces of mathematics.
	{from: at(barJewels, 0), model: "billiard3", colors: palette{hues: gold, source: alongTrail}, pose: [3]float64{0.3, 0, 0}, turn: [3]float64{0.05, 0.12, 0}, enter: maskIn(scenekit.MaskIris, 0.25), draw: func(m moment, set map[string]any, _ *scenekit.Out) {
		set["billiard3-bounces"] = math.Round(4 + 296*smooth(m.share*1.15))
		set["camera-zoom"] = 25
	}},
	{from: at(barJewels+1, 0), model: "mandelbrot", colors: palette{hues: gold, source: alongX}, draw: func(m moment, set map[string]any, _ *scenekit.Out) {
		set["mandelbrot-bulb"] = []int{2, 3, 5, 7}[min(int(m.beat), 3)]
		set["mandelbrot-edge"] = 0.55 + 0.4*(m.beat-math.Floor(m.beat))
		set["camera-zoom"] = 25
	}},
	{from: at(barJewels+2, 0), model: "hilbert", colors: palette{hues: [3]float64{45, 330, 190}, source: alongTrail, level: 70}, draw: func(m moment, set map[string]any, out *scenekit.Out) {
		set["hilbert-order"] = []int{2, 3, 4, 5}[min(int(m.beat), 3)]
		set["camera-zoom"], set["line-width"] = 18, 3
		out.FX.Bloom += 0.3
		f := m.beat - math.Floor(m.beat)
		set["hilbert-bend"] = math.Round(100*smooth(f*3+0.35)) / 100
	}},
	{from: at(barJewels+3, 0), model: "chair", colors: palette{hues: gold, source: alongZ}, pose: [3]float64{0.5, 0.6, 0}, turn: [3]float64{0.04, 0.12, 0}, draw: func(m moment, set map[string]any, _ *scenekit.Out) {
		set["chair-levels"] = min(int(m.beat), 3)
		set["chair-spread"] = math.Round(20*(0.55-0.4*math.Exp(-3*(m.beat-math.Floor(m.beat))))) / 20
	}},

	{from: at(barPeak, 0), model: "lorenz", colors: palette{hues: fire, source: alongX}, pose: [3]float64{-1.35, 0, 1.3}, turn: [3]float64{0.02, 0, 0.03}, draw: grid},

	// The name again, on the whole picture.
	{from: nameFrom, model: "stereo", colors: palette{ramp: mapHue, source: alongX}, pose: [3]float64{0, math.Pi / 4, 0}, enter: cut(), draw: func(m moment, set map[string]any, out *scenekit.Out) {
		set["stereo-axes"], set["stereo-tau"], set["stereo-win"], set["stereo-gain"], set["takens-smooth"] = 0, 1, 19, 10, 1
		set["stereo-vg"] = 2.15
		if m.beat > 0.4 {
			set["trail-slider"] = 21000 // the page measures anew what the colors go over
		}
		set["palette-shift"], set["line-width"], set["camera-zoom"] = math.Mod(math.Floor(m.beat/2)*0.25, 1), 4, 46
		out.FX.Bloom = 0.9
	}},

	// The breath: the rings of one sphere close until they are one hoop.
	{from: at(barBreath, 0), model: "hopf", colors: palette{ramp: mapHue, source: alongTrail}, pose: [3]float64{1.0, 0, 0}, turn: [3]float64{0.0357, 0, 0.03}, enter: &scenekit.Transition{Seconds: 0.6}, draw: func(m moment, set map[string]any, out *scenekit.Out) {
		set["hopf-rings"], set["camera-zoom"], set["line-width"] = 28, 16, 3
		set["hopf-torus"] = math.Round(10*(40-100*smooth(m.beat/14.5))) / 10
		out.FX.Bloom = 1
	}},
	{from: ringAgainFrom, model: "xy", draw: scope, enter: &scenekit.Transition{Seconds: 0.4}},
	{from: keysFrom, model: "takens", colors: palette{hues: [3]float64{120, 135, 150}, source: alongTrail, level: 62}, pose: [3]float64{0.615, -0.785, 0}, enter: &scenekit.Transition{Seconds: 0.1}, draw: func(_ moment, set map[string]any, out *scenekit.Out) {
		set["takens-tau"], set["takens-gain"], set["camera-zoom"], set["line-width"] = 73, 9, -40, 2
		out.FX.Bloom = 0.8
	}},
}

// cliffords are the four numbers of four Clifford maps, and cliffordWays how
// far each goes in a step: ways on which it never falls into a few points.
var (
	cliffords    = [][4]float64{{-1.4, 1.6, 1, 0.7}, {1.5, -1.8, 1.6, 0.9}, {-2, -1.8, -0.9, -0.5}, {-1.7, 1.8, -1.9, -0.4}}
	cliffordWays = [][4]float64{{-0.13, 0.11, 0.17, 0.18}, {0.11, -0.11, 0.02, 0.09}, {-0.11, -0.04, -0.01, 0.16}, {0.03, 0.13, 0, -0.12}}
)

// longTrail draws a flow with trail points at zoom.
func longTrail(trail, zoom int) func(moment, map[string]any, *scenekit.Out) {
	return func(_ moment, set map[string]any, _ *scenekit.Out) {
		set["trail-slider"], set["camera-zoom"] = trail, zoom
	}
}

// scope is the beam alone, its own sound on the screen.
func scope(m moment, set map[string]any, out *scenekit.Out) {
	gain := 1.6
	if m.beat < dropFrom {
		gain += 0.45 * smooth((m.beat-wordFrom)/6)
	}
	set["xy-win"], set["xy-persist"], set["xy-gain"], set["xy-smooth"] = 19, 0.25, gain/beamLoud, 1
	set["line-width"] = 3
	out.FX.Bloom = 0.8
}

// gridCells are the models of the peak, a cell each, the first one the
// rack's own.
var gridCells = []string{
	"lorenz", "hopf", "harmony", "aizawa",
	"billiard3", "songsphere", "halvorsen", "chair",
	"pitchspiral", "thomas", "mandelbrot", "torus",
	"dcover", "rossler", "hilbert", "magnetosphere",
}

// grid doubles its cells on the beat, changes them all while it is full, and
// closes again.
func grid(m moment, set map[string]any, _ *scenekit.Out) {
	counts := map[int]int{0: 0, 1: 1, 2: 2, 3: 3}
	b := int(m.beat)
	n, known := counts[b]
	turn := 0
	switch {
	case b >= 12:
		n = max(15-b, 0)
		turn = 8
	case !known:
		n, turn = 4, b-4
	}
	set["view-n"], set["trail-slider"] = n, 9000
	if n == 0 {
		set["camera-zoom"] = 42
	}
	cells := []int{1, 2, 4, 9, 16}[n]
	var text []string
	for i := 1; i < cells; i++ {
		model := gridCells[(i+turn*5)%len(gridCells)]
		hue := math.Mod(float64(i)*360/float64(cells)+40*float64(turn), 360)
		text = append(text, fmt.Sprintf("%c:.m:%s,.gs:3,.gc:3,.sh:%.0f,.sl:55,.mh:%.0f,.ml:58,.eh:%.0f,.el:60", 'A'+i, model, hue, math.Mod(hue+30, 360), math.Mod(hue+60, 360)))
	}
	set["grid-cells"] = strings.Join(text, ";")
}

func cut() *scenekit.Transition { return &scenekit.Transition{Kind: scenekit.TransitionCut} }

// zoomed is a picture at zoom, and nothing else.
func zoomed(zoom int) func(moment, map[string]any, *scenekit.Out) {
	return func(_ moment, set map[string]any, _ *scenekit.Out) { set["camera-zoom"] = zoom }
}

// sphere is the Song Sphere at zoom, with few chords kept, so that it stays
// a line and not a white ball.
func sphere(zoom int) func(moment, map[string]any, *scenekit.Out) {
	return func(_ moment, set map[string]any, out *scenekit.Out) {
		set["camera-zoom"], set["songsphere-keep"], set["songsphere-wide"] = zoom, 1, 2
		out.FX.Bloom = 0.35
	}
}

// solo is the bass's own figure, from its note first on.
func solo(first int) func(moment, map[string]any, *scenekit.Out) {
	return func(m moment, set map[string]any, _ *scenekit.Out) {
		set["takens-tau"] = soloTau(first + int(m.beat+1e-6))
		set["takens-gain"], set["camera-zoom"], set["line-width"] = 24, 48, 3
	}
}

// soloShares are how much of a period each of the bass's notes is drawn with
// as its delay: all well off a half, where a tone is only a line.
var soloShares = [8]float64{0.33, 0.28, 0.4, 0.3, 0.27, 0.37, 0.31, 0.4}

// soloTau is the delay, in samples, for the note on beat of the bass's two bars.
func soloTau(beat int) float64 {
	beat = min(max(beat, 0), len(soloShares)-1)
	pitch := solos()[beat].Pitch
	hz := 440 * math.Pow(2, (pitch-69)/12)
	return math.Round(sampleRate / hz * soloShares[beat])
}

// threeScrollLoop is the Three-Scroll at the constant it opened at when this
// was made, where it is a loop.
func threeScrollLoop(m moment, set map[string]any, out *scenekit.Out) {
	longTrail(12000, 20)(m, set, out)
	set["tscroll-d"] = 0.65
}
