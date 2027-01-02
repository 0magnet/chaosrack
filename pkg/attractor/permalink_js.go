//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// Permalink: serialize the live state into the URL hash and restore it on
// load, so any tuned view is shareable. The hash is
//
//	#<mode>[&<control>=<v>]...[&p.<param>=<v>]...[&rot=degX,degY,degZ][&m.<param>=<src>~<lvl>]...
//
// Only values that differ from their pristine defaults are written, so a
// clean load stays short. The hash is refreshed via history.replaceState
// (no reload, no history spam). The orientation quaternion is included
// only when the model is held still (auto-rotate off, spin rates 0) so it
// doesn't churn the URL while rotating.

// permalinkState is the permalink's bookkeeping: what was last written, the
// defaults, and what a link pins.
type permalinkState struct {
	defaults      map[string]string
	lastPermaHash string

	// dirty is set by any input or change event and cleared when the hash
	// is next written. See startPermalinkSync.
	dirty bool

	// frozen stops the app writing the hash. Set while a reload is on its way,
	// because reload() is a request rather than an instant: the page keeps running
	// for a few frames, and the 700ms sync firing in that gap would replaceState the
	// pasted link away and the reload would then boot with the app's own state --
	// which is exactly the bug this was added to fix, one layer deeper.
	frozen bool

	// foreign means the page was loaded with a fragment that is not ours, so
	// the address bar is not ours to write.
	//
	// The rack is not always the whole page. On magnetosphere.net it is the
	// backdrop of a store whose sections are plain anchors — #about, #policy,
	// #links — and the front page is served at the same URL. Booting there, the
	// app read the fragment, correctly ignored it as not being a permalink, and
	// then overwrote it with its own state a moment later: every shared link to
	// #about landed on the globe instead, and the section the visitor asked for
	// never appeared, because the CSS that reveals it keys on :target.
	//
	// So: if the fragment was not ours when we started, we neither write it nor
	// reload on it. A rack sharing a page has no business steering the address
	// bar, and the cost of staying quiet is only that a permalink cannot be
	// captured from a page that was never offering one.
	foreign bool

	// hashPinnedSpin holds spin rates (axis → slider value) the loaded permalink
	// set via &rx/&ry/&rz, so the load-time orientation randomize can restore
	// them after zeroing the rate sliders.
	hashPinnedSpin map[string]string

	// linked is the last link applied, for the parts of it a model that opens
	// face-on puts back at boot (viewReapply).
	linked string

	// hashPinnedPose is true when the loaded permalink specified an explicit
	// orientation (&rot= or &drag=), so the startup randomizer should stand down.
	hashPinnedPose bool
}

var perma = permalinkState{
	defaults:       map[string]string{},
	hashPinnedSpin: map[string]string{},
}

// formatModRoute renders a paramMod as the permalink wire form
// channel~band0,band1,…~level[~shape] — the ONE serializer for m./vm.
// routes. A push route has no shape field, so links made before shapes and
// after read the same.
func formatModRoute(m paramMod) string {
	bs := make([]string, len(m.bands))
	for i, bv := range m.bands {
		bs[i] = permaFmt(bv)
	}
	s := m.channel + "~" + strings.Join(bs, ",") + "~" + permaFmt(m.level)
	if m.shape != ModShapePush {
		s += "~" + m.shape
	}
	return s
}

// parseModRoute is the inverse; ok is false on a malformed value.
func parseModRoute(val string) (paramMod, bool) {
	sv := strings.Split(val, "~")
	if len(sv) != 3 && len(sv) != 4 {
		return paramMod{}, false
	}
	var shape string
	if len(sv) == 4 {
		if shape = sv[3]; !IsModShape(shape) {
			return paramMod{}, false
		}
	}
	bandStrs := strings.Split(sv[1], ",")
	bands := make([]float32, len(bandStrs))
	for i, bs := range bandStrs {
		f, _ := linkFloat(bs) // zero for a band that is not a number
		bands[i] = float32(f)
	}
	lvl, ok := linkFloat(sv[2])
	if !ok {
		return paramMod{}, false
	}
	return paramMod{channel: sv[0], bands: bands, level: float32(lvl), shape: shape}, true
}

func paramKey(id string) string { return strings.TrimPrefix(id, run.selectedMode+"-") }

// hashModeToken returns the mode portion of the URL hash (the token before
// the first '&'), or "" if there's no hash.
func hashModeToken() string {
	h := js.Global().Get("location").Get("hash").String()
	if len(h) < 2 {
		return ""
	}
	h = h[1:]
	if i := strings.IndexByte(h, '&'); i >= 0 {
		h = h[:i]
	}
	return h
}

