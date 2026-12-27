//go:build js && wasm && !canvasonly

package attractor

import (
	"regexp"
	"slices"
	"strings"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/shader"
)

// linkDocumentJS is a document of the elements added to it, which hold a
// value and take events as a browser's do: a range input keeps to its range,
// and a select to its options.
const linkDocumentJS = `
const els = new Map();
const add = (id, tag) => {
  const e = new EventTarget();
  e.id = id; e.tagName = tag;
  e.getAttribute = () => null;
  els.set(id, e);
  return e;
};
return {
  els,
  getElementById: (id) => els.get(id) || null,
  querySelector: () => null,
  querySelectorAll: () => [],
  input(id, value, checked) {
    const e = add(id, "INPUT");
    e.value = value; e.checked = checked;
    return e;
  },
  range(id, lo, hi, value) {
    const e = add(id, "INPUT");
    let v = value;
    Object.defineProperty(e, "value", {
      get: () => String(v),
      set: (s) => { const n = Number(s); v = Number.isFinite(n) ? Math.min(hi, Math.max(lo, n)) : (lo + hi) / 2; },
    });
    return e;
  },
  select(id, options, at) {
    const e = add(id, "SELECT");
    e.options = options.map((value) => ({value}));
    e.selectedIndex = at;
    Object.defineProperty(e, "value", {
      get: () => e.selectedIndex < 0 ? "" : options[e.selectedIndex],
      set: (s) => { e.selectedIndex = options.indexOf(String(s)); },
    });
    return e;
  },
};`

// linkDocument puts a document of linkDocumentJS's in for the test.
func linkDocument(t *testing.T) js.Value {
	t.Helper()
	d := js.Global().Get("Function").New(linkDocumentJS).Invoke()
	was := dom.Swap(d)
	place := js.Global().Get("location")
	js.Global().Set("location", map[string]any{"search": "", "hash": ""})
	t.Cleanup(func() { dom.Swap(was); js.Global().Set("location", place) })
	return d
}

// linkSelect is a selector of the panel's registry, linked under key.
func linkSelect(t *testing.T, d js.Value, id, key string, options []any, def string) *Control {
	t.Helper()
	was := builtControls
	t.Cleanup(func() { builtControls = was })
	c := &Control{sel: d.Call("select", id, options, 0), selDef: def, permaKey: key}
	builtControls = append(builtControls[:len(builtControls):len(builtControls)], c)
	return c
}

// A saved synth preset may have any name, and a link carries it whole: a
// space in it was lost, and an & ended it and set another control. A link
// written before names were escaped is read too.
func TestALinkCarriesASavedPresetsName(t *testing.T) {
	names := []any{"piano", "user:My Pad", "user:A&rx=1", "user:50%", "user:a+b", "user:%41", "user:Ünï"}
	c := linkSelect(t, linkDocument(t), "syn-preset", "yz", names, "piano")
	pe := &permalinkState{hashPinnedSpin: map[string]string{}}
	for _, name := range names[1:] {
		c.sel.Set("value", name)
		link := pe.serializeState()
		c.sel.Set("value", "piano")
		pe.applyStateFrom("#" + link)
		if got := c.sel.Get("value").String(); got != name || len(pe.hashPinnedSpin) > 0 {
			t.Errorf("%s restored %q from %s, pinning %v", name, got, link, pe.hashPinnedSpin)
		}
	}
	for link, want := range map[string]string{
		"yz=user:My%20Pad": "user:My Pad", "yz=user:My Pad": "user:My Pad",
		"yz=user:50%": "user:50%", "yz=user:a+b": "user:a+b", "yz=user:%41": "user:%41",
	} {
		c.sel.Set("value", "piano")
		pe.applyStateFrom("#lorenz&" + link)
		if got := c.sel.Get("value").String(); got != want {
			t.Errorf("%s restored %q, want %q", link, got, want)
		}
	}
}

// linkBuiltInGo reports whether switch id is not in the markup: the Player's,
// the Looper's, Wander's, the Voice module's and the Effects bay's are built
// with their modules.
func linkBuiltInGo(id string) bool {
	return slices.ContainsFunc(moduleSwitches(), func(s ModuleSwitch) bool { return s.ID == id })
}

// linkMarkupControls are the controls permaCtls names, as the panel's markup
// has them.
func linkMarkupControls(t *testing.T, d js.Value) {
	t.Helper()
	tag := regexp.MustCompile(`(?s)<(input|select)\b([^>]*)>(?:(.*?)</select>)?`)
	option := regexp.MustCompile(`<option value="([^"]*)"([^>]*)>`)
	attr := func(s, name string) string {
		if m := regexp.MustCompile(`\b` + name + `="([^"]*)"`).FindStringSubmatch(s); m != nil {
			return m[1]
		}
		return ""
	}
	for _, c := range permaCtls {
		if linkBuiltInGo(c.id) {
			d.Call("input", c.id, "", false)
			continue
		}
		at := strings.Index(controlsBody, `id="`+c.id+`"`)
		m := tag.FindStringSubmatch(controlsBody[strings.LastIndex(controlsBody[:at], "<"):])
		if m == nil {
			t.Fatalf("no markup for %s", c.id)
		}
		if m[1] == "input" {
			d.Call("input", c.id, attr(m[2], "value"), strings.Contains(m[2], " checked"))
			continue
		}
		var values []any
		chosen := 0
		for i, o := range option.FindAllStringSubmatch(m[3], -1) {
			values = append(values, o[1])
			if strings.Contains(o[2], " selected") {
				chosen = i
			}
		}
		if len(values) < 2 { // filled for the model or the grid as the page runs
			values = []any{"0", "1", "2"}
		}
		d.Call("select", c.id, values, chosen)
	}
}

