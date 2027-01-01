//go:build js && wasm && !canvasonly

package attractor

import (
	"reflect"
	"strings"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/glctx"
)

// glRecorded puts a context there whose calls are told to heard, and nothing drawn.
func glRecorded(t *testing.T, heard func(name string, args []js.Value)) {
	t.Helper()
	was, typesWas, gpuWas, backWas := glctx.GL, glctx.Types, gpu, ruttBehind
	hear := js.FuncOf(func(_ js.Value, args []js.Value) any {
		all := make([]js.Value, args[1].Length())
		for i := range all {
			all[i] = args[1].Index(i)
		}
		heard(args[0].String(), all)
		return nil
	})
	gl := js.Global().Get("Function").New("hear", `
let made = 0;
return new Proxy({}, { get(kept, name) {
	if (name in kept) return kept[name];
	if (name === name.toUpperCase()) return kept[name] = 1000 + made++;
	return kept[name] = (...args) => {
		hear(name, args);
		if (/^get(Shader|Program)Parameter$/.test(name)) return args[1] === kept.ACTIVE_UNIFORMS ? 0 : true;
		if (name === "getAttribLocation") return ["position", "aTrailT", "aDwell"].indexOf(args[1]);
		if (name === "getUniformLocation") return { of: args[0], name: args[1] };
		if (/InfoLog$/.test(name)) return "";
		if (/^create/.test(name)) return { made: made++ };
		return null;
	};
} });`).Invoke(hear)
	glctx.GL = gl
	glctx.Types.New(gl)
	gpu = renderer{stride: 4, staticDirty: true, width: 1600, height: 900}
	gpu.vbuf, gpu.ibuf = gl.Call("createBuffer"), gl.Call("createBuffer")
	gpu.setupShaders()
	if !gpu.ready {
		t.Fatal("no program was made")
	}
	t.Cleanup(func() {
		glctx.GL, glctx.Types, gpu, ruttBehind = was, typesWas, gpuWas, backWas
		hear.Release()
	})
}

// The model in front is as it is with nothing behind: its view, center, buffers, colors
// and extents, and the uniforms of its program.
func TestTheRuttEtraBehindLeavesTheModelInFrontAlone(t *testing.T) {
	modeWas, behindWas, palWas, listenWas := run.selectedMode, bgVisual, back.pal, rutt.srcF
	defer func() {
		run.selectedMode, bgVisual, back.pal, rutt.srcF, rutt.heightF = modeWas, behindWas, palWas, listenWas, 0
	}()
	defer func(sw js.Value) { backNegative.sw = sw }(backNegative.sw)
	backNegative.sw = js.ValueOf(map[string]any{"checked": false})
	defer func(failed bool) { cam.failed = failed }(cam.failed)
	cam.failed = true // or it says that there is no picture
	var program js.Value
	touched, drawn, array, behind := []string{}, 0, js.Undefined(), map[string]float64{}
	glRecorded(t, func(name string, args []js.Value) {
		if rutt.behind && strings.HasPrefix(name, "uniform1") && args[0].Truthy() && args[1].Type() == js.TypeNumber {
			behind[args[0].Get("name").String()] = args[1].Float()
		}
		switch {
		case name == "useProgram":
			program = args[0]
		case name == "bindVertexArray":
			array = args[0]
		case strings.HasPrefix(name, "uniform") && args[0].Truthy() && !args[0].Get("of").Equal(program):
			touched = append(touched, args[0].Get("name").String())
		case strings.HasPrefix(name, "uniform") && program.Equal(gpu.program) && !rutt.behind:
			touched = append(touched, args[0].Get("name").String())
		case strings.HasPrefix(name, "draw"):
			drawn++
		}
	})
	bgVisual = modelRuttEtra.Key
	for _, mode := range []string{"lorenz", "torus", "video"} {
		for _, source := range []int{GradientSourceOff, 2, 4, gradientSourceCamera} {
			for _, sound := range []float32{0, 1} {
				run.selectedMode, back.pal.Source, rutt.srcF = mode, source, sound
				rutt.heightF = 1 - sound
				front, held := gpu.program, gpu.vaoTrail
				gpu.traceArray, gpu.lastDrawn, gpu.staticDirty = held, 77, false
				sim.centerOffset, sim.centerReady = [3]float32{1, 2, 3}, false
				touched, drawn = nil, 0
				type state struct {
					GPU    renderer
					Sim    simulation
					Style  traceStyle
					View   viewState
					Shift  float32
					Drift  float64
					Points float32
				}
				now := func() state {
					return state{gpu, sim, style, *view, gradientShift, paletteDrift.phase, pointCount}
				}
				was := now()
				paintBackdrop()
				if got := now(); !reflect.DeepEqual(got, was) {
					t.Errorf("%s, source %d, sound %v: the front was %+v and is %+v", mode, source, sound, was, got)
				}
				if drawn == 0 {
					t.Errorf("%s, source %d, sound %v: nothing is drawn behind", mode, source, sound)
				}
				if y := [2]float64{behind["uMinY"], behind["uMaxY"]}; y != [2]float64{-1 - 2*float64(sound), 1 + 2*float64(sound)} {
					t.Errorf("%s, source %d, sound %v: the colors run over %v", mode, source, sound, y)
				}
				if source == GradientSourceOff && behind["uGradientColors"] != 8 {
					t.Errorf("%s, sound %v: they are in map %v", mode, sound, behind["uGradientColors"])
				}
				if len(touched) > 0 || !program.Equal(front) || !array.Equal(held) {
					t.Errorf("%s, source %d, sound %v: the front's program is not as it was, %v", mode, source, sound, touched)
				}
			}
		}
	}
	run.selectedMode, drawn = modelRuttEtra.Key, 0
	if bgVisualActive() || ruttBehindNow() {
		t.Error("the Rutt-Etra is behind itself")
	}
}

// Its knobs are in the link behind another model, once, and not with it off.
func TestALinkCarriesTheRuttEtraBehind(t *testing.T) {
	was, wasBehind, lines := run.selectedMode, bgVisual, rutt.linesF
	defer func(off bool) { opening.off = off }(opening.off)
	opening.off = true
	defer func() { run.selectedMode, bgVisual, rutt.linesF = was, wasBehind, lines }()
	for _, c := range []struct{ mode, behind, want string }{
		{"lorenz", "ruttetra", "lorenz&p.rutt-lines=90"},
		{"lorenz", "camera", "lorenz"},
		{"ruttetra", "ruttetra", "ruttetra&p.rutt-lines=90"},
		{"ruttetra", "", "ruttetra&p.rutt-lines=90"},
	} {
		run.selectedMode, bgVisual, rutt.linesF = c.mode, c.behind, 90
		linkDocument(t)
		if got := perma.serializeState(); got != c.want {
			t.Errorf("%s with %q behind is written %s", c.mode, c.behind, got)
		}
	}
}
