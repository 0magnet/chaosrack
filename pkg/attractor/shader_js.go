//go:build js && wasm && !canvasonly

package attractor

import (
	"context"
	"fmt"
	"image"
	"math"
	"path"
	"sort"
	"strings"
	"syscall/js"
	"time"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/frametrace"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/hearing"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/shader"
	"github.com/0magnet/chaosrack/pkg/shaderdraw"
)

// The Shader model on the page (shadermodel.go): drawn by pkg/shaderdraw on
// the page's WebGL 2 context, as the model or as the backdrop (BEHIND).

// shaderModel is the Shader model's knobs and what draws them.
type shaderModel struct {
	pickF, mixF, speedF float32
	knobF               [8]float32

	booted bool
	gl     *shaderdraw.WebGL
	drawer *shaderdraw.Drawer
	picked int // the picker position the drawer holds, -1 for none

	loaded     *shader.Program // the shader last loaded from a file or link
	loadedSeen bool            // the drawer has it

	sceneShader string             // the scene layer's Shader, as it last named it
	sceneSet    map[string]float64 // the scene layer's ShaderSet

	hearing          *hearing.Shader
	cursorL, cursorR int
	bufL, bufR       []float32
	heardAt          float64 // the frame the sound was last heard for
	frame            shader.Frame
	clock            float64

	pointer shader.Pointer // fed while the shader is the model
	live    ShaderLive     // its controls' motion and its script.js
	// notice says once what a newly loaded shader does without, over the
	// canvas until noticeUntil (ms).
	notice      string
	noticeUntil float64

	err     string
	drawnAt float64 // the frame it last drew in

	// skinTex is the square picture SKIN wears (skinTexture), skinSide on a
	// side, drawn by skinFB.
	skinTex, skinFB any
	skinSide        int
	overlay         js.Value
	overlayS        string
}

var shd = shaderModel{mixF: 1, speedF: 1, knobF: [8]float32{0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5}, picked: -1, cursorL: tapUnjoined, cursorR: tapUnjoined}

// shaderModelRegister puts the Shader model's generator and knobs in the
// registries, before the panel is built (Run).
func shaderModelRegister() {
	registerGenerate("shader", func() { shd.draw() })
	quietParams["shader-pick"] = true
	quietParams["shader-mix"] = true
	quietParams["shader-speed"] = true
	defs := []paramDef{
		{"shader-pick", "shdr", &shd.pickF, 0, 0, float32(len(shader.BundledNames)), 1},
		{"shader-mix", "mix", &shd.mixF, 1, 0, 1, 0.01},
		{"shader-speed", "spd", &shd.speedF, 1, 0, 4, 0.05},
	}
	for i, id := range ShaderKnobs {
		quietParams[id] = true
		defs = append(defs, paramDef{id, string(rune('a' + i)), &shd.knobF[i], 0.5, 0, 1, 0.005})
	}
	attractorParams["shader"] = defs
	paramLabels["shader-pick"] = ShaderPickNames()
}

// tick is the render loop's, every frame: the first time it takes shader
// files dropped on the page, ?shader= and window.rackshader, and after it
// takes the message down once nothing draws a shader.
func (m *shaderModel) tick() {
	if !m.booted {
		m.booted = true
		m.boot()
	}
	if m.overlayS != "" && frameNowMs-m.drawnAt > 500 {
		m.say("")
	}
}

