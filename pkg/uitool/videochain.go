// Subcommand videochain: the page's effects on a picture against a native rack's.
//
// The page runs the shaders of pkg/videochain and pkg/ntsc and this program the same
// packages' Go, on one moving test picture, each effect by itself and all at once, and
// each fault of a broadcast. Then the page is timed with them on, at 1280 by 720.
//
// Usage:
//
//	chaosrack uitool videochain --headless --serve ./chaosrack

package uitool

import (
	"cmp"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/0magnet/chaosrack/pkg/ntsc"
	"github.com/0magnet/chaosrack/pkg/videochain"
)

const (
	chainWide, chainHigh = 320, 180
	chainPictures        = 24
)

// chainPicture is the test picture, at pictures on: a ramp of colors, a grid and a
// disk that moves.
func chainPicture(at int) []byte {
	pix := make([]byte, 4*chainWide*chainHigh)
	for y := range chainHigh {
		for x := range chainWide {
			c := [4]byte{byte(x * 255 / chainWide), byte(y * 255 / chainHigh), byte(255 - x*255/chainWide), 255}
			if x%40 < 3 || y%40 < 3 {
				c = [4]byte{20, 20, 20, 255}
			}
			if dx, dy := x-40-6*at, y-90; dx*dx+dy*dy < 900 {
				c = [4]byte{240, 230, 60, 255}
			}
			copy(pix[4*(y*chainWide+x):], c[:])
		}
	}
	return pix
}

// chainOpen makes the page's effects, with the test pictures ready.
const chainOpen = `(function(script, broadcast, pictures, w, h){
const canvas = document.createElement("canvas"), run = new Function("canvas", "broadcast", script)(canvas, new Function("gl", broadcast));
if (!run) return "no WebGL 2";
const read = b => new ImageData(Uint8ClampedArray.from(atob(b), c => c.charCodeAt(0)), w, h);
window.chainTest = {canvas, run, pictures: pictures.map(read)};
return "";
})(%s, %s, %s, %d, %d)`

// chainRun has it make every picture by step and by its own of the broadcast's steps,
// if there are any, and answers the last.
const chainRun = `(function(step, sent, w, h, most){
const t = window.chainTest, gl = t.canvas.getContext("webgl2"), of = i => sent ? new Float32Array(sent[i]) : null;
t.run(t.pictures[0], w, h, new Float32Array(step), true, null);
t.canvas.width = 1;
if (!t.pictures.slice(0, most).every((p, i) => t.run(p, w, h, new Float32Array(step), true, of(i)))) return "unread";
const out = new Uint8Array(4 * w * h);
gl.readPixels(0, 0, w, h, gl.RGBA, gl.UNSIGNED_BYTE, out);
let s = "";
for (let i = 0; i < out.length; i += 8192) s += String.fromCharCode(...out.subarray(i, i + 8192));
return btoa(s);
})(%s, %s, %d, %d, %d)`

// chainTime is how long a picture of 1280 by 720 takes by step and the broadcast's, in
// milliseconds, each waited for: the median of 200.
const chainTime = `(function(step, sent){
const t = window.chainTest, gl = t.canvas.getContext("webgl2"), big = document.createElement("canvas"), px = new Uint8Array(4);
big.width = 1280; big.height = 720;
big.getContext("2d").putImageData(t.pictures[0], 0, 0);
const s = new Float32Array(step), a = sent && new Float32Array(sent), took = [];
for (let i = 0; i < 230; i++) {
	const from = performance.now();
	t.run(big, 1280, 720, s, true, a);
	gl.readPixels(0, 0, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, px);
	if (i >= 30) took.push(performance.now() - from);
}
return took.sort((a, b) => a - b)[100];
})(%s, %s)`

// chainGroup is one thing to compare: knobs of the effects, and a broadcast's.
type chainGroup struct {
	name  string
	knobs map[int]float64
	sent  func(s *ntsc.Settings) // nil for none
	// most is how many pictures to make, 0 for all. A line oscillator that runs free
	// goes by the last places of its numbers, and after some pictures no two are alike.
	most int
}

// step is the group's Step, and one of the broadcast's for each picture.
func (g *chainGroup) step(w, h int) (step videochain.Step, sent []ntsc.Step) {
	s := videochain.Rest()
	for k, v := range g.knobs {
		s.Knobs[k] = v
	}
	if g.sent != nil {
		b := ntsc.Rest()
		b.Decoder = ntsc.DecodeTrap
		g.sent(&b)
		for i := range uint64(chainPictures) {
			sent = append(sent, b.Step(i))
		}
	}
	return s.Step(1.0/30, w, h), sent
}