func ctlValue(c permaCtl, el js.Value) string {
	if c.check {
		if el.Get("checked").Bool() {
			return "1"
		}
		return "0"
	}
	v := el.Get("value").String()
	if isColorKey(c.key) {
		v = strings.TrimPrefix(v, "#")
	}
	return v
}

// capturePermaDefaults records the pristine value of each tracked control
// so serialization can omit anything left at its default. Must run before
// applyStateFromHash.
func (pe *permalinkState) capturePermaDefaults() {
	pe.defaults = map[string]string{}
	for _, c := range permaCtls {
		el := dom.Doc.Call("getElementById", c.id)
		if el.Truthy() {
			pe.defaults[c.key] = ctlValue(c, el)
		}
	}
}

// defaultOf is the value a tracked control is left out of the link at: its
// pristine value, except the two rings, which rest where the running model
// puts them. A link of a Takens view that nobody recolored then says nothing
// about color, and opens following the model the way the view did.
func (pe *permalinkState) defaultOf(key string) string {
	switch key {
	case "gs", "gc":
		// Chosen ones are said, for the model inside comes on after them.
		if colorFollow.Chosen() && insideColored() {
			return ""
		}
		c := ModelColorsNow(colorsModel(), !opening.off)
		return map[string]string{"gs": c.Src, "gc": c.Map}[key]
	case "ar":
		// A model that comes up face-on comes up still (faceFlatModel), so
		// turning is what its link has to say.
		if opensStill(run.selectedMode) {
			return "0"
		}
	case LinkRackBay:
		// Not the pristine value, which is this browser's own choice.
		return "0"
	}
	return pe.defaults[key]
}

// serializeState builds the hash content (without the leading '#') from the
// current live state.
func (pe *permalinkState) serializeState() string {
	var b strings.Builder
	b.WriteString(run.selectedMode)

	writeBuiltControls(&b)
	for _, s := range effects.panel.Link() {
		b.WriteString("&" + s.ID + "=" + s.Value)
	}

	// The Mixer's pins, those that differ from the rack as it starts.
	if v := mixLinkValue(); v != "" {
		b.WriteString("&" + LinkMixer + "=" + v)
	}

	// Model Out's two knobs: bank positions built at run time, so not in
	// the markup table.
	for i, p := range modelOutParams {
		if *p.Value != p.Def {
			b.WriteString("&" + modelOutKeys[i] + "=" + permaFmt(*p.Value))
		}
	}

	// Residual table-driven controls that differ from their captured defaults.
	for _, c := range permaCtls {
		if EffectName(c.id) {
			continue // said above
		}
		el := dom.Doc.Call("getElementById", c.id)
		if !el.Truthy() {
			continue
		}
		v := ctlValue(c, el)
		if fv, ok := back.frontValue(c.id); ok {
			v = fv
		}
		if sv, ok := grid.sharedText(c.id); ok {
			v = strings.TrimPrefix(sv, "#")
		}
		if v != pe.defaultOf(c.key) {
			b.WriteString("&")
			b.WriteString(c.key)
			b.WriteString("=")
			b.WriteString(v)
		}
	}

	writeParams(&b)
	if strings.Contains(b.String(), "&"+insideModelKey+"=") {
		b.WriteString("&" + LinkInsideOpening + "=1")
	}
	insides.own.linkWrite(&b)
	if s := cubeCamera.LinkText(run.selectedMode, cubeCamera.knob); s != "" {
		b.WriteString("&" + LinkCubeCamera + "=" + s)
	}
	if inputs.at >= 0 {
		b.WriteString("&" + LinkInput + "=" + InputText(inputs.at))
	}
	if s := videoChannels.linkText(); s != "" {
		b.WriteString("&" + LinkVideoChannels + "=" + s)
	}
	if s := videoChannels.linkPassed(); s != "" {
		b.WriteString("&" + LinkVideoPassed + "=" + s)
	}

	if run.selectedMode == "bifurcation" {
		bif.linkSweepWrite(&b)
	}
	if run.selectedMode == modelKnobMap.Key {
		knobMapLinkWrite(&b)
	}

	// Custom mode: the equations + their parameters.
	if run.selectedMode == "custom" {
		b.WriteString(custom.LinkString())
	}

	writePose(&b)
	writeRoutes(&b)
	// The backdrop's own palette (backlayer_js.go), when it has been set.
	// The radio station on air (radio_js.go), by its directory id.
	if id := radio.linkStation(); id != "" {
		b.WriteString("&station=" + url.QueryEscape(id))
	}
	if a := radio.linkAddress(); a != "" {
		b.WriteString("&" + LinkRadio + "=" + url.QueryEscape(a))
	}
	// A small MIDI file in the Player (player_js.go).
	if s := player.linkValue(); s != "" {
		b.WriteString("&" + LinkMIDI + "=" + s)
	}
	// The Looper's layers (looper_js.go), when they fit.
	if s := loops.linkValue(); s != "" {
		b.WriteString("&" + LinkLoop + "=" + s)
	}
	// Fourier Text's words (demomods_js.go), whatever the model, as the
	// field keeps them across models.
	if ftext.str != FourierTextDefault {
		b.WriteString("&tx=" + url.QueryEscape(ftext.str))
	}
	if s := back.permaString(); s != "" {
		b.WriteString("&bk=" + s)
	}
	if run.selectedMode == modelSoundTube.Key && b.Len() > len(run.selectedMode) && *surfaceKnob(modelSoundTube.Key, "soundtube-look") == 0 {
		b.WriteString("&" + tubeLook + "=0") // see tubeLinkSolid
	}
	if b.Len() > len(run.selectedMode) {
		writeOpeningsMoved(&b)
	}
	if !opening.off && b.Len() > len(run.selectedMode) {
		b.WriteString("&" + LinkOpening + "=1")
	}
	return b.String()
}

