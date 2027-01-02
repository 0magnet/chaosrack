//go:build js && wasm && !canvasonly

package attractor

import (
	"cmp"
	"math"
	"slices"
	"syscall/js"
	"time"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/measure"
)

// The models on the faces of the Video Solids (facemodels.go) are drawn by the card alone:
// each one's points are sent once, and every frame draws those of the faces turned to the
// eye into one picture, a tile each.

type faceModelsRack struct {
	program, buffer, texture js.Value
	made                     js.Value     // for each of FaceModels, once it is: {array, count, kind}
	sent                     map[int]bool // those that are
	side                     int          // the picture's
	nearest                  []int        // the faces, those most turned to the eye first
	films                    js.Value     // the program for those with a station
	larger                   bool         // the picture is the large one
	at, was                  float64      // what the beams have run, in seconds, and the frame of it
}

var faceModels faceModelsRack

const (
	// faceModelsSide is the picture's, or twice that while the faces are seen larger.
	faceModelsSide = 2048
	// faceModelsPace is how long a frame is spent on those still to be made, or
	// faceModelsShare of the last frame if that is longer: a slow page fills as soon.
	faceModelsPace  = 7 * time.Millisecond
	faceModelsShare = 0.5
	faceModelsMost  = 60 * time.Millisecond
	// faceModelsLap is how many seconds a beam takes along its trail.
	faceModelsLap = 9
	// faceModelsRoom is how much of its face one fills.
	faceModelsRoom = 0.94
)

const faceModelsVertex = `#version 300 es
in vec4 aAt; // and how far along the trail
uniform mat3 uTurn;
uniform vec4 uTile; // the middle, and half the size
uniform float uHead, uHue, uDot, uLight;
out vec4 vColor;
void main() {
	vec3 p = uTurn * aAt.xyz;
	gl_Position = vec4(uTile.xy + uTile.zw * p.xy, 0.0, 1.0);
	gl_PointSize = uDot;
	float behind = fract(uHead - aAt.w);
	float near = 0.65 + 0.35 * p.z;
	vec3 hue = 0.5 + 0.5 * cos(6.2832 * (uHue + 0.22 * aAt.w + vec3(0.0, 0.33, 0.67)));
	vColor = vec4(mix(hue, vec3(1.0), 0.7 * exp(-60.0 * behind)) * near, min(uLight * (0.7 + 2.0 * exp(-12.0 * behind)), 1.0));
}`

const faceModelsFragment = `#version 300 es
precision mediump float;
in vec4 vColor;
out vec4 color;
void main() { color = vColor; }`

const faceFilmsVertex = `#version 300 es
uniform vec4 uTile;
uniform vec2 uPart;
out vec2 vAt;
void main() {
	vec2 p = vec2(gl_VertexID & 1, gl_VertexID >> 1) * 2.0 - 1.0;
	vAt = 0.5 + 0.5 * p * uPart;
	gl_Position = vec4(uTile.xy + uTile.zw * p, 0.0, 1.0);
}`

const faceFilmsFragment = `#version 300 es
precision mediump float;
uniform sampler2D uFilm;
in vec2 vAt;
out vec4 color;
void main() { color = vec4(texture(uFilm, vAt).rgb, 1.0); }`