func runVideoChain() {
	c, err := dial()
	if err != nil {
		fmt.Println("videochain:", err)
		exit(1)
	}
	defer c.Close() //nolint:errcheck // the process is ending
	asJSON := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			fmt.Println("videochain:", err)
			exit(1)
		}
		return string(b)
	}
	var pictures [][]byte // JSON has them as base64
	for i := range chainPictures {
		pictures = append(pictures, chainPicture(i))
	}
	if why := str(c.Eval(fmt.Sprintf(chainOpen, asJSON(videochain.Script), asJSON(ntsc.Script), asJSON(pictures), chainWide, chainHigh))); why != "" {
		fmt.Println("videochain: the page has", why)
		exit(1)
	}
	groups := []chainGroup{
		{name: "levels", knobs: map[int]float64{videochain.LevelsInvert: 0.8, videochain.LevelsBright: 0.1, videochain.LevelsContrast: 1.4, videochain.LevelsGamma: 1.8, videochain.LevelsColor: 1.5}},
		{name: "steps", knobs: map[int]float64{videochain.LevelsSteps: 5, videochain.LevelsInvert: 1}},
		{name: "mirror", knobs: map[int]float64{videochain.MirrorOn: 1, videochain.MirrorFold: 5, videochain.MirrorAngle: 20}},
		{name: "key", knobs: map[int]float64{videochain.KeyOn: 1, videochain.KeyHue: 60, videochain.KeyWide: 0.4}},
		{name: "color", knobs: map[int]float64{videochain.ColorOn: 1, videochain.ColorHue: 100, videochain.ColorSplit: 0.3}},
		{name: "edges", knobs: map[int]float64{videochain.EdgesOn: 1, videochain.EdgesGain: 3, videochain.EdgesMix: 0.3}},
		{name: "feedback", knobs: map[int]float64{videochain.FeedbackOn: 1, videochain.FeedbackGain: 0.9, videochain.FeedbackZoom: 1, videochain.FeedbackTurn: 40, videochain.FeedbackHue: 90, videochain.FeedbackSide: 0.1}},
		// A pattern that grows is another one by the last places of its numbers.
		{name: "negative", most: 12, knobs: map[int]float64{videochain.FeedbackOn: 1, videochain.FeedbackGain: 0.93, videochain.FeedbackZoom: 1, videochain.FeedbackTurn: 40, videochain.FeedbackUp: 0.2, videochain.FeedbackFocus: 0.35, videochain.FeedbackNegative: 0.5}},
		{name: "magnet", knobs: map[int]float64{videochain.MagnetStrength: 40, videochain.MagnetX: 30, videochain.MagnetY: 20, videochain.MagnetDistance: 30, videochain.MagnetTilt: 30, videochain.MagnetTurn: 50}},
		{name: "trails", knobs: map[int]float64{videochain.TrailsOn: 1, videochain.TrailsTime: 0.5, videochain.TrailsHue: 180}},
	}
	all := map[int]float64{}
	for _, g := range groups {
		for k, v := range g.knobs {
			all[k] = v
		}
	}
	everything := func(s *ntsc.Settings) {
		s.Decoder, s.Snow, s.Ghost, s.HorizontalHold, s.VerticalHold, s.Tint = ntsc.DecodeComb, 20, 0.3, 200, 2, 30
	}
	groups = append(groups,
		chainGroup{name: "all", knobs: all},
		chainGroup{name: "trap", sent: func(*ntsc.Settings) {}},
		chainGroup{name: "comb", sent: func(s *ntsc.Settings) { s.Decoder = ntsc.DecodeComb }},
		chainGroup{name: "snow", sent: func(s *ntsc.Settings) { s.Snow = 15 }},
		chainGroup{name: "ghost", sent: func(s *ntsc.Settings) { s.Ghost, s.Delay = 0.5, 4.3 }},
		chainGroup{name: "h hold", most: 2, sent: func(s *ntsc.Settings) { s.HorizontalHold = 700 }},
		chainGroup{name: "v hold", sent: func(s *ntsc.Settings) { s.VerticalHold = 6 }},
		chainGroup{name: "tint", sent: func(s *ntsc.Settings) { s.Tint, s.Color = -50, 1.3 }},
		chainGroup{name: "cutoff", sent: func(s *ntsc.Settings) { s.Cutoff = 2.9 }},
		chainGroup{name: "faults", sent: everything},
	)
	fails := 0
	for _, g := range groups {
		step, sent := g.step(chainWide, chainHigh)
		most := cmp.Or(g.most, chainPictures)
		page, err := base64.StdEncoding.DecodeString(str(c.Eval(fmt.Sprintf(chainRun, asJSON(step), asJSON(sent), chainWide, chainHigh, most))))
		if err != nil || len(page) != 4*chainWide*chainHigh {
			fmt.Printf("  !! %s: the page gave no picture\n", g.name)
			fails++
			continue
		}
		var chain videochain.Chain
		var broadcast ntsc.Broadcast
		var native []byte
		for i, p := range pictures[:most] {
			if sent != nil {
				p = broadcast.Next(p, chainWide, chainHigh, sent[i])
			}
			native = chain.Next(p, chainWide, chainHigh, step, true)
		}
		mean, far := chainApart(page, native)
		fmt.Printf("  %-8s %.2f of 255 apart, %.2f%% of it by more than 12\n", g.name, mean, 100*far)
		if mean > 1 || far > 0.01 {
			fails++
		}
	}
	fmt.Printf("videochain: %d of %d differ\n", fails, len(groups))
	for _, g := range []chainGroup{{name: "none"}, {name: "the effects", knobs: all}, {name: "the broadcast", sent: everything}, {name: "both", knobs: all, sent: everything}} {
		step, sent := g.step(1280, 720)
		one := "null"
		if sent != nil {
			one = asJSON(sent[1])
		}
		took, _ := c.Eval(fmt.Sprintf(chainTime, asJSON(step), one)).(float64)
		fmt.Printf("  %-14s %.2f ms a picture of 1280 by 720\n", g.name, took)
	}
	if fails > 0 {
		exit(1)
	}
}

// chainApart is how far the page's picture, its bottom row first, is from the
// native one, and how much of it is far off.
func chainApart(page, native []byte) (mean, far float64) {
	for y := range chainHigh {
		for i := range 4 * chainWide {
			d := int(page[4*chainWide*(chainHigh-1-y)+i]) - int(native[4*chainWide*y+i])
			mean += float64(max(d, -d))
			if max(d, -d) > 12 {
				far++
			}
		}
	}
	n := float64(4 * chainWide * chainHigh)
	return mean / n, far / n
}