// writeBuiltControls appends the registry's controls that differ from their
// defaults.
func writeBuiltControls(b *strings.Builder) {
	// Registry-owned numeric controls that differ from their defaults.
	for _, ctl := range builtControls {
		if ctl.permaKey == "" || effectLeadKeys[ctl.permaKey] != "" {
			continue
		}
		// A selector carries a named value, so "same as the default" is a string
		// comparison rather than a float one within a tolerance.
		if ctl.sel.Truthy() {
			if ctl.sel.Get("id").String() == "grid-focus" {
				continue // cellsLink
			}
			said := ctl.sel.Get("id").String() == HarmonySourceID && effects.panel.HarmonyOnPitch()
			if v := ctl.sel.Get("value").String(); said || v != ctl.selDef {
				b.WriteString("&" + ctl.permaKey + "=" + jsEncodeURI(v))
			}
			continue
		}
		if !ctl.slider.Truthy() {
			continue
		}
		v := ctl.slider.Get("value").String()
		if back.editing { // the panel is showing the backdrop's colors, not the model's
			if fv, ok := back.frontValue(ctl.slider.Get("id").String()); ok {
				v = fv
			}
		}
		if grid.hand.cells.Focus > 0 { // or one cell's
			if sv, ok := grid.sharedText(ctl.slider.Get("id").String()); ok {
				v = sv
			}
		}
		// Within float32's precision, which is what the default is held in:
		// 1.15 as a float32 is 1.1499999762, and against the slider's "1.15" a
		// tighter tolerance put every fractional default in every link.
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			if d := math.Abs(f - float64(ctl.def)); d <= 1e-6*max(1, math.Abs(f)) {
				continue
			}
		}
		b.WriteString("&" + ctl.permaKey + "=" + v)
	}

}

// writeParams appends the parameters that differ from their defaults: the
// running model's, those of what is behind or on it, then the homed modules'.
func writeParams(b *strings.Builder) {
	// Attractor parameters that differ from their default.
	for _, p := range attractorParams[run.selectedMode] {
		if linkCarries(p) {
			b.WriteString("&p.")
			b.WriteString(paramKey(p.ID))
			b.WriteString("=")
			b.WriteString(permaFmt(*p.Value))
		}
	}
	// And the bank's homed controls, which are no model's parameters, or are
	// another model's: the section's plane under a flow, the Turtle's weight,
	// the water lens and the spectrogram's analysis behind any model. Under
	// their own ids, which applyParam finds as they are.
	own := map[string]bool{}
	for _, p := range attractorParams[run.selectedMode] {
		own[p.ID] = true
	}
	if carried := BackLinkParams(bgVisual, skin.source); len(carried) > 0 {
		for _, p := range attractorParams[backLayerModel()] {
			if !own[p.ID] && slices.Contains(carried, p.ID) && linkCarries(p) {
				b.WriteString("&p." + paramKey(p.ID) + "=" + permaFmt(*p.Value))
			}
		}
	}
	for _, m := range homedModules {
		for _, p := range m.params() {
			if !own[p.ID] && linkCarries(p) {
				b.WriteString("&p." + paramKey(p.ID) + "=" + permaFmt(*p.Value))
			}
		}
	}

}

// writePose appends the orientation: the angles the model is held at, and
// what a drag has turned it by.
func writePose(b *strings.Builder) {
	// Orientation — the absolute X/Y/Z angles in degrees, only when the
	// model is held still (no spin, no auto-rotate) so the hash isn't
	// churning every frame. Restored into the same angles on load.
	if !view.ctl.autoRotate && view.ctl.spinX == 0 && view.ctl.spinY == 0 && view.ctl.spinZ == 0 {
		if view.angleX != 0 || view.angleY != 0 || view.angleZ != 0 {
			b.WriteString("&rot=")
			b.WriteString(permaFmt(view.angleX*57.2957795) + "," + permaFmt(view.angleY*57.2957795) + "," + permaFmt(view.angleZ*57.2957795))
		}
	}

	// Trackball-drag orientation (independent of the euler pose above, and
	// stable unless the user drags, so it doesn't churn the hash).
	if d := view.dragQuatString(); d != "" {
		b.WriteString("&drag=")
		b.WriteString(d)
	}

}