// faceModelsPaint draws films, five values each: one, and its tile. Then it draws what says, seven numbers each: which, its tile, its hue and
// how much of the tile it may fill. It leaves the card as it found it.
var faceModelsPaint = videoJS("gl, films, filmed, program, buffer, side, made, says, turn, head, port, clear", `
const u = program.at || (program.at = Object.fromEntries(["uTurn", "uTile", "uHead", "uHue", "uDot", "uLight"].map(n => [n, gl.getUniformLocation(program, n)])));
// Only what the browser knows by itself is asked for: the rest waits for the card.
const was = [gl.FRAMEBUFFER_BINDING, gl.CURRENT_PROGRAM, gl.VERTEX_ARRAY_BINDING].map(k => gl.getParameter(k));
const on = [gl.DEPTH_TEST, gl.BLEND, gl.SCISSOR_TEST, gl.CULL_FACE].map(k => [k, gl.isEnabled(k)]);
gl.bindFramebuffer(gl.FRAMEBUFFER, buffer);
gl.viewport(0, 0, side, side);
for (const [k] of on) gl.disable(k);
gl.clearColor(0, 0, 0, 1);
gl.clear(gl.COLOR_BUFFER_BIT);
gl.enable(gl.SCISSOR_TEST);
for (let i = 0; i < says.length; i += 7) { // a screen that is on is not quite black
	const h = 6.2832 * says[i + 5], k = j => 0.05 + 0.045 * Math.cos(h + j);
	gl.scissor((says[i + 1] - says[i + 3]) * side / 2 + side / 2, (says[i + 2] - says[i + 4]) * side / 2 + side / 2, says[i + 3] * side + 1, says[i + 4] * side + 1);
	gl.clearColor(k(0), k(2.1), k(4.2), 1);
	gl.clear(gl.COLOR_BUFFER_BIT);
}
gl.enable(gl.BLEND);
gl.blendFunc(gl.SRC_ALPHA, gl.ONE);
gl.useProgram(program);
gl.uniformMatrix3fv(u.uTurn, false, turn);
gl.uniform1f(u.uHead, head);
gl.uniform1f(u.uDot, 1.5);
for (let i = 0; i < says.length; i += 7) {
	const m = made[says[i]];
	if (!m || !m.count) continue;
	gl.uniform4f(u.uTile, says[i + 1], says[i + 2], says[i + 3] * says[i + 6], says[i + 4] * says[i + 6]);
	gl.scissor((says[i + 1] - says[i + 3]) * side / 2 + side / 2, (says[i + 2] - says[i + 4]) * side / 2 + side / 2, says[i + 3] * side + 1, says[i + 4] * side + 1);
	gl.uniform1f(u.uHue, says[i + 5]);
	gl.uniform1f(u.uLight, m.light);
	gl.bindVertexArray(m.array);
	gl.drawArrays(m.kind, 0, m.count);
}
if (films.length) {
	const f = filmed.at || (filmed.at = ["uTile", "uPart"].map(n => gl.getUniformLocation(filmed, n)));
	gl.disable(gl.BLEND);
	gl.disable(gl.SCISSOR_TEST);
	gl.useProgram(filmed);
	gl.bindVertexArray(null);
	for (let i = 0; i < films.length; i += 5) {
		const e = films[i], k = e.high / e.wide;
		gl.bindTexture(gl.TEXTURE_2D, e.texture);
		gl.uniform4f(f[0], films[i + 1], films[i + 2], films[i + 3], films[i + 4]);
		gl.uniform2f(f[1], Math.min(k, 1), Math.min(1 / k, 1)); // the middle of it, as far as the face goes
		gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
	}
	gl.bindTexture(gl.TEXTURE_2D, null);
}
gl.bindFramebuffer(gl.FRAMEBUFFER, was[0]);
gl.viewport(...port);
gl.useProgram(was[1]);
gl.bindVertexArray(was[2]);
gl.clearColor(...clear, 0);
gl.blendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA);
for (const [k, v] of on) v ? gl.enable(k) : gl.disable(k);`)

// start makes the picture.
func (r *faceModelsRack) start() {
	gl, t := glctx.GL, &glctx.Types
	if !r.program.Truthy() {
		r.program, r.buffer, r.made = compileProgram(faceModelsVertex, faceModelsFragment), gl.Call("createFramebuffer"), js.Global().Get("Array").New()
		r.sent = map[int]bool{}
	}
	if r.texture.Truthy() {
		gl.Call("deleteTexture", r.texture)
	}
	r.side, r.texture = faceModelsSide, newClampedTexture()
	if r.larger {
		r.side *= 2
	}
	gl.Call("texStorage2D", t.Texture2D, 1, gl.Get("RGBA8"), r.side, r.side)
	was := gl.Call("getParameter", gl.Get("FRAMEBUFFER_BINDING"))
	gl.Call("bindFramebuffer", t.Framebuffer, r.buffer)
	gl.Call("framebufferTexture2D", t.Framebuffer, t.ColorAttachment0, t.Texture2D, r.texture, 0)
	gl.Call("bindFramebuffer", t.Framebuffer, was)
}

// more makes some of the models of the faces wanted that are still to be made, for a frame that took gap seconds.
func (r *faceModelsRack) more(wanted []int, gap float64) {
	pace := min(max(faceModelsPace, time.Duration(gap*faceModelsShare*float64(time.Second))), faceModelsMost)
	from := time.Now()
	for _, face := range wanted {
		model := face % len(FaceModels)
		if r.sent[model] {
			continue
		}
		if time.Since(from) >= pace {
			return
		}
		r.send(model, FaceFigureOf(FaceModels[model]))
		r.sent[model] = true
	}
}

// facedFirst are the places of faces, those most turned to the eye first.
func facedFirst(faces []videoFace, turn Turn) []int {
	near := make([]int, len(faces))
	for i := range near {
		near[i] = i
	}
	slices.SortFunc(near, func(a, b int) int {
		return cmp.Compare(turn.Of(faces[b].out)[2], turn.Of(faces[a].out)[2])
	})
	return near
}

