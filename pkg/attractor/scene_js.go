//go:build js && wasm && !canvasonly

package attractor

// The scene player: a scene (docs/scenes.md) plays in the page as render
// --scene plays it, through the browser's own WebAssembly
// (scene.BrowserModule).
//
// The page draws one model, so it shows the scene's most visible layer
// (scene.ShownLayer): that layer's model and its controls are set on the rack
// as a hand would set them. The scene's own sound, its synth and its track,
// plays on the Mixer's SCENE columns, which a scene pins to the speakers and
// the rack's signal, so the models draw what is heard.
//
// The scene is run a little ahead of the audio clock (sceneLead), its sound
// scheduled for when it is due, and each frame's answer kept until then: the
// rack changes when the sound it was made for is heard, not when it was made.

import (
	"context"
	"fmt"
	"maps"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/frametrace"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

const (
	// sceneLead is how far ahead of what is heard the scene is run, in
	// seconds: room for a frame that comes late.
	sceneLead = 0.15
	// sceneChunk is the most samples one step of the scene stands for.
	sceneChunk = 1024
	// sceneCatchUp is the most a scene catches up on after a stall, in seconds.
	sceneCatchUp = 3.0
)

// scenePlayer is the scene playing, if one is.
type scenePlayer struct {
	cond   *scene.Conductor
	ctx    js.Value // the audio context, held through mixAcquire
	rate   int
	start  float64 // the context time the scene's first sample plays at
	made   int64   // samples the scene has been stepped through
	cut    bool    // the frame to come is the first of another model
	queue  []sceneMoment
	split  js.Value // the scene's sound, parted onto the SCENE columns
	set    map[string]string
	routes map[string]string
	words  scenekit.Caption // the scene's caption showing
	pose   [3]float64
	// capture is the capture's pins on the rack's two sides before a scene
	// with a sound of its own took them off, to put back when it stops.
	capture  [2]float32
	captured bool
	bar      js.Value
	note     js.Value
	funcs    []js.Func
	inputs   []js.Value // the bar's knob for each of the scene's controls, in its plan's order
	booted   bool
	loads    int // which load is the latest, so an earlier one that finishes late is dropped
	paused   bool
	sounding []sceneSound      // the scene's sound scheduled and not yet over
	keys     *sceneKeys        // the key editor, when it is open
	fx       *scenekit.Effects // the effects the scene last asked for, drawn by sceneFX
	trans    scene.TransitionTracker
	// images are the mask images of imagesOf, the scene they came from.
	images   *scene.MaskImages
	imagesOf *scene.Conductor
	// fadeIn and fadeOut are the context times the scene's crossfades in a
	// playlist start at: -Inf and +Inf outside one.
	fadeIn, fadeOut float64
	playlist        *scenePlaylist // the playlist playing, nil for one scene
	// rackRises is a scene that brings the panel up (scenerack_js.go).
	rackRises bool
	// waiting is that the first picture is up while the sound is locked.
	waiting bool
	// modelSwitchOn is the switch the layer's model has on, being one by a
	// name it had once (ModelNow), "" for none.
	modelSwitchOn string
}

// sceneMoment is a frame's answer and the context time its sound is heard at.
// sceneSound is a stretch of the scene's sound scheduled to play, and when it
// ends.
type sceneSound struct {
	src js.Value
	end float64
}

type sceneMoment struct {
	at  float64
	in  scenekit.In
	out scenekit.Out
}

var scenePlaying = scenePlayer{set: map[string]string{}, routes: map[string]string{}}

// tick runs the scene up to the audio clock and shows what is heard now.
// The render loop calls it every frame.
func (s *scenePlayer) tick() {
	if !s.booted {
		s.booted = true
		s.boot()
	}
	if s.cond == nil {
		return
	}
	if s.ctx.Get("state").String() != "running" {
		if s.rackRises {
			scenePanel.promptShow()
			if !s.waiting {
				s.waiting = true
				s.preview()
			}
		}
		s.say("click the page to start the sound")
		return
	}
	if s.waiting {
		s.waiting = false
		scenePanel.promptHide()
		s.restart()
	}
	now := s.ctx.Get("currentTime").Float()
	if s.rackOver(now) {
		return
	}
	if s.paused {
		s.keys.draw()
		s.say("paused")
		return
	}
	s.sounding = slices.DeleteFunc(s.sounding, func(o sceneSound) bool { return o.end < now })
	rate := float64(s.rate)
	// A late frame is caught up on, its sound played from where it has got
	// to, so the scene keeps the clock's time. After a long stall, a hidden
	// tab, it carries on from now instead.
	if behind := now - (s.start + float64(s.made)/rate); behind > sceneCatchUp {
		s.shift(behind)
	}
	if !s.playlistTick(now) {
		return
	}
	target := int64((now + s.lead() - s.start) * rate)
	for s.made < target {
		n := int(min(target-s.made, sceneChunk))
		at := s.start + float64(s.made)/rate
		l, r := s.heard(n)
		m, err := s.cond.Step(context.Background(), l, r, n)
		if err != nil {
			s.fail(err)
			return
		}
		s.play(m, n, at, now, s.fadeIn, s.fadeOut)
		s.rackKeysPlay(m.Out.Keys, at)
		s.queue = append(s.queue, sceneMoment{at: at, in: m.In, out: m.Out})
		s.made += int64(n)
	}
	due := -1
	for i, q := range s.queue {
		if q.at <= now {
			due = i
		}
	}
	if due >= 0 {
		s.showMoment(s.queue[due])
		s.queue = s.queue[due+1:]
	}
	s.keys.draw()
	s.say("")
}

// boot reads ?scene=, a scene or a playlist of them separated by commas,
// takes a scene dropped on the page, and gives the tools that drive the
// rack window.rackscene(url): play the scene at url, or a playlist of the
// URLs in an array, or stop with "", answering what plays.
func (s *scenePlayer) boot() {
	files := func(e js.Value) bool {
		dt := e.Get("dataTransfer")
		return dt.Truthy() && dt.Get("types").Call("includes", "Files").Bool()
	}
	dom.Doc.Call("addEventListener", "dragover", js.FuncOf(func(_ js.Value, a []js.Value) any {
		if files(a[0]) {
			a[0].Call("preventDefault")
		}
		return nil
	}))
	dom.Doc.Call("addEventListener", "drop", js.FuncOf(func(_ js.Value, a []js.Value) any {
		if !files(a[0]) {
			return nil
		}
		f := a[0].Get("dataTransfer").Get("files").Index(0)
		if !f.Truthy() {
			return nil
		}
		name := strings.ToLower(f.Get("name").String())
		if strings.HasSuffix(name, ".json") && s.cond != nil {
			// A sheet of keys, for the scene playing.
			a[0].Call("preventDefault")
			go s.loadKeys(f)
			return nil
		}
		if !strings.HasSuffix(name, ".wasm") {
			return nil
		}
		a[0].Call("preventDefault")
		go func() {
			ab, err := scene.Await(f.Call("arrayBuffer"))
			if err != nil {
				s.fail(err)
				return
			}
			s.load(f.Get("name").String(), arrayBytes(ab))
		}()
		return nil
	}))
	js.Global().Set("rackscene", js.FuncOf(func(_ js.Value, a []js.Value) any {
		switch {
		case len(a) > 0 && js.Global().Get("Array").Call("isArray", a[0]).Bool():
			// A playlist: rackscene(["a.wasm", "b.wasm"], {each, crossfade, transition}).
			var urls []string
			for i := range a[0].Length() {
				urls = append(urls, a[0].Index(i).String())
			}
			opt := func(name string) string {
				if len(a) < 2 || a[1].Type() != js.TypeObject || !a[1].Get(name).Truthy() {
					return ""
				}
				return a[1].Get(name).Call("toString").String()
			}
			go s.playlistURLLoad(strings.Join(urls, ","), opt("each"), opt("crossfade"), opt("transition"))
		case len(a) > 0 && a[0].Type() == js.TypeString:
			if u := a[0].String(); u != "" {
				go s.loadURL(u)
			} else {
				s.end()
			}
		}
		if s.cond == nil {
			return ""
		}
		return s.cond.Plan().Title
	}))
	if u := queryParam("scene"); u != "" {
		if strings.Contains(u, ",") {
			go s.playlistURLLoad(u, queryParam("each"), queryParam("crossfade"), queryParam("transition"))
		} else {
			go s.loadURL(u)
		}
	}
}

// playlistURLLoad plays the scenes at the URLs in urls, separated by
// commas, as a playlist with each, crossfade and transition as a link
// gives them.
func (s *scenePlayer) playlistURLLoad(urls, each, crossfade, transition string) {
	entries, e, c, tr, err := playlistURLs(urls, each, crossfade, transition)
	if err != nil {
		s.fail(err)
		return
	}
	s.playlistLoad(entries, e, c, tr)
}

// loadURL fetches the scene at u and plays it.
func (s *scenePlayer) loadURL(u string) {
	resp, err := scene.Await(js.Global().Call("fetch", u))
	if err == nil && !resp.Get("ok").Bool() {
		err = fmt.Errorf("%s: %s", u, resp.Get("statusText").String())
	}
	if err != nil {
		s.fail(err)
		return
	}
	ab, err := scene.Await(resp.Call("arrayBuffer"))
	if err != nil {
		s.fail(err)
		return
	}
	s.load(path.Base(u), arrayBytes(ab))
}

// load starts the scene in wasm, named name, in place of any playing.
func (s *scenePlayer) load(name string, wasm []byte) {
	s.stop()
	s.loads++
	if s.loadStart(name, wasm, s.loads) {
		s.rackPrepare()
	}
}

// loadStart starts the scene in wasm, named name, for load number mine,
// once whatever played is stopped. It is false when the scene did not
// start.
func (s *scenePlayer) loadStart(name string, wasm []byte, mine int) bool {
	ctx := mixAcquire()
	if !ctx.Truthy() {
		s.fail(fmt.Errorf("scene %s: no audio context to play it in", name))
		return false
	}
	rate := ctx.Get("sampleRate").Int()
	cond, err := sceneConductorMake(name, wasm, rate)
	if err != nil || mine != s.loads {
		mixRelease()
		if err != nil {
			s.fail(err)
		}
		return false
	}
	s.cond, s.ctx, s.rate = cond, ctx, rate
	s.split = ctx.Call("createChannelSplitter", 2)
	s.split.Call("connect", mixIn("scl"), 0)
	s.split.Call("connect", mixIn("scr"), 1)
	for _, p := range [][2]int{{mixSpkL, mixSrcIndex("scl")}, {mixSpkR, mixSrcIndex("scr")}, {mixRackL, mixSrcIndex("scl")}, {mixRackR, mixSrcIndex("scr")}} {
		mixSetPin(p[0], p[1], 1)
	}
	s.start = ctx.Get("currentTime").Float() + 0.05
	s.planApply(cond.Plan())
	return true
}

// sceneConductorMake starts the scene in wasm, named name, at rate.
func sceneConductorMake(name string, wasm []byte, rate int) (*scene.Conductor, error) {
	mod, err := scene.LoadInBrowser(name, wasm)
	if err != nil {
		return nil, err
	}
	win := js.Global()
	return scene.NewConductor(context.Background(), mod, scene.Options{
		Width: win.Get("innerWidth").Int(), Height: win.Get("innerHeight").Int(), Live: true,
		DecodeTrack: decodeSceneTrack(rate),
	}, rate, pageModels())
}

// planApply sets the rack up for a scene's plan: the capture off the
// rack's sides while the scene has a sound of its own, its background,
// and its bar.
func (s *scenePlayer) planApply(plan scenekit.Plan) {
	own := plan.Synth || plan.Track != nil
	cl, cr := mixSrcIndex("cl"), mixSrcIndex("cr")
	switch {
	case own && !s.captured:
		// A scene with a sound of its own is the rack's signal, as it is in a
		// render, and the microphone is not opened to hear the speakers.
		s.capture, s.captured = [2]float32{mixer.pin[mixRackL][cl], mixer.pin[mixRackR][cr]}, true
		mixSetPin(mixRackL, cl, 0)
		mixSetPin(mixRackR, cr, 0)
	case !own && s.captured:
		mixSetPin(mixRackL, cl, s.capture[0])
		mixSetPin(mixRackR, cr, s.capture[1])
		s.captured = false
	}
	if plan.Background != "" {
		rackSetControl("color-bg", plan.Background)
	}
	s.showBar(plan)
}

// shift moves the scene's clock, and the playlist's with it, delta
// seconds later.
func (s *scenePlayer) shift(delta float64) {
	s.start += delta
	s.fadeIn += delta
	s.fadeOut += delta
	if pl := s.playlist; pl != nil {
		pl.switchAt += delta
	}
}

// stop ends the scene playing, if one is.
func (s *scenePlayer) stop() {
	shd.sceneShader, shd.sceneSet = "", nil
	if s.cond != nil {
		s.split.Call("disconnect")
		mixSetPin(mixRackL, mixSrcIndex("scl"), 0)
		mixSetPin(mixRackR, mixSrcIndex("scr"), 0)
		if s.captured {
			mixSetPin(mixRackL, mixSrcIndex("cl"), s.capture[0])
			mixSetPin(mixRackR, mixSrcIndex("cr"), s.capture[1])
			s.captured = false
		}
		mixRelease()
	}
	s.hush()
	s.captionFollow(nil)
	s.keys.close()
	s.cond, s.queue, s.made, s.paused, s.keys, s.fx = nil, nil, 0, false, nil, nil
	s.rackRises, s.waiting = false, false
	s.trans, s.playlist = scene.TransitionTracker{}, nil
	s.fadeIn, s.fadeOut = math.Inf(-1), math.Inf(1)
	sceneTransition.stop()
	if s.modelSwitchOn != "" {
		rackSetControl(s.modelSwitchOn, "0")
		s.modelSwitchOn = ""
	}
	clear(s.set)
	clear(s.routes)
	if s.bar.Truthy() {
		s.bar.Call("remove")
		s.bar, s.note, s.inputs = js.Value{}, js.Value{}, nil
	}
	for _, f := range s.funcs {
		f.Release()
	}
	s.funcs = nil
}

// end is a hand stopping the scene, which leaves the panel up.
func (s *scenePlayer) end() {
	s.stop()
	scenePanel.raise()
}

// fail stops the scene and says why.
func (s *scenePlayer) fail(err error) {
	s.stop()
	scenePanel.raise()
	js.Global().Get("console").Call("warn", err.Error())
	s.showBar(scenekit.Plan{})
	s.say(err.Error())
}

// heard is n samples of what the rack captures, the scene's "in", or nil
// while there is no capture.
func (s *scenePlayer) heard(n int) (l, r []float32) {
	src := aud.source
	if src == nil || !src.Ready() {
		return nil, nil
	}
	l, r = make([]float32, n), make([]float32, n)
	src.TimeDomainStereo(l, r)
	return l, r
}

// play schedules the scene's own sound in m, n samples, to be heard at at,
// at its gain in a playlist that fades in at fadeIn and out at fadeOut;
// what is already past now is skipped.
func (s *scenePlayer) play(m scene.Moment, n int, at, now, fadeIn, fadeOut float64) {
	t, okT := m.Heard[scenekit.SoundTrack]
	y, okY := m.Heard[scenekit.SoundSynth]
	if (!okT && !okY) || at+float64(n)/float64(s.rate) <= now {
		return
	}
	buf := s.ctx.Call("createBuffer", 2, n, s.rate)
	for ch := range 2 {
		own := make([]float32, n)
		for i := range own {
			var v float32
			if okT {
				v += t[ch][i]
			}
			if okY {
				v += y[ch][i]
			}
			if s.playlist != nil {
				v *= float32(scene.SetVoiceGain(at+float64(i)/float64(s.rate), fadeIn, fadeOut, s.playlist.fade))
			}
			own[i] = max(-1, min(1, v))
		}
		f32 := js.Global().Get("Float32Array").New(n)
		js.CopyBytesToJS(js.Global().Get("Uint8Array").New(f32.Get("buffer")), glctx.Bytes(own))
		buf.Call("copyToChannel", f32, ch)
	}
	src := s.ctx.Call("createBufferSource")
	src.Set("buffer", buf)
	src.Call("connect", s.split)
	if at < now {
		src.Call("start", now, now-at)
		s.sounding = append(s.sounding, sceneSound{src: src, end: at + float64(n)/float64(s.rate)})
		return
	}
	src.Call("start", at)
	s.sounding = append(s.sounding, sceneSound{src: src, end: at + float64(n)/float64(s.rate)})
}

// showMoment shows the moment heard now, with the transition its answer
// starts or carries on. A transition starting keeps the canvas before the
// rack switches model.
func (s *scenePlayer) showMoment(q sceneMoment) {
	out, step, err := s.trans.Next(q.in, q.out)
	if err != nil {
		s.say(err.Error())
	}
	if step.Kind == scenekit.TransitionMask && step.Mask.Shape == scenekit.MaskImage {
		if s.images == nil || s.imagesOf != s.cond {
			cond := s.cond
			s.images = scene.MaskImagesNew(func(name string) ([]byte, error) { return cond.Asset(context.Background(), name) })
			s.imagesOf = cond
		}
		img, err := s.images.Image(step.Mask.Image)
		if err != nil {
			s.say(err.Error())
		}
		step.MaskImage = img
	}
	sceneTransition.follow(step, q.at)
	s.show(out)
}

// drawTransition lays the transition playing over the finished frame.
// The render loop calls it after the effects.
func (s *scenePlayer) drawTransition() {
	if s.cond == nil {
		return
	}
	sceneTransition.draw(s.ctx.Get("currentTime").Float())
}

// show puts the rack on the scene's shown layer: its model, then each
// control the scene has changed since it last said.
func (s *scenePlayer) show(out scenekit.Out) {
	s.fx = out.FX
	if s.rackRises {
		scenePanel.follow(out.RackUp)
	}
	s.captionFollow(out.Caption)
	i := scene.ShownLayer(out.Layers)
	if i < 0 {
		return
	}
	ly := out.Layers[i]
	ly.Model = s.modelNamed(ly.Model)
	opening.off = true
	came := ly.Model != "" && ly.Model != run.selectedMode
	if !s.modelShow(i, ly) {
		return
	}
	owed.withDeferredLayout("", func() { s.controlsShow(ly) })
	s.cut = s.cut || came
	if came && dynamics.HasFlow(ly.Model) {
		// As render frames it: the trail so far has another size each time.
		if reach := FlowFit(ly.Model, float64(view.ctl.zoom)); reach > 0 {
			view.fitTo(float32(reach))
		}
	}
	shd.sceneLayer(ly.Shader, ly.ShaderSet, s.cond)
	routed := false
	for _, id := range slices.Sorted(maps.Keys(ly.Route)) {
		spec := ly.Route[id]
		if s.routes[id] == spec {
			continue
		}
		s.routes[id] = spec
		m, ok := parseModRoute(sceneRouteSpec(spec))
		if !ok {
			s.say(fmt.Sprintf("route %s: %q is not source~bands~depth[~shape]", id, spec))
			continue
		}
		pmod.params[id] = m
		routed = true
	}
	if routed {
		syncAudioMod()
	}
	if p := ly.Pose; p != nil && *p != s.pose {
		s.pose = *p
		view.angleX, view.angleY, view.angleZ = float32(p[0]), float32(p[1]), float32(p[2])
		view.rebuildModelMatrix()
		view.updateModelMatrix()
		rotKnobs.update()
	}
}

// modelNamed is what a layer's model is called now. What makes one by an old
// name what it was is on for as long as it is the model.
func (s *scenePlayer) modelNamed(key string) string {
	now, on := ModelNow(key)
	if key == "" || on == s.modelSwitchOn {
		return now
	}
	if s.modelSwitchOn != "" {
		rackSetControl(s.modelSwitchOn, "0")
	}
	if on != "" {
		rackSetControl(on, "1")
	}
	s.modelSwitchOn = on
	return now
}

// modelShow puts the rack on layer i's model, and is false when it cannot.
func (s *scenePlayer) modelShow(i int, ly scenekit.Layer) bool {
	if ly.Model != "" && ly.Model != run.selectedMode {
		switchedAt := perfNowMS()
		grid.focusAll() // a layer's model is the rack's
		if p := rackSetControl("mode-select", ly.Model); p != "" {
			s.say(fmt.Sprintf("model %s: %s", ly.Model, p))
			return false
		}
		frameProbeTimed(switchedAt, frametrace.KindLayer, fmt.Sprintf("layer %d: %s at %.2f s", i, ly.Model, s.heardTime()))
		// A model's controls and routes are its own: what was set for the last
		// is set again.
		clear(s.set)
		clear(s.routes)
	}
	return true
}

// controlsShow sets each control the scene has changed since it last said.
func (s *scenePlayer) controlsShow(ly scenekit.Layer) {
	for _, id := range slices.Sorted(maps.Keys(ly.Set)) {
		if strings.HasPrefix(id, VideoControls) || controlspec.HandOnly(id) {
			continue
		}
		soundView.sceneSet(run.selectedMode, id)
		v, err := scene.ControlValue(ly.Set[id])
		if err != nil || s.set[id] == v {
			continue
		}
		s.set[id] = v
		id = controlspec.SceneID(id)
		paramGlide = true
		if p := rackSetControl(id, v); p != "" && p != rackNoControl {
			s.say(fmt.Sprintf("%s=%s: %s", id, v, p))
		}
		paramGlide = false
	}
}

// sceneRouteSpec is a scene's route with its source named as a link names
// it: a scene may name a source by the label on its column, as render does.
func sceneRouteSpec(spec string) string {
	src, rest, ok := strings.Cut(spec, "~")
	if !ok {
		return spec
	}
	for _, c := range ModChannels() {
		if c.Key == src {
			return c.Name + "~" + rest
		}
	}
	return spec
}

// captionFollow shows the scene's caption c, and takes the last one away.
func (s *scenePlayer) captionFollow(c *scenekit.Caption) {
	shown, fade, err := scene.CaptionOf(c)
	if err != nil {
		s.say(err.Error())
	}
	words := scenekit.Caption{Text: shown.Text, Position: shown.Position, Size: shown.Size}
	if fade >= 1 {
		words = scenekit.Caption{}
	}
	if words != s.words {
		s.words = words
		captionShow(scene.CaptionInRoom(racklink.Caption{Text: words.Text, Position: words.Position, Size: words.Size}, scenePanel.room()))
	}
	if words.Text != "" {
		captionBand().Get("style").Set("opacity", strconv.FormatFloat(1-fade, 'f', 2, 64))
	}
}

// showBar puts up the scene's bar: its title, a knob for each of its
// controls, and a stop.
func (s *scenePlayer) showBar(plan scenekit.Plan) {
	if s.bar.Truthy() {
		s.bar.Call("remove")
	}
	el := func(tag, text string) js.Value {
		e := dom.Doc.Call("createElement", tag)
		if text != "" {
			e.Set("textContent", text)
		}
		return e
	}
	on := func(e js.Value, kind string, f func(js.Value)) {
		fn := js.FuncOf(func(this js.Value, _ []js.Value) any { f(this); return nil })
		s.funcs = append(s.funcs, fn)
		e.Call("addEventListener", kind, fn)
	}
	s.bar, s.inputs = el("div", ""), nil
	s.bar.Set("className", "scene-bar")
	title := plan.Title
	if title == "" && s.cond != nil {
		title = s.cond.Source()
	}
	title = s.playlistTitle(title)
	if title != "" {
		s.bar.Call("appendChild", el("b", "▶ "+title))
	}
	for _, c := range plan.Controls {
		label := el("label", c.Label)
		if c.Label == "" {
			label.Set("textContent", c.Name)
		}
		name := c.Name
		var in js.Value
		switch c.Type {
		case scenekit.ControlChoice:
			in = el("select", "")
			for i, o := range c.Options {
				opt := el("option", o)
				opt.Set("value", strconv.Itoa(i))
				in.Call("appendChild", opt)
			}
			in.Set("value", strconv.Itoa(int(c.Default)))
		case scenekit.ControlToggle:
			in = el("input", "")
			in.Set("type", "checkbox")
			in.Set("checked", c.Default != 0)
		default:
			in = el("input", "")
			in.Set("type", "range")
			in.Set("min", c.Min)
			in.Set("max", c.Max)
			in.Set("step", math.Max((c.Max-c.Min)/200, 1e-6))
			in.Set("value", c.Default)
		}
		on(in, "input", func(e js.Value) {
			if s.cond == nil {
				return
			}
			v := e.Get("value").String()
			if c.Type == scenekit.ControlToggle {
				v = "0"
				if e.Get("checked").Bool() {
					v = "1"
				}
			}
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				s.turned(name, f)
			}
		})
		s.inputs = append(s.inputs, in)
		label.Call("appendChild", in)
		s.bar.Call("appendChild", label)
	}
	s.note = el("span", "")
	s.bar.Call("appendChild", s.note)
	if s.cond != nil && len(plan.Controls) > 0 {
		keys := el("button", "keys")
		keys.Set("title", "the key editor: the scene's controls as keyframes over its time")
		on(keys, "click", func(js.Value) { s.openKeys() })
		s.bar.Call("appendChild", keys)
	}
	stop := el("button", "✕")
	stop.Set("title", "stop the scene")
	on(stop, "click", func(js.Value) { s.end() })
	s.bar.Call("appendChild", stop)
	dom.Doc.Get("body").Call("appendChild", s.bar)
}