// modRouteParamID is the parameter of mode that link key k is for: the
// model's own by the key without its prefix, or by its whole id where the
// model's parameters are not named for it (the graphic artist's ga-).
func modRouteParamID(mode, k string) string {
	for _, p := range modRoutable(mode) {
		if p.ID == k {
			return k
		}
	}
	return mode + "-" + k
}

// writeRoutes appends the modulation routes, each parameter's and the view
// knobs', and between them what the Grid's cells have for themselves.
func writeRoutes(b *strings.Builder) {
	// Per-parameter audio-mod routing: channel~band0,band1,…~level.
	for _, p := range modRoutable(run.selectedMode) {
		if m := pmod.params[p.ID]; m.channel != "" && m.level != 0 {
			b.WriteString("&m." + paramKey(p.ID) + "=" + formatModRoute(m))
		}
	}

	grid.cellsLink(b)

	// View-knob (camera/motion) modulation routing, keyed vm.<suffix>.
	for _, vt := range viewModTargets {
		if m := pmod.params[vt.id]; m.channel != "" && m.level != 0 {
			b.WriteString("&vm." + strings.TrimPrefix(vt.id, "view-") + "=" + formatModRoute(m))
		}
	}
}

// startPermalinkSync refreshes the URL hash from the live state, writing only
// when it actually changed.
//
// It used to serialize on every tick and throw the result away. Serializing is
// not cheap: it reads a value out of the DOM for every registered control, and
// each read crosses the wasm boundary. Timed in the browser it averaged 15ms a
// call at 700ms intervals — roughly one whole frame's budget, spent to
// discover that nothing had moved.
//
// A capture-phase listener on the document sets a flag when anything changes,
// which catches every control including the ones the app drives itself: those
// dispatch real input and change events precisely so that everything watching
// stays in step. The tick then does nothing at all unless the flag is set.
//
// The flag is an optimization and not the source of truth, so a full check
// still runs every permaFullCheck ticks. If some future control ever changes
// state without an event, the hash goes stale for a few seconds rather than
// forever, which is the failure worth having.
const permaFullCheck = 8

func (pe *permalinkState) startPermalinkSync() {
	// Decided before anything is written: a fragment that was not ours when
	// the page loaded stays not ours for the life of the page.
	if h := js.Global().Get("location").Get("hash").String(); h != "" && !isAppHash(h) {
		pe.foreign = true
	}

	pe.lastPermaHash = pe.serializeState()

	// The flag is set in JavaScript: a knob sends dozens of inputs a frame,
	// and a Go listener made each one a trip into Go to set a bool.
	changed := js.Global().Get("Object").New()
	fastDOM().Call("eventsFlag", dom.Doc, "input change", changed)

	ticks := 0
	js.Global().Call("setInterval", dom.FuncOf(func(js.Value, []js.Value) any {
		ticks++
		if changed.Get("dirty").Truthy() {
			changed.Set("dirty", false)
			pe.dirty = true
		}
		if pe.dirty || ticks%permaFullCheck == 0 {
			pe.dirty = false
			pe.syncPermalinkNow()
		}
		return nil
	}), 700)
	// A link pasted into the address bar of a tab that is ALREADY RUNNING used
	// to do nothing at all. The state is read once, at start-up, so changing
	// only the fragment left the URL saying one thing and the screen showing
	// another — and the next sync overwrote the pasted link with the state it
	// had been ignoring. For a feature whose whole point is sharing a view,
	// silently discarding the view someone sent you is the wrong answer.
	//
	// It reloads rather than re-applying in place. applyStateFromHash is
	// written for start-up, where nothing has been set yet; running it over a
	// live session would update the controls it knows about and leave anything
	// else as it was, which is a hybrid of two views and honestly neither.
	// Booting again is what the person asking for that link wanted.
	//
	// No loop is possible: the app writes its own hash with replaceState, which
	// does not fire this event, and the comparison below ignores it anyway.
	dom.On(js.Global(), "hashchange", func(js.Value, []js.Value) any {
		migrateLocationHash() // a pasted #cube is the Polyhedron now
		h := strings.TrimPrefix(js.Global().Get("location").Get("hash").String(), "#")
		if h == "" || h == pe.lastPermaHash {
			return nil
		}
		// Someone navigating the page we are sitting on, not pasting a
		// permalink. Reloading on #about would throw away the section they
		// just asked for, since :target is what reveals it.
		if !isAppHash(h) {
			pe.foreign = true
			return nil
		}
		pe.frozen = true
		js.Global().Get("location").Call("reload")
		return nil
	})
}