// boot takes shader files dropped on the page, ?shader=<url>, and gives
// window.rackshader(url or carried name).
func (m *shaderModel) boot() {
	dom.Doc.Call("addEventListener", "drop", js.FuncOf(func(_ js.Value, a []js.Value) any {
		dt := a[0].Get("dataTransfer")
		if !dt.Truthy() || dt.Get("files").Get("length").Int() == 0 {
			return nil
		}
		// A dropped folder, an SSF scene, comes as an entry to read; the
		// items are gone once the event returns, so take them now.
		var folders []js.Value
		if items := dt.Get("items"); items.Truthy() {
			for i := range items.Get("length").Int() {
				it := items.Index(i)
				if it.Get("webkitGetAsEntry").Truthy() {
					if e := it.Call("webkitGetAsEntry"); e.Truthy() && e.Get("isDirectory").Bool() {
						folders = append(folders, e)
					}
				}
			}
		}
		files := map[string]js.Value{}
		for i := range dt.Get("files").Get("length").Int() {
			fi := dt.Get("files").Index(i)
			files[fi.Get("name").String()] = fi
		}
		name := shaderDropPick(files)
		if name == "" && len(folders) == 0 {
			return nil
		}
		if len(folders) == 0 && strings.HasSuffix(strings.ToLower(name), ".json") && name != "scene.json" && scenePlaying.cond != nil {
			return nil
		}
		a[0].Call("preventDefault")
		go func() {
			if len(folders) > 0 {
				files = map[string]js.Value{}
				if err := folderFiles(folders[0], "", files); err != nil {
					m.fail(err)
					return
				}
				if name = shaderDropPick(files); name == "" {
					m.fail(fmt.Errorf("%s: no shader in it", folders[0].Get("name").String()))
					return
				}
			}
			src, err := fileBytes(files[name])
			if err != nil {
				m.fail(err)
				return
			}
			beside := func(n string) ([]byte, error) {
				fi, ok := files[n]
				if !ok {
					return nil, fmt.Errorf("%s was not dropped with it", n)
				}
				return fileBytes(fi)
			}
			m.load(name, src, beside)
		}()
		return nil
	}))
	js.Global().Set("rackshader", js.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) > 0 && a[0].Type() == js.TypeString {
			go m.loadURL(a[0].String())
		}
		if p := m.drawer; p != nil && p.Program() != nil {
			return p.Program().Name
		}
		return ""
	}))
	if u := queryParam("shader"); u != "" {
		go m.loadURL(u)
	}
}