// say puts msg on the bar, once.
func (s *scenePlayer) say(msg string) {
	if s.note.Truthy() && s.note.Get("textContent").String() != msg {
		s.note.Set("textContent", msg)
	}
}

// pageModels are the models the rack can show, as its model select lists them.
func pageModels() []string {
	sel := dom.Doc.Call("getElementById", "mode-select")
	if !sel.Truthy() {
		return nil
	}
	opts := sel.Get("options")
	out := make([]string, 0, opts.Get("length").Int())
	for i := range opts.Get("length").Int() {
		out = append(out, opts.Index(i).Get("value").String())
	}
	return out
}

// decodeSceneTrack decodes a scene's track as the browser decodes audio,
// at rate.
func decodeSceneTrack(rate int) func([]byte) (l, r []float32, err error) {
	return func(b []byte) (l, r []float32, err error) {
		u8 := js.Global().Get("Uint8Array").New(len(b))
		js.CopyBytesToJS(u8, b)
		ac := js.Global().Get("OfflineAudioContext").New(2, 1, rate)
		buf, err := scene.Await(ac.Call("decodeAudioData", u8.Get("buffer")))
		if err != nil {
			return nil, nil, err
		}
		channel := func(i int) []float32 {
			f32 := buf.Call("getChannelData", min(i, buf.Get("numberOfChannels").Int()-1))
			out := make([]float32, f32.Get("length").Int())
			js.CopyBytesToGo(glctx.Bytes(out), js.Global().Get("Uint8Array").New(f32.Get("buffer"), f32.Get("byteOffset"), f32.Get("byteLength")))
			return out
		}
		return channel(0), channel(1), nil
	}
}