// syncPermalinkNow updates the URL hash immediately if the state changed.
func (pe *permalinkState) syncPermalinkNow() {
	if pe.frozen || pe.foreign {
		return
	}
	s := pe.serializeState()
	if s == pe.lastPermaHash {
		return
	}
	pe.lastPermaHash = s
	writeHash("#" + s)
}

// writeHash rewrites the address bar without letting it take the app down.
//
// replaceState is rate-limited, and being over the limit is a THROW rather than
// a no-op: Safari refuses more than 100 calls in 30 seconds. A throw arriving
// back in Go is a panic, and a panic in wasm ends the program — the same way a
// full localStorage did (see storage_js.go, which is where this shim lives and
// why). Measured here, a brisk drag through the model catalog writes the hash
// about 109 times per 30 seconds, which is over that line while the user is
// only turning a knob.
//
// The Safari limit itself is documented rather than reproduced — there is no
// Safari on the machine this was written on. What IS verified locally is the
// part that matters: when the call throws, the app now keeps running and the
// URL simply stops following for a moment.
func writeHash(h string) {
	if hs := js.Global().Get("__crHash"); hs.Truthy() {
		hs.Call("set", h)
		return
	}
	// No shim (a host page serving this wasm itself): the recover is all there
	// is, and it is enough on the standard runtime.
	// errcheck counts a discarded recover as an unchecked return, in either
	// the blank-assignment or the bare-call form. Discarding it is the point.
	defer func() { _ = recover() }() //nolint:errcheck
	js.Global().Get("history").Call("replaceState", js.Null(), "", h)
}

// eventFor picks the event a restored control reacts to, derived from the
// ELEMENT (selects and checkboxes fire "change"; range/color inputs fire
// "input") — it used to be a hardcoded key list that silently broke restore
// for any new select-backed permalink control that forgot to enroll.
func eventFor(c permaCtl, el js.Value) string {
	if c.check || el.Get("tagName").String() == "SELECT" {
		return "change"
	}
	return "input"
}

func applyControl(key, val string) {
	if v, remembered := strings.CutPrefix(val, EffectLinkRemembered); remembered && effectLeadKeys[key] != "" {
		effectsSet(effects.panel.Remember(effectLeadKeys[key], v))
		return
	}
	// A link that names a ring names a choice: the rings stay where it puts
	// them through every change of model after (colordefault.go). One that
	// does not leaves them following the model.
	if key == "gs" || key == "gc" {
		colorFollow.Choose()
	}
	if key == LinkMixer {
		applyMixLink(val)
		return
	}
	if applyModelOutKey(key, val) {
		return
	}
	// Auto-rotate is adopted, not toggled. Its switch and the Y rate are
	// serialized as separate fields but are not independent: ry already
	// contains the auto contribution when the link was captured with the
	// switch on. Running the restore through the toggle would apply that
	// contribution a second time (the rate crept +0.1 per reload) or subtract
	// one that was never there (the rate went negative with the switch off, so
	// the model span while the control said it was stopped, and switching it on
	// canceled back to zero — a control that read backwards).
	if key == "ar" {
		setAutoRotate(val == "1")
		return
	}
	// Shown, and not kept as this browser's choice, which its owner made.
	if key == LinkRackBay {
		rackBayShow(val == "1")
		return
	}
	// Registry-owned numeric controls first: set the slider, dispatch input
	// (the descriptor's listener updates cache + LED).
	for _, ctl := range builtControls {
		if ctl.permaKey != key {
			continue
		}
		if ctl.sel.Truthy() {
			chosen := LinkTextUnescape(val)
			ctl.sel.Set("value", chosen)
			if chosen != val && ctl.sel.Get("selectedIndex").Int() < 0 {
				ctl.sel.Set("value", val) // an old link's name was not escaped
			}
			// A saved synth preset may be another one here, and the link
			// carries every knob of it that is off its default.
			_, synthPresetQuiet = keysynth.UserPresetName(chosen)
			if synthPresetQuiet && ctl.sel.Get("selectedIndex").Int() < 0 {
				ctl.sel.Set("value", ctl.selDef) // no preset of that name here
			}
			dom.Fire(ctl.sel, "change")
			synthPresetQuiet = false
			return
		}
		if ctl.slider.Truthy() {
			ctl.slider.Set("value", val)
			dom.Fire(ctl.slider, "input")
			return
		}
	}
	for _, c := range permaCtls {
		if c.key != key {
			continue
		}
		el := dom.Doc.Call("getElementById", c.id)
		if !el.Truthy() {
			return
		}
		if c.check {
			el.Set("checked", val == "1")
		} else if isColorKey(key) {
			el.Set("value", "#"+val)
		} else {
			el.Set("value", val)
		}
		dom.Fire(el, eventFor(c, el))
		return
	}
}