// send gives the card the points of a model.
func (r *faceModelsRack) send(model int, f FaceFigure) {
	gl, t := glctx.GL, &glctx.Types
	kind := map[FigureKind]string{FigurePath: "LINE_STRIP", FigureLines: "LINES"}[f.Kind]
	if kind == "" {
		kind = "POINTS"
	}
	data := make([]float32, 0, 4*len(f.Points))
	for i, p := range f.Points {
		data = append(data, p[0], p[1], p[2], float32(i)/float32(len(f.Points)))
	}
	array := glctx.VertexArrayCreate()
	if len(data) > 0 {
		gl.Call("bindBuffer", t.ArrayBuffer, gl.Call("createBuffer"))
		gl.Call("bufferData", t.ArrayBuffer, glctx.SliceToTypedArray(data), t.StaticDraw)
		at := gl.Call("getAttribLocation", r.program, "aAt")
		gl.Call("enableVertexAttribArray", at)
		gl.Call("vertexAttribPointer", at, 4, t.Float, false, 0, 0)
	}
	r.made.SetIndex(model, map[string]any{"array": array, "count": len(f.Points), "kind": gl.Get(kind), "light": f.Light})
}

// drawn is the picture of them all for this frame.
func (r *faceModelsRack) drawn() js.Value {
	if r.was == frameNowMs && r.texture.Truthy() {
		return r.texture
	}
	gap := (frameNowMs - r.was) / 1000
	if !run.paused && gap < 1 {
		r.at += gap
	}
	r.was = frameNowMs
	s := videoSolidNow()
	sheet, turn := s.Sheet(), viewTurn()
	faces := s.faces(turn)
	if larger := r.seenLarge(faces, sheet, turn); larger != r.larger || !r.texture.Truthy() {
		r.larger = larger
		r.start()
	}
	r.nearest = facedFirst(faces, turn)
	if len(r.sent) < min(len(faces), len(FaceModels)) {
		r.more(r.nearest, gap)
	}
	var says []float32
	shown := FacesShown(len(faces), int(videoCubeKnob(VideoCubeStations)+0.5))
	stations := map[int]int{} // the station's place by its face, with one
	var near []int
	for _, i := range r.nearest {
		if shown[i].TV && turn.Of(faces[i].out)[2] > videoFaceAway {
			near = append(near, shown[i].Station)
		}
	}
	for i := range shown {
		if shown[i].TV {
			stations[i] = shown[i].Station
		}
	}
	films := js.Global().Get("Array").New()
	if len(stations) > 0 {
		faceStations.follow(near, len(stations))
	}
	for i := range faces {
		f := &faces[i]
		if s.Shatter <= 0 && s.Open <= 0 && turn.Of(f.out)[2] < videoFaceAway {
			continue
		}
		model := i % len(FaceModels)
		half, fits := [2]float64{1 / float64(sheet.Columns), 1 / float64(sheet.Rows)}, f.fits()
		x := 2*(float64(i%sheet.Columns)+0.5)/float64(sheet.Columns) - 1
		y := 1 - 2*(float64(i/sheet.Columns)+0.5)/float64(sheet.Rows)
		if at, tv := stations[i]; tv {
			if film := faceStations.on[at].picture(); film.Truthy() {
				films.Call("push", film, x, y, half[0], half[1])
				continue
			}
		}
		says = append(says, float32(model), float32(x), float32(y), float32(half[0]), float32(half[1]), float32(math.Mod(float64(model)*0.6180339887, 1)), float32(fits*faceModelsRoom))
	}
	var m []float32
	for column := range 3 {
		for row := range 3 {
			m = append(m, float32(turn[row][column]))
		}
	}
	if films.Length() > 0 && !r.films.Truthy() {
		r.films = compileProgram(faceFilmsVertex, faceFilmsFragment)
	}
	faceModelsPaint(glctx.GL, films, r.films, r.program, r.buffer, r.side, r.made, glctx.SliceToTypedArray(says), glctx.SliceToTypedArray(m), math.Mod(r.at/faceModelsLap, 1),
		[]any{gpu.vpX, gpu.vpY, gpu.vpW, gpu.vpH}, []any{style.bgColor[0], style.bgColor[1], style.bgColor[2]})
	return r.texture
}

// seenLarge reports whether the nearest face is seen larger than the small picture has it.
func (r *faceModelsRack) seenLarge(faces []videoFace, sheet VideoSheet, turn Turn) bool {
	near := 0
	for i := range faces {
		if turn.Of(faces[i].out)[2] > turn.Of(faces[near].out)[2] {
			near = i
		}
	}
	see := measureProject(float64(gpu.vpW), float64(gpu.vpH))
	mx, my, ok := see(measure.P(faces[near].mid))
	ux, uy, seen := see(measure.P(faces[near].at(0, 1)))
	least := 1.3 // no changing to and fro at the limit
	if r.larger {
		least = 1
	}
	return ok && seen && 2*math.Hypot(ux-mx, uy-my)*float64(sheet.Columns) > least*faceModelsSide
}