// arrayBytes copies an ArrayBuffer into Go.
func arrayBytes(ab js.Value) []byte {
	u8 := js.Global().Get("Uint8Array").New(ab)
	b := make([]byte, u8.Get("length").Int())
	js.CopyBytesToGo(b, u8)
	return b
}

// hush stops the scene's sound that is scheduled and not yet heard.
func (s *scenePlayer) hush() {
	for _, o := range s.sounding {
		o.src.Call("stop")
	}
	s.sounding = nil
}

// restart has the scene's next sample play just after now.
func (s *scenePlayer) restart() {
	sceneTransition.stop()
	s.hush()
	s.queue = nil
	s.shift(s.ctx.Get("currentTime").Float() + 0.05 - float64(s.made)/float64(s.rate) - s.start)
	s.playlistTailDrop()
}

// seek moves the scene to t seconds. Paused, the rack shows that moment.
func (s *scenePlayer) seek(t float64) {
	if s.cond == nil {
		return
	}
	s.cond.Seek(max(t, 0))
	s.restart()
	if s.paused {
		s.preview()
	}
}

// pause stops the scene where it is, or with false plays it on from there.
func (s *scenePlayer) pause(paused bool) {
	if s.cond == nil || paused == s.paused {
		return
	}
	s.paused = paused
	s.restart()
}