// applyParam sets a parameter from its link key: the model's own by the key
// with the model's name before it, and one whose id has no model's name (the
// Poincaré model's plane, the spectrogram's analysis, the bank's homed
// controls) by the key as it is.
func applyParam(suffix, val string) {
	el := dom.Doc.Call("getElementById", run.selectedMode+"-"+suffix)
	if !el.Truthy() {
		el = dom.Doc.Call("getElementById", suffix)
	}
	if !el.Truthy() {
		// Another model's, whose bank is not built: the flow a diagram sweeps.
		paramSetUnbuilt(suffix, val)
		return
	}
	el.Set("value", val)
	dom.Fire(el, "input")
}

// paramSetUnbuilt sets the parameter with this id, held to its range, where
// the page has no control for it yet; the control starts from the value.
func paramSetUnbuilt(id, val string) {
	v, ok := linkFloat(val)
	if !ok {
		return
	}
	for _, ps := range attractorParams {
		for _, p := range ps {
			if p.ID == id {
				*p.Value = min(max(float32(v), p.Min), p.Max)
				return
			}
		}
	}
}

func applyRot(val string) {
	deg, ok := linkAngles(val)
	if !ok {
		return
	}
	var a [3]float32
	for i, d := range deg {
		a[i] = float32(d) * 0.0174532925 // deg → rad
	}
	view.angleX, view.angleY, view.angleZ = a[0], a[1], a[2]
	view.rebuildModelMatrix()
	view.updateModelMatrix()
	rotKnobs.update()
}

// applyLinkedPose puts the model in link's rot=, val, and at rest if the link
// leaves auto-rotate unsaid.
func applyLinkedPose(link, val string) {
	if val == "" {
		return
	}
	applyRot(val)
	if LinkPoseStill(link) {
		setAutoRotate(false)
	}
}

// viewReapply puts back what the link says of the view, after a model that
// opens face-on has been squared up to the screen at boot.
func (pe *permalinkState) viewReapply() {
	var pose, drag string
	for _, part := range strings.Split(pe.linked, "&") {
		key, val, _ := strings.Cut(part, "=")
		switch key {
		case "rot":
			pose = val
		case "drag":
			drag = val
		case "ar", "z", "rx", "ry", "rz":
			applyControl(key, val)
		}
	}
	applyLinkedPose(pe.linked, pose)
	applyDrag(drag)
	syncKnobs()
}

// linkOnlyReset puts back what a link carries and Reset All leaves alone, so
// a recalled link that does not say it finds it at its default.
func linkOnlyReset() {
	bif.lastFlowMode, bif.paramIdx = bifFlowDefault, -1
	bif.invalidate()
	bif.syncSweepCell()
	syncModelParts(run.selectedMode)
	setSwitch("mp-loop", false)

	if sel := dom.Doc.Call("getElementById", "measure-mode"); sel.Truthy() && sel.Get("value").String() != "0" {
		sel.Set("value", "0")
		dom.Fire(sel, "change")
	}
}

// applyStateFromHash parses the URL hash and applies everything after the
// mode token. Params first, then the mod routing map, then controls (and
// modulation started if a route needs it), then the held pose.
func applyStateFromHash() {
	perma.applyStateFrom(js.Global().Get("location").Get("hash").String())
}