// shaderDropPick is which of the dropped files to load: an SSF scene's
// main.glsl or scene.json first, then any file the rack reads as a shader.
func shaderDropPick(files map[string]js.Value) string {
	for _, n := range []string{"main.glsl", "scene.json"} {
		if _, ok := files[n]; ok {
			return n
		}
	}
	var names []string
	for n := range files {
		if shader.Known(n) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

// folderFiles puts the files of a dropped folder entry, and of the
// folders in it, in files by their paths inside it.
func folderFiles(dir js.Value, prefix string, files map[string]js.Value) error {
	reader := dir.Call("createReader")
	for {
		entries, err := entryCall(reader, "readEntries")
		if err != nil {
			return err
		}
		if entries.Get("length").Int() == 0 {
			return nil
		}
		for i := range entries.Get("length").Int() {
			e := entries.Index(i)
			n := prefix + e.Get("name").String()
			if e.Get("isDirectory").Bool() {
				if len(files) < 256 {
					if err := folderFiles(e, n+"/", files); err != nil {
						return err
					}
				}
				continue
			}
			f, err := entryCall(e, "file")
			if err != nil {
				return err
			}
			files[n] = f
		}
	}
}

// entryCall calls a file system entry's method that answers through a
// callback, and waits for it.
func entryCall(v js.Value, method string) (js.Value, error) {
	type answer struct {
		v   js.Value
		err error
	}
	ch := make(chan answer, 1)
	var ok, fail js.Func
	ok = js.FuncOf(func(_ js.Value, a []js.Value) any {
		ch <- answer{v: a[0]}
		return nil
	})
	fail = js.FuncOf(func(_ js.Value, a []js.Value) any {
		ch <- answer{err: fmt.Errorf("%s: %s", method, a[0].Get("message").String())}
		return nil
	})
	v.Call(method, ok, fail)
	r := <-ch
	ok.Release()
	fail.Release()
	return r.v, r.err
}

// fileBytes is a dropped file's bytes.
func fileBytes(f js.Value) ([]byte, error) {
	buf, err := scene.Await(f.Call("arrayBuffer"))
	if err != nil {
		return nil, err
	}
	u8 := js.Global().Get("Uint8Array").New(buf)
	b := make([]byte, u8.Get("length").Int())
	js.CopyBytesToGo(b, u8)
	return b, nil
}

// fetchBytes is what is at u.
func fetchBytes(u string) ([]byte, error) {
	resp, err := scene.Await(js.Global().Call("fetch", u))
	if err == nil && !resp.Get("ok").Bool() {
		err = fmt.Errorf("%s: %s", u, resp.Get("statusText").String())
	}
	if err != nil {
		return nil, err
	}
	buf, err := scene.Await(resp.Call("arrayBuffer"))
	if err != nil {
		return nil, err
	}
	u8 := js.Global().Get("Uint8Array").New(buf)
	b := make([]byte, u8.Get("length").Int())
	js.CopyBytesToGo(b, u8)
	return b, nil
}

// loadURL loads the shader at u, or a carried one by its name, and the
// files beside it: an ISF file's vertex shader, an SSF scene's others. A
// link to an SSF scene's folder (ending in / or .synScene) loads its
// main.glsl.
func (m *shaderModel) loadURL(u string) {
	for i, n := range shader.BundledNames {
		if u == n {
			m.show()
			setParamSlider("shader-pick", float64(i))
			return
		}
	}
	if strings.HasSuffix(u, "/") || strings.HasSuffix(u, ".synScene") {
		u = strings.TrimSuffix(u, "/") + "/main.glsl"
	}
	src, err := fetchBytes(u)
	if err != nil {
		m.fail(err)
		return
	}
	name := path.Base(u)
	dir := u[:strings.LastIndex(u, "/")+1]
	beside := func(n string) ([]byte, error) { return fetchBytes(dir + n) }
	if strings.HasPrefix(u, "data:") {
		name = "link.fs" // a data: link has no name of its own
		beside = func(string) ([]byte, error) { return nil, fmt.Errorf("a data: link has nothing beside it") }
	}
	m.load(name, src, beside)
}

// load reads a shader file, with read giving the files beside it, and
// shows it, as the model unless it is the backdrop already.
func (m *shaderModel) load(name string, src []byte, read func(string) ([]byte, error)) {
	frameProbeEvent(frametrace.KindShader, "load "+name)
	p, err := shader.ParseReadingVertex(name, src, read)
	if err != nil {
		m.fail(err)
		return
	}
	m.loaded, m.loadedSeen = p, false
	for _, n := range p.Notes {
		js.Global().Get("console").Call("info", "shader "+name+": "+n)
	}
	if len(p.Notes) > 0 {
		m.notice, m.noticeUntil = p.Name+": "+strings.Join(p.Notes, "; "), frameNowMs+8000
	}
	m.show()
	setParamSlider("shader-pick", float64(len(shader.BundledNames)))
}

// show puts the Shader model up, unless a shader is the backdrop or the
// skin.
func (m *shaderModel) show() {
	if bgVisual != "shader" && skin.source != "shader" && run.selectedMode != "shader" {
		rackSetControl("mode-select", "shader")
	}
}

// fail says why a shader did not load.
func (m *shaderModel) fail(err error) {
	js.Global().Get("console").Call("warn", err.Error())
	m.err = err.Error()
	m.say(m.err)
}

// program is the program the picker is on: a carried one, or the loaded.
func (m *shaderModel) program(pick int) (*shader.Program, error) {
	if pick < len(shader.BundledNames) {
		return shader.Bundled(shader.BundledNames[pick])
	}
	if m.loaded == nil {
		return nil, fmt.Errorf("no shader file loaded: drop a .fs, .glsl, .frag, a Shadertoy .json or a Synesthesia scene (its folder or a .zip) on the page")
	}
	return m.loaded, nil
}

// sync gives the drawer the program the picker is on, and puts the knobs
// at its defaults with its controls' names.
func (m *shaderModel) sync() {
	pick := clampIndex(int(m.pickF+0.5), len(shader.BundledNames)+1)
	fileNew := pick == len(shader.BundledNames) && !m.loadedSeen
	if pick == m.picked && !fileNew {
		return
	}
	m.picked = pick
	if pick == len(shader.BundledNames) {
		m.loadedSeen = true
	}
	p, err := m.program(pick)
	if err == nil {
		err = m.drawer.ProgramSet(p)
	}
	if err != nil {
		m.err = err.Error()
		js.Global().Get("console").Call("warn", m.err)
		return
	}
	m.err = ""
	m.clock, m.frame.Index = 0, 0
	defs, labels := ShaderKnobDefaults(p)
	for i, id := range ShaderKnobs {
		setParamSlider(id, defs[i])
		shaderKnobLabel(id, labels[i], string(rune('a'+i)))
	}
}

// shaderKnobLabel writes a knob's label: its control's name, or its own
// letter where no control has it.
func shaderKnobLabel(id, label, letter string) {
	el := dom.Doc.Call("getElementById", id)
	if !el.Truthy() {
		return
	}
	cell := el.Get("parentElement")
	if !cell.Truthy() {
		return
	}
	lbl := cell.Call("querySelector", ".u-lbl")
	if !lbl.Truthy() {
		return
	}
	label = strings.TrimSpace(label)
	if label == "" {
		label = letter
	}
	if len(label) > 6 {
		label = label[:6]
	}
	lbl.Set("textContent", label)
	// The bank shows it on the dot display before it (programLegends).
	if d := lbl.Get("previousElementSibling"); d.Truthy() && d.Get("classList").Call("contains", "dmdwin").Bool() {
		setDotText(d, label)
	}
}

// hear takes in the sound since the last frame, once a frame.
func (m *shaderModel) hear() {
	if m.heardAt == frameNowMs {
		return
	}
	dt := 1.0 / 60
	if m.heardAt > 0 {
		dt = min(max((frameNowMs-m.heardAt)/1000, 0), 0.25)
	}
	m.heardAt = frameNowMs
	aud.ensureAudioSource()
	rate := 48000
	if r := aud.activeAudioSource().SampleRate(); r > 0 {
		rate = r
	}
	if m.hearing == nil || m.frame.SampleRate != float64(rate) {
		m.hearing = hearing.NewShader(rate)
		m.bufL, m.bufR = make([]float32, 8192), make([]float32, 8192)
	}
	nl := tap.readChan(&m.cursorL, m.bufL, tapLeft)
	nr := tap.readChan(&m.cursorR, m.bufR, tapRight)
	n := min(nl, nr)
	m.frame.Sound = m.hearing.Hear(m.bufL[:n], m.bufR[:n], dt)
	m.frame.SampleRate = float64(rate)
	m.clock += dt * float64(m.speedF)
	m.frame.Time, m.frame.TimeDelta = m.clock, dt*float64(m.speedF)
	m.frame.Index++
	now := time.Now()
	y, mo, d := now.Date()
	secs := float64(now.Hour()*3600+now.Minute()*60+now.Second()) + float64(now.Nanosecond())/1e9
	m.frame.Date = [4]float64{float64(y), float64(mo - 1), float64(d), secs}
}

// draw draws the shader over the viewport the page has bound: the whole
// model, or the backdrop behind it.
func (m *shaderModel) draw() {
	m.drawerMake()
	// Filled before the drawer binds anything, as filling binds it.
	cam.texture()
	m.gl.Begin()
	defer m.gl.End()
	w, h := m.gl.Size()
	m.frameDraw(nil, w, h)
}

// webglTimed is the page's WebGL with each program it makes recorded in
// smoothness_probe's timeline, with how long it took to compile.
type webglTimed struct{ *shaderdraw.WebGL }

func (w webglTimed) ProgramNew(fragment string) (any, string, bool) {
	defer frameProbeTimed(perfNowMS(), frametrace.KindShader, "compile")
	return w.WebGL.ProgramNew(fragment)
}

// drawerMake makes the drawer on the page's context, the first time.
func (m *shaderModel) drawerMake() {
	if m.gl != nil {
		return
	}
	m.gl = shaderdraw.NewWebGL(glctx.GL)
	m.drawer = shaderdraw.New(webglTimed{m.gl})
	m.drawer.Camera = func() (any, image.Point, bool) {
		if !cam.tex.Truthy() || cam.texAt != frameNowMs {
			return nil, image.Point{}, false
		}
		w, h := cam.size()
		return cam.tex, image.Pt(w, h), true
	}
}

// frameDraw draws a new frame into out, w by h, nil for the viewport Begin
// kept, and reports whether it drew.
func (m *shaderModel) frameDraw(out any, w, h int) bool {
	m.drawnAt = frameNowMs
	m.sync()
	m.hear()
	p := m.drawer.Program()
	if p == nil {
		m.say(m.err)
		return false
	}
	knobs := make([]float64, len(m.knobF))
	for i, v := range m.knobF {
		knobs[i] = float64(v)
	}
	m.frame.Mouse = m.pointer.Mouse()
	m.frame.Values = ShaderKnobValues(p, knobs)
	ShaderValuesSet(p, m.frame.Values, m.sceneSet)
	turned, says := m.live.ShaderStep(p, &m.frame, m.frame.TimeDelta)
	for k, v := range turned {
		setParamSlider(ShaderKnobs[k], v)
	}
	for _, s := range says {
		js.Global().Get("console").Call("info", "shader "+p.Name+": "+s)
	}
	if m.live.Failed() != "" {
		m.err = m.live.Failed()
	}
	drew := true
	if err := m.drawer.Draw(&m.frame, out, w, h, math.Max(float64(m.mixF), 0)); err != nil {
		m.err, drew = err.Error(), false
	}
	msg := m.err
	if msg == "" && frameNowMs < m.noticeUntil {
		msg = m.notice
	}
	m.say(msg)
	return drew
}

// skinTexture is the shader's newest frame as a square picture for SKIN,
// so a cube's face takes it whole: drawn now, or copied from the frame
// BEHIND drew this frame, as a shader that keeps its last frame runs once.
func (m *shaderModel) skinTexture() (js.Value, bool) {
	m.drawerMake()
	cam.texture()
	m.gl.Begin()
	defer m.gl.End()
	n := shaderdraw.SkinSide(m.gl.Size())
	if m.skinSide != n {
		if m.skinFB != nil {
			m.gl.FramebufferDelete(m.skinFB)
		}
		if m.skinTex != nil {
			m.gl.TextureDelete(m.skinTex)
		}
		m.skinTex = m.gl.TextureNew(n, n, false)
		m.skinFB = m.gl.FramebufferNew(m.skinTex)
		m.skinSide = n
	}
	if m.skinFB == nil {
		return js.Undefined(), false
	}
	if m.drawnAt == frameNowMs && m.drawer.Program() != nil {
		m.drawer.FrameCopy(m.skinFB, n, n, math.Max(float64(m.mixF), 0))
	} else if !m.frameDraw(m.skinFB, n, n) {
		return js.Undefined(), false
	}
	return m.skinTex.(js.Value), true
}

// say shows msg over the canvas, or takes it down for "".
func (m *shaderModel) say(msg string) {
	if msg == m.overlayS {
		return
	}
	m.overlayS = msg
	if !m.overlay.Truthy() {
		if msg == "" {
			return
		}
		o := dom.Doc.Call("createElement", "pre")
		o.Set("id", "shader-status")
		st := o.Get("style")
		for k, v := range map[string]string{
			"position": "fixed", "top": "60px", "left": "50%", "transform": "translateX(-50%)",
			"max-width": "80vw", "max-height": "50vh", "overflow": "auto", "margin": "0",
			"padding": "8px 14px", "background": "rgba(0,0,0,0.8)", "color": "#f88",
			"font-family": "monospace", "font-size": "12px", "white-space": "pre-wrap",
			"border": "1px solid #844", "border-radius": "4px", "z-index": "var(--z-status)",
		} {
			st.Set(k, v)
		}
		dom.Body.Call("appendChild", o)
		m.overlay = o
	}
	m.overlay.Set("textContent", msg)
	if msg == "" {
		m.overlay.Get("style").Set("display", "none")
	} else {
		m.overlay.Get("style").Set("display", "block")
	}
}

// sceneLayer takes a scene layer's Shader and ShaderSet (scenekit.Layer):
// a carried shader by name, or one in the scene's assets, put on SHDR
// without changing the model, so "bg-visual" can hold it behind another.
func (m *shaderModel) sceneLayer(name string, set map[string]float64, cond *scene.Conductor) {
	m.sceneSet = set
	if name == "" || name == m.sceneShader {
		return
	}
	m.sceneShader = name
	frameProbeEvent(frametrace.KindLayer, "shader "+name)
	for i, n := range shader.BundledNames {
		if name == n {
			setParamSlider("shader-pick", float64(i))
			return
		}
	}
	go func() {
		src, err := cond.Asset(context.Background(), name)
		if err == nil {
			var p *shader.Program
			beside := func(n string) ([]byte, error) { return cond.Asset(context.Background(), n) }
			if p, err = shader.ParseReadingVertex(name, src, beside); err == nil {
				m.loaded, m.loadedSeen = p, false
				setParamSlider("shader-pick", float64(len(shader.BundledNames)))
				return
			}
		}
		m.fail(fmt.Errorf("scene shader %s: %w", name, err))
	}()
}

// pointerAt is the pointer at clientX, clientY in the pixels of the
// viewport the shader last drew in, from its bottom left, and that size.
func (m *shaderModel) pointerAt(clientX, clientY float64) (x, y, w, h float64) {
	cv := glctx.GL.Get("canvas")
	if m.gl == nil || !cv.Truthy() {
		return 0, 0, 0, 0
	}
	r := cv.Call("getBoundingClientRect")
	rw, rh := r.Get("width").Float(), r.Get("height").Float()
	if rw <= 0 || rh <= 0 {
		return 0, 0, 0, 0
	}
	vx, vy, vw, vh := m.gl.Viewport()
	px := (clientX - r.Get("left").Float()) * cv.Get("width").Float() / rw
	py := (r.Get("bottom").Float() - clientY) * cv.Get("height").Float() / rh
	return px - float64(vx), py - float64(vy), float64(vw), float64(vh)
}

// pointerPress takes a press on the model while the shader is the model,
// reporting whether it did; behind another model the press turns that.
func (m *shaderModel) pointerPress(clientX, clientY float64) bool {
	if run.selectedMode != "shader" {
		return false
	}
	m.pointer.Press(m.pointerAt(clientX, clientY))
	m.pointerKnobs()
	return true
}

// pointerDrag follows a pointer the shader took the press of, letting it
// go once no button is held, and reports whether it was the shader's.
func (m *shaderModel) pointerDrag(clientX, clientY float64, held bool) bool {
	if !m.pointer.Pressed() {
		return false
	}
	if !held {
		m.pointer.Release()
		return true
	}
	m.pointer.Move(m.pointerAt(clientX, clientY))
	m.pointerKnobs()
	return true
}

// pointerDragTouch is pointerDrag for the first of touches.
func (m *shaderModel) pointerDragTouch(touches js.Value) bool {
	if touches.Get("length").Int() == 0 {
		return false
	}
	t := touches.Index(0)
	return m.pointerDrag(t.Get("clientX").Float(), t.Get("clientY").Float(), true)
}

// pointerRelease lets the press go.
func (m *shaderModel) pointerRelease() { m.pointer.Release() }

// pointerKnobs puts the knobs of the shader's first point where the
// pointer is.
func (m *shaderModel) pointerKnobs() {
	if m.drawer == nil || m.drawer.Program() == nil {
		return
	}
	if kx, ky, x, y, ok := m.pointer.PointKnobs(m.drawer.Program().Controls); ok {
		setParamSlider(ShaderKnobs[kx], x)
		setParamSlider(ShaderKnobs[ky], y)
	}
}

// feedbackClear blackens the shader's kept frames and its SKIN picture.
func (m *shaderModel) feedbackClear() {
	if m.drawer == nil {
		return
	}
	m.gl.Begin()
	defer m.gl.End()
	m.drawer.FeedbackClear()
	if m.skinFB != nil {
		m.gl.DrawInto(m.skinFB, m.skinSide, m.skinSide)
		m.gl.Clear()
	}
}