// preview shows the rack what the scene draws at its time, without moving
// on from it: for a paused scene whose time or keys were moved.
func (s *scenePlayer) preview() {
	t := s.cond.Time()
	m, err := s.cond.Step(context.Background(), nil, nil, s.rate/30)
	s.cond.Seek(t)
	if err != nil {
		s.fail(err)
		return
	}
	s.show(m.Out)
}

// turned turns the scene's control name to v from its knob, and has the key
// editor record it while it records.
func (s *scenePlayer) turned(name string, v float64) {
	was := s.cond.Controls()[name]
	if err := s.cond.SetControl(name, v); err != nil {
		return
	}
	if s.keys != nil && s.keys.recording {
		s.keys.record(name, s.cond.Controls()[name], was)
	}
}

// midiControl turns the scene's control i by a MIDI controller's value, 0
// to 127, through its knob on the bar. It is false with no such control.
func (s *scenePlayer) midiControl(i int, v127 float64) bool {
	if s.cond == nil || i < 0 || i >= len(s.inputs) {
		return false
	}
	c, in := s.cond.Plan().Controls[i], s.inputs[i]
	share := v127 / 127
	switch c.Type {
	case scenekit.ControlToggle:
		in.Set("checked", v127 >= 64)
	case scenekit.ControlChoice:
		in.Set("value", strconv.Itoa(int(math.Round(share*float64(max(len(c.Options)-1, 0))))))
	default:
		in.Set("value", c.Min+share*(c.Max-c.Min))
	}
	dom.Fire(in, "input")
	return true
}

// heardTime is the scene's time at what is heard now, which runs behind
// the time it has been stepped to. A loop's time goes round within it.
func (s *scenePlayer) heardTime() float64 {
	t := s.cond.Time()
	if !s.paused {
		ahead := s.start + float64(s.made)/float64(s.rate) - s.ctx.Get("currentTime").Float()
		t -= max(ahead, 0)
	}
	if n := s.cond.LoopSamples(); n > 0 {
		t = math.Mod(t, float64(n)/float64(s.rate))
	}
	return max(t, 0)
}

// cutPass draws the first frame of another model once unseen, so that the
// camera is fitted to it. That frame is held for as long as the change takes.
func (s *scenePlayer) cutPass() {
	if !s.cut {
		return
	}
	s.cut = false
	framing.whole = framing.whole || !dynamics.HasFlow(run.selectedMode) // a flow's is FlowFit's
	if len(viewRects()) > 1 {
		return
	}
	drawViewPasses(run.selectedMode)
	view.standNow()
	glctx.GL.Call("clear", glctx.Types.ColorDepthBufferBit)
}