// applyStateFrom applies a serialized state (leading '#' included) without
// reading the live URL — mid-session restores (the patch bank) must not race
// the permalink sync, which rewrites location.hash on mode changes.
func (pe *permalinkState) applyStateFrom(h string) {
	if len(h) < 2 {
		return
	}
	pe.linked = h
	defer framing.anewLinked()
	defer effects.sourceHold()()
	grid.cellsForget()
	videoChannels.forget()
	opening.off = !LinkOpens(h)
	soundView.linked(h)
	parts := strings.Split(h[1:], "&")
	if len(parts) < 2 {
		return
	}

	var poseVal, eqVal, dragVal, channelsVal, cameraVal, inputVal string
	haveCustom, haveFlavor, haveRK4 := false, false, false
	for _, part := range parts[1:] {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		key, val, ok := currentLinkKey(h, kv[0], kv[1])
		if !ok {
			continue
		}
		switch {
		case key == "rot":
			poseVal = val
		case key == LinkCubeCamera:
			cameraVal = val
		case key == LinkInput:
			inputVal = val
		case key == LinkVideoChannels:
			channelsVal = val
		case key == LinkVideoPassed:
			n, _ := strconv.Atoi(val) //nolint:errcheck // 0 where it is no number
			videoChannels.faces = VideoFacesAt(n)
		case key == "drag":
			dragVal = val
		case key == LinkOpening, key == LinkInsideOpening:
			// Read above.
		case key == "q":
			// Legacy quaternion pose (pre-euler links); ignored.
		case key == LinkGridCells, key == LinkGridFocus, key == LinkMutateSheet:
			// Below, once the grid is made (cellsLinked).
		case key == LinkGridShared, key == LinkGridFocusOld, key == "pl":
			// The Grid of older links (GridCellsOld). pl was a set of controls
			// that stayed shared, and drew nothing.
		case key == "am":
			// The Audio mod switch, which is gone: modulation runs when a
			// route needs it (syncAudioMod, below). Old links still carry it.
		case soundLinked(key, val):
			// A station, an address, a tune or the Looper's layers.
		case key == "tx":
			if s, err := url.QueryUnescape(val); err == nil {
				ftext.textSet(s)
			}
		case key == LinkBifSweep:
			bif.linkSweepSet(val)
		case key == LinkBackPalette:
			back.applyPerma(val)
		case key == "eq":
			eqVal = val
			haveCustom = true
		case isCustomLinkKey(key):
			isCustom, isFlavor := custom.applyLinkKey(key, val)
			haveCustom = haveCustom || isCustom
			haveFlavor = haveFlavor || isFlavor
			haveRK4 = haveRK4 || key == "crk"
		case strings.HasPrefix(key, "p."):
			applyParam(strings.TrimPrefix(key, "p."), val)
		case strings.HasPrefix(key, InsideKnobLink):
			insides.own.linked(key, val) // ivm, which says whose, is before them
		case strings.HasPrefix(key, "vm."):
			if m, ok := parseModRoute(val); ok {
				pmod.params["view-"+strings.TrimPrefix(key, "vm.")] = m
			}
		case strings.HasPrefix(key, "m."):
			if m, ok := parseModRoute(val); ok {
				pmod.params[modRouteParamID(run.selectedMode, strings.TrimPrefix(key, "m."))] = m
			}
		default:
			if key == "rx" || key == "ry" || key == "rz" {
				// Remember hash-pinned spin rates: Run()'s randomizeOrientation
				// zeroes the rate sliders, and must re-apply these afterward.
				pe.hashPinnedSpin[key[1:]] = val
			}
			applyControl(key, val)
		}
	}
	grid.cellsLinked(h)
	cubeCamera.LinkSet(cameraVal, cubeCamera.set)
	if channelsVal != "" {
		videoChannels.linked(channelsVal)
	}
	inputs.follow(InputAt(inputVal))
	// The routes are in; modulation runs if any of them needs it.
	syncAudioMod()
	applyLinkedCustom(eqVal, haveCustom, haveFlavor, haveRK4)
	applyLinkedPose(h, poseVal)
	applyDrag(dragVal)
	// Record whether the link pinned an explicit pose, so Run() only applies the
	// "fresh random view each load" when the link DIDN'T — otherwise a shared
	// still-view link is faithfully restored (save→restore fidelity).
	pe.hashPinnedPose = poseVal != "" || dragVal != ""
	syncKnobs() // move fixed-knob pointers to the restored values
}

// soundLinked plays what a link has the rack play, and reports whether key is of that.
func soundLinked(key, val string) bool {
	switch key {
	case "station":
		if id, err := url.QueryUnescape(val); err == nil {
			radio.tuneLinked(id)
		}
	case LinkRadio:
		if a, err := url.QueryUnescape(val); err == nil {
			radio.addressLinked(a)
		}
	case LinkMIDI:
		player.loadLinked(val)
	case LinkLoop:
		loops.linkSet(val)
	default:
		return false
	}
	return true
}

// applyLinkedCustom compiles what a link said of the Custom model, once all
// of it is in: the equations, or only a flavor or an integrator for the ones
// already there.
func applyLinkedCustom(eqVal string, haveCustom, haveFlavor, haveRK4 bool) {
	if eqVal != "" {
		// A link that carries equations but no flavor is a FLOW link: cit is
		// omitted at its default like every other control, so its absence has
		// to CLEAR the flavor. Leaving whatever the editor was last set to
		// would reinterpret somebody else's derivatives as a map.
		if !haveFlavor {
			custom.KindSet(CustomFlow)
		}
		// crk, the integrator, is omitted at its default too: a link without
		// it is an Euler link.
		if !haveRK4 {
			custom.SetRK4(false)
		}
		custom.applyCustomEq(eqVal)
	} else if haveFlavor || haveRK4 {
		// A link can pin the flavor without pinning the equations (the editor's
		// default template is the Lorenz one). Recompiling is what moves the
		// system between the flow and map registries, so it still has to happen.
		custom.parseCustom()
	}
	if haveCustom && run.selectedMode == "custom" {
		buildParamPanel("custom") // reflect restored equations + params
		refitRestoredCustom()
	}
}