// linkParams are every parameter a control sets under mode, each with a
// control that sets it.
func linkParams(d js.Value, mode string) []paramDef {
	params := slices.Clone(attractorParams[mode])
	for _, m := range homedModules {
		for _, p := range m.params() {
			if !slices.ContainsFunc(params, func(o paramDef) bool { return o.ID == p.ID }) {
				params = append(params, p)
			}
		}
	}
	params = append(params, modelOutParams...)
	for _, p := range params {
		el := d.Call("range", p.ID, p.Min, p.Max, p.Def)
		dom.On(el, "input", func(js.Value, []js.Value) any {
			*p.Value = float32(parseOr0(el.Get("value").String()))
			return nil
		})
	}
	return params
}

// linkOther is a value of p's range that is not its default, on its step.
func linkOther(p paramDef) float32 {
	if v := p.Min + p.Step; v != p.Def && v <= p.Max {
		return v
	}
	return p.Max
}

// Every parameter of every model comes back from a link as it was set, but
// those a link leaves out on purpose.
func TestALinkCarriesEveryParameter(t *testing.T) {
	was := run.selectedMode
	defer func() { run.selectedMode = was }()
	for mode := range attractorParams {
		run.selectedMode = mode
		params := linkParams(linkDocument(t), mode)
		for _, p := range params {
			*p.Value = linkOther(p)
		}
		link := perma.serializeState()
		for _, p := range params {
			*p.Value = p.Def
		}
		perma.applyStateFrom("#" + link)
		for _, p := range params {
			want := linkOther(p)
			if linkSkippedParams[p.ID] {
				want = p.Def
			}
			if d := *p.Value - want; d > 1e-5*max(1, want, -want) || -d > 1e-5*max(1, want, -want) {
				t.Errorf("%s: %s was set to %v and came back %v", mode, p.ID, want, *p.Value)
			}
			*p.Value = p.Def
		}
	}
}

// Every control of the panel's markup that has a link key comes back from a
// link as it was set.
func TestALinkCarriesEveryMarkupControl(t *testing.T) {
	d := linkDocument(t)
	linkMarkupControls(t, d)
	pe := &permalinkState{hashPinnedSpin: map[string]string{}}
	pe.capturePermaDefaults()
	set := map[string]string{}
	value := func(c permaCtl) string { return ctlValue(c, d.Call("getElementById", c.id)) }
	for _, c := range permaCtls {
		if EffectName(c.id) {
			continue // its knob is in the link (effectpanel_test.go)
		}
		el := d.Call("getElementById", c.id)
		switch {
		case c.check:
			el.Set("checked", !el.Get("checked").Bool())
		case isColorKey(c.key):
			el.Set("value", "#123456")
		default:
			el.Set("selectedIndex", (el.Get("selectedIndex").Int()+1)%el.Get("options").Length())
		}
		set[c.id] = value(c)
	}
	link := pe.serializeState()
	linkMarkupControls(t, d)
	pe.applyStateFrom("#" + link)
	for _, c := range permaCtls {
		if EffectName(c.id) {
			continue // its knob is in the link (effectpanel_test.go)
		}
		if got := value(c); got != set[c.id] {
			t.Errorf("%s (%s) was set to %q and came back %q from %s", c.id, c.key, set[c.id], got, link)
		}
	}
}

// A shader's pick, mix and speed are in the link whether it is the model or
// behind it. One dropped on the page is not: nobody else has the file.
func TestALinkCarriesTheShader(t *testing.T) {
	was, wasBehind := run.selectedMode, bgVisual
	defer func(off bool) { opening.off = off }(opening.off)
	opening.off = true
	defer func() { run.selectedMode, bgVisual, shd.pickF, shd.mixF = was, wasBehind, 0, 1 }()
	for _, c := range []struct {
		mode, behind string
		pick         float32
		want         string
	}{
		{"shader", "", 3, "shader&p.pick=3&p.mix=0.5"},
		{"lorenz", "shader", 3, "lorenz&p.shader-pick=3&p.shader-mix=0.5"},
		{"lorenz", "", 3, "lorenz"},
		{"shader", "", float32(len(shader.BundledNames)), "shader&p.mix=0.5"},
	} {
		run.selectedMode, bgVisual, shd.pickF, shd.mixF = c.mode, c.behind, c.pick, 0.5
		linkDocument(t)
		if got := perma.serializeState(); got != c.want {
			t.Errorf("%+v is written %s", c, got)
		}
	}
}

