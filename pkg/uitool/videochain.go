// Subcommand videochain: the page's effects on a picture against a native rack's.
//
// The page runs the shaders of pkg/videochain and this program the same package's
// Go, on one moving test picture, each effect by itself and all at once. Then the
// page is timed with all of them on, at 1280 by 720.
//
// Usage:
//
//	chaosrack uitool videochain --headless --serve ./chaosrack

package uitool

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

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
const chainOpen = `(function(script, pictures, w, h){
const canvas = document.createElement("canvas"), run = new Function("canvas", script)(canvas);
if (!run) return "no WebGL 2";
const read = b => new ImageData(Uint8ClampedArray.from(atob(b), c => c.charCodeAt(0)), w, h);
window.chainTest = {canvas, run, pictures: pictures.map(read)};
return "";
})(%s, %s, %d, %d)`

// chainRun has it make every picture by step, and answers the last.
const chainRun = `(function(step, w, h){
const t = window.chainTest, gl = t.canvas.getContext("webgl2");
t.canvas.width = 1;
for (const p of t.pictures) if (!t.run(p, w, h, new Float32Array(step), true)) return "unread";
const out = new Uint8Array(4 * w * h);
gl.readPixels(0, 0, w, h, gl.RGBA, gl.UNSIGNED_BYTE, out);
let s = "";
for (let i = 0; i < out.length; i += 8192) s += String.fromCharCode(...out.subarray(i, i + 8192));
return btoa(s);
})(%s, %d, %d)`

// chainTime is how long a picture of 1280 by 720 takes by step, in milliseconds,
// each waited for.
const chainTime = `(function(step){
const t = window.chainTest, gl = t.canvas.getContext("webgl2"), big = document.createElement("canvas"), px = new Uint8Array(4);
big.width = 1280; big.height = 720;
big.getContext("2d").putImageData(t.pictures[0], 0, 0);
const s = new Float32Array(step), once = () => { t.run(big, 1280, 720, s, true); gl.readPixels(0, 0, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, px); };
for (let i = 0; i < 30; i++) once();
const from = performance.now();
for (let i = 0; i < 200; i++) once();
return (performance.now() - from) / 200;
})(%s)`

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
	if why := str(c.Eval(fmt.Sprintf(chainOpen, asJSON(videochain.Script), asJSON(pictures), chainWide, chainHigh))); why != "" {
		fmt.Println("videochain: the page has", why)
		exit(1)
	}
	groups := []struct {
		name  string
		knobs map[int]float64
	}{
		{"mirror", map[int]float64{videochain.MirrorOn: 1, videochain.MirrorFold: 5, videochain.MirrorAngle: 20}},
		{"key", map[int]float64{videochain.KeyOn: 1, videochain.KeyHue: 60, videochain.KeyWide: 0.4}},
		{"color", map[int]float64{videochain.ColorOn: 1, videochain.ColorHue: 100, videochain.ColorSplit: 0.3}},
		{"edges", map[int]float64{videochain.EdgesOn: 1, videochain.EdgesGain: 3, videochain.EdgesMix: 0.3}},
		{"feedback", map[int]float64{videochain.FeedbackOn: 1, videochain.FeedbackGain: 0.9, videochain.FeedbackZoom: 1, videochain.FeedbackTurn: 40, videochain.FeedbackHue: 90, videochain.FeedbackSide: 0.1}},
		{"trails", map[int]float64{videochain.TrailsOn: 1, videochain.TrailsTime: 0.5, videochain.TrailsHue: 180}},
	}
	all := map[int]float64{}
	for _, g := range groups {
		for k, v := range g.knobs {
			all[k] = v
		}
	}
	groups = append(groups, struct {
		name  string
		knobs map[int]float64
	}{"all", all})
	fails := 0
	for _, g := range groups {
		s := videochain.Settings{}
		for k, v := range g.knobs {
			s.Knobs[k] = v
		}
		step := s.Step(1.0/30, chainWide, chainHigh)
		page, err := base64.StdEncoding.DecodeString(str(c.Eval(fmt.Sprintf(chainRun, asJSON(step), chainWide, chainHigh))))
		if err != nil || len(page) != 4*chainWide*chainHigh {
			fmt.Printf("  !! %s: the page gave no picture\n", g.name)
			fails++
			continue
		}
		var chain videochain.Chain
		var native []byte
		for _, p := range pictures {
			native = chain.Next(p, chainWide, chainHigh, step, true)
		}
		mean, far := chainApart(page, native)
		fmt.Printf("  %-8s %.2f of 255 apart, %.2f%% of it by more than 12\n", g.name, mean, 100*far)
		if mean > 1 || far > 0.01 {
			fails++
		}
	}
	s := videochain.Settings{}
	for k, v := range all {
		s.Knobs[k] = v
	}
	took, _ := c.Eval(fmt.Sprintf(chainTime, asJSON(s.Step(1.0/60, 1280, 720)))).(float64)
	fmt.Printf("videochain: %d of %d differ, all on take %.2f ms a picture of 1280 by 720\n", fails, len(groups), took)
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