// applyDrag turns the model by a link's drag quaternion, x,y,z,w.
func applyDrag(dragVal string) {
	if dragVal != "" {
		if q := strings.Split(dragVal, ","); len(q) == 4 {
			// All four or none: a quaternion with one component missing is a
			// different rotation, not an approximate one.
			f, whole := [4]float32{}, true
			for i := range 4 {
				v, ok := linkFloat(q[i])
				f[i], whole = float32(v), whole && ok
			}
			if whole {
				view.setDragQuat(f[0], f[1], f[2], f[3])
			}
		}
	}
}

// migrateLocationHash rewrites a link to a folded model (see migrateHash) in
// the address bar itself, before anything reads it. replaceState, so it is
// the same history entry and fires no hashchange.
func migrateLocationHash() {
	h := js.Global().Get("location").Get("hash").String()
	if m := migrateHash(h); m != h {
		js.Global().Get("history").Call("replaceState", js.Null(), "", m)
	}
}

// applyLinkKey applies one of the Custom model's link keys, and reports
// whether it is Custom state the panel must be rebuilt for, and whether it
// is the flavor, which decides what the equations mean and so has to be in
// place before they are compiled.
func (c *customEquation) applyLinkKey(key, val string) (isCustom, isFlavor bool) {
	switch key {
	case "cit":
		// Iterate: a discrete map rather than a flow.
		c.kindLinked(CustomMap, val == "1")
		return true, true
	case "csf":
		// A surface, F(x,y,z) = 0: the first equation is the function.
		c.kindLinked(CustomSurface, val == "1")
		return true, true
	case "csh":
		// A shape, x, y and z of u and v, once round both ways unless told.
		c.kindLinked(CustomShape, val == "1")
		c.ranges = shapeRangeDefault()
		return true, true
	case "cex":
		if v, ok := linkFloat(val); ok && v > 0 {
			c.extent = float32(v)
		}
		return false, false
	case "crk":
		// The flow steps with RK4 rather than Euler. Compiled with the
		// equations, after the loop, as the flavor is.
		c.SetRK4(val == "1")
		return true, false
	case "cdt":
		if v, ok := linkFloat(val); ok {
			c.dt = float32(v)
		}
		return false, false
	}
	for _, k := range ShapeKnobs {
		if k.LinkKey == key {
			if v, ok := linkFloat(val); ok {
				c.ShapeValueSet(k, float32(v))
			}
			return true, false
		}
	}
	c.applyCustomParam(strings.TrimPrefix(key, "cp."), val)
	return true, false
}

// kindLinked is a link's flavor key: one at a time, and off is a flow.
func (c *customEquation) kindLinked(k CustomKind, on bool) {
	if on {
		c.KindSet(k)
	} else if c.Kind() == k {
		c.KindSet(CustomFlow)
	}
}

// refitRestoredCustom centers and frames the camera on the equations a link
// or a patch just put in Custom, keeping the zoom the link set. The page is
// framed on its first frame, before the link is read, so Custom was framed on
// its template — the Lorenz equations — and a link to a small system opened
// on a speck off to one side of a camera fitted for something thirty times
// its size.
func refitRestoredCustom() {
	if !gpu.ready || isTexturePlane(run.selectedMode) {
		return
	}
	zoom := camPanel.cameraControl.Get("value").String()
	resetAttractorState()
	armGradientRange()
	generateForMode(run.selectedMode)
	view.autoFitCamera()
	camPanel.cameraControl.Set("value", zoom)
	dom.Fire(camPanel.cameraControl, "input")
}

// isColorKey is whether k carries a color, written without its #.
func isColorKey(k string) bool { return k == "cb" || k == "cm" || k == "ct" || k == "cg" }

// knobMapLinkWrite says the constants of the flow that the Knob Map is of, where they
// are not as they come: the two are the point on it, and the others change the map.
func knobMapLinkWrite(b *strings.Builder) {
	for _, id := range KnobMapCarries(float64(*surfaceKnob(modelKnobMap.Key, "knobmap-flow"))) {
		for _, ps := range attractorParams {
			for _, p := range ps {
				if p.ID == id && linkCarries(p) {
					b.WriteString("&p." + p.ID + "=" + permaFmt(*p.Value))
				}
			}
		}
	}
}

// writeOpeningsMoved says the constants openingsWere names that writeParams
// left out for being as the model opens.
func writeOpeningsMoved(b *strings.Builder) {
	for _, p := range attractorParams[run.selectedMode] {
		if openingMoved(run.selectedMode, p.ID) && !linkCarries(p) {
			b.WriteString("&p." + paramKey(p.ID) + "=" + permaFmt(*p.Value))
		}
	}
}