// A link that gives a pose and no ar= stops the page's auto-rotate, and one
// with ar= does as it says.
func TestALinkedPoseStopsAutoRotate(t *testing.T) {
	linkDocument(t).Call("input", "auto-rotate", "", true)
	auto, x, y, z := view.ctl.autoRotate, view.angleX, view.angleY, view.angleZ
	defer func() { view.ctl.autoRotate, view.angleX, view.angleY, view.angleZ = auto, x, y, z }()
	for link, want := range map[string]bool{
		"#harmony&rot=20,30,0":      false,
		"#harmony&ar=1&rot=20,30,0": true,
		"#harmony&rot=20,30,0&ar=1": true,
		"#harmony&rot=20,30,0&ar=0": false,
		"#harmony&lw=2":             true,
	} {
		view.ctl.autoRotate = true
		(&permalinkState{hashPinnedSpin: map[string]string{}}).applyStateFrom(link)
		if view.ctl.autoRotate != want {
			t.Errorf("%s leaves auto-rotate %v, want %v", link, view.ctl.autoRotate, want)
		}
	}
}

// A model that comes up face-on comes up still, so its link says when it was
// turning, and says nothing when it was not.
func TestALinkSaysAFlatModelTurns(t *testing.T) {
	was, auto := run.selectedMode, view.ctl.autoRotate
	defer func() { run.selectedMode, view.ctl.autoRotate = was, auto }()
	for _, c := range []struct {
		mode    string
		turning bool
		want    string
	}{
		{"spectrogram", true, "spectrogram&ar=1"}, {"spectrogram", false, "spectrogram"},
		{"bifurcation", true, "bifurcation&ar=1"}, {"bifurcation", false, "bifurcation"},
		{"lorenz", true, "lorenz"}, {"lorenz", false, "lorenz&ar=0"},
	} {
		linkDocument(t).Call("input", "auto-rotate", "", true)
		pe := &permalinkState{hashPinnedSpin: map[string]string{}}
		pe.capturePermaDefaults()
		run.selectedMode = c.mode
		setAutoRotate(c.turning)
		// Whether it is in its opening view is another field.
		if got := strings.TrimSuffix(pe.serializeState(), "&"+LinkOpening+"=1"); got != c.want {
			t.Errorf("%s turning %v is written %s", c.mode, c.turning, got)
		}
		// At boot the model is squared up after the link is applied.
		pe.applyStateFrom("#" + c.want)
		if opensStill(c.mode) {
			setAutoRotate(false)
			pe.viewReapply()
		}
		if view.ctl.autoRotate != c.turning {
			t.Errorf("%s left auto-rotate %v", c.want, view.ctl.autoRotate)
		}
	}
}

// What the bifurcation diagram sweeps is in its link, with the flow it is of
// and that flow's other constants.
func TestALinkCarriesTheSweep(t *testing.T) {
	was, flow, idx, off := run.selectedMode, bif.lastFlowMode, bif.paramIdx, opening.off
	defer func() {
		run.selectedMode, bif.lastFlowMode, bif.paramIdx, opening.off = was, flow, idx, off
	}()
	opening.off = true // else the link says it is the opening view
	linkDocument(t)
	a := attractorParams["rossler"][0]
	for _, p := range attractorParams["rossler"] {
		if p.ID == "rossler-a" {
			a = p
		}
	}
	defer func() { *a.Value = a.Def }()
	run.selectedMode, *a.Value = "bifurcation", 0.3
	_, at, _ := BifSweepOf("rossler-c")
	bif.lastFlowMode, bif.paramIdx = "rossler", at
	link := perma.serializeState()
	if want := "bifurcation&bfs=rossler-c&p.rossler-a=0.3"; link != want {
		t.Errorf("written %s, want %s", link, want)
	}
	*a.Value = a.Def
	linkOnlyReset()
	if got := perma.serializeState(); got != "bifurcation" {
		t.Errorf("reset, it is written %s", got)
	}
	perma.applyStateFrom("#" + link)
	if bif.lastFlowMode != "rossler" || bif.paramIdx != at || *a.Value != 0.3 {
		t.Errorf("came back sweeping %s %d with a=%v", bif.lastFlowMode, bif.paramIdx, *a.Value)
	}
}

// A link to the Sound Tube always says its LOOK: one that does not was made
// when the tube was solid.
func TestALinkSaysTheSoundTubesLook(t *testing.T) {
	was := run.selectedMode
	win, look := surfaceKnob("soundtube", "soundtube-win"), surfaceKnob("soundtube", "soundtube-look")
	defer func(off bool, w float32) { opening.off, run.selectedMode, *win, *look = off, was, w, 0 }(opening.off, *win)
	opening.off, run.selectedMode = true, "soundtube"
	linkDocument(t)
	if got := perma.serializeState(); got != "soundtube" {
		t.Errorf("untouched it is written %s", got)
	}
	*win = 6
	if got := perma.serializeState(); got != "soundtube&p.win=6&p.look=0" {
		t.Errorf("the coil is written %s", got)
	}
	*look = 1
	if got := perma.serializeState(); got != "soundtube&p.win=6&p.look=1" {
		t.Errorf("the solid tube is written %s", got)
	}
}
