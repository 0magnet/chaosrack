package rackhost

import (
	"encoding/base64"
	"maps"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/colorspace"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/looper"
)

// LinkNow is the rack as a link has it, as the page writes its own: the model, and every
// control that is off its default, and what no one control holds (linkOwnSay).
func (r *Rack) LinkNow() string {
	r.scene.mu.Lock()
	angle := r.scene.angle
	r.scene.mu.Unlock()
	byKey, _ := r.linkKeys()
	r.mu.Lock()
	defer r.mu.Unlock()
	model := r.model()
	var b strings.Builder
	b.WriteString(model)
	say := func(key, value string) { b.WriteString("&" + key + "=" + value) }
	for _, key := range slices.Sorted(maps.Keys(byKey)) {
		id := byKey[key]
		if attractor.EffectLead(id) || attractor.EffectName(id) || linkColorKnobs[key] != "" ||
			(key == "gs" || key == "gc") && !r.analyzers.colors.Chosen() {
			continue
		}
		said := id == attractor.HarmonySourceID && r.effectPanel.HarmonyOnPitch()
		if v := r.value(id); said || !linkSame(v, r.calib[id]) {
			say(key, url.QueryEscape(v))
		}
	}
	if r.value(attractor.InsideModel) != attractor.InsideOff && r.byID[attractor.InsideModel] > 0 {
		say(attractor.LinkInsideOpening, "1")
	}
	r.insideKnobsSay(say)
	if v := r.cubeCamera.LinkText(model, r.knob); v != "" {
		say(attractor.LinkCubeCamera, v)
	}
	if at := r.inputAt(); at >= 0 {
		say(attractor.LinkInput, attractor.InputText(at))
	}
	if v := r.videoChannelsSay(); v != "" {
		say(attractor.LinkVideoChannels, v)
	}
	if v := r.videoChannelsPassed(); v != "" {
		say(attractor.LinkVideoPassed, v)
	}
	for _, s := range r.effectPanel.Link() {
		say(s.ID, s.Value)
	}
	for _, key := range slices.Sorted(maps.Keys(linkColorKnobs)) {
		hue, level := linkColorKnobs[key]+"-hue", linkColorKnobs[key]+"-lvl"
		if r.value(hue) != r.calib[hue] || r.value(level) != r.calib[level] {
			say(key, colorspace.Hex(attractor.KnobColor(r.number(hue), r.number(level)))[1:])
		}
	}
	if p := r.backPalette(); p != attractor.DefaultBackPalette {
		say(attractor.LinkBackPalette, p.String())
	}
	if v := r.linkMixer(); v != "" {
		say(attractor.LinkMixer, v)
	}
	for _, id := range r.lookParams(model) {
		if _, keyed := byKey["p."+id]; keyed || id == attractor.VideoCubeChannel {
			continue
		}
		if c, ok := r.byID[id]; ok && !linkSame(r.ctls[c].Value, r.calib[id]) {
			say(attractor.LookParamKey(model, id), url.QueryEscape(r.ctls[c].Value))
		}
	}
	r.linkOwnSay(model, say, &b)
	turns, _ := turningAxes(r.value("auto-rotate") != "0", false, true,
		[3]float64{r.number("rotation-controls-x"), r.number("rotation-controls-y"), r.number("rotation-controls-z")})
	if !turns {
		var deg [3]string
		for i, a := range angle {
			deg[i] = strconv.FormatFloat(a*180/math.Pi, 'g', 6, 32)
		}
		say("rot", strings.Join(deg[:], ","))
	}
	for _, id := range slices.Sorted(maps.Keys(r.mod.routes)) {
		key, m := "m."+strings.TrimPrefix(id, model+"-"), r.mod.routes[id]
		if name, view := strings.CutPrefix(id, "view-"); view {
			key = "vm." + name
		}
		if m.on() {
			say(key, m.link())
		}
	}
	if s := r.grid.hand.cells.Link(model, r.gridNow(0, 0).n, r.numberOf); s != "" {
		say(attractor.LinkGridCells, s)
	}
	if !r.opening.off && b.Len() > len(model) {
		say(attractor.LinkOpening, "1")
	}
	return b.String()
}

// lookParams are the parameters that a look of model settles: a Knob Map's are the
// constants of its flow too. Those of what is behind or on it are among them. Called with r.mu held.
func (r *Rack) lookParams(model string) []string {
	out := attractor.LookParams(model)
	if model == "knobmap" {
		out = append(out, attractor.KnobMapCarries(r.number("knobmap-flow"))...)
	}
	for _, id := range attractor.BackLinkParams(r.value("bg-visual"), r.value("skin-visual")) {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// linkSame reports whether a control's value is its default, however either is spelled.
func linkSame(v, def string) bool {
	if v == def {
		return true
	}
	a, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return false
	}
	b, err := strconv.ParseFloat(def, 64)
	return err == nil && math.Abs(a-b) <= 1e-6*max(1, math.Abs(a))
}

// link is the route as a link has it, which Route reads.
func (m modRoute) link() string {
	bands := make([]string, len(m.bands))
	for i, v := range m.bands {
		bands[i] = strconv.FormatFloat(float64(v), 'g', 6, 32)
	}
	s := m.channel + "~" + strings.Join(bands, ",") + "~" + strconv.FormatFloat(float64(m.level), 'g', 6, 32)
	if m.shape != "" && m.shape != attractor.ModShapePush {
		s += "~" + m.shape
	}
	return s
}

// linkMixer is the Mixer's pins that are not as the rack opens, which linkMixerSet reads.
// Called with r.mu held.
func (r *Rack) linkMixer() string {
	var pins []string
	for i := range r.ctls {
		c := &r.ctls[i]
		row, source, ok := strings.Cut(strings.TrimPrefix(c.ID, "mix-"), "-")
		if !ok || !strings.HasPrefix(c.ID, "mix-") || len(attractor.MixLinkPins(row+"."+source)) == 0 || linkSame(c.Value, r.calib[c.ID]) {
			continue
		}
		gain, err := strconv.ParseFloat(c.Value, 64)
		if err != nil {
			continue
		}
		pin := row + "." + source
		if gain != 1 {
			pin += ":" + strconv.FormatFloat(gain, 'g', 3, 32)
		}
		pins = append(pins, pin)
	}
	return strings.Join(pins, ",")
}

// lookDefaults is what one part of look puts back by saying nothing of it: the values that
// the rack opens with, by control.
func (r *Rack) lookDefaults(look string, part attractor.LookPart, byKey, defaults map[string]string) map[string]string {
	model := attractor.LookModel(look)
	named := map[string]bool{}
	for _, p := range strings.Split(look, "&")[1:] {
		k, v, _ := strings.Cut(p, "=")
		switch {
		case byKey[k] != "":
			named[byKey[k]] = true
		case k == attractor.LinkMixer:
			for _, pin := range attractor.MixLinkPins(v) {
				named["mix-"+pin.Row+"-"+pin.Source] = true
			}
		case strings.HasPrefix(k, "p."):
			named[model+"-"+k[2:]], named[k[2:]] = true, true
		}
		if base := linkColorKnobs[k]; base != "" {
			named[base+"-hue"], named[base+"-lvl"] = true, true
		}
	}
	keyOf := map[string]string{}
	for key, id := range byKey {
		keyOf[id] = key
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if part == attractor.LookPartPicture {
		for _, id := range r.lookParams(model) {
			if d, ok := r.calib[id]; ok && !linkSame(r.value(id), d) {
				defaults[id] = d
			}
		}
	}
	out := map[string]string{}
	for id, d := range defaults {
		key, keyed := keyOf[id]
		of := attractor.LookPartPicture // a color knob's, or a parameter's
		switch {
		case keyed:
			of = attractor.LookPartOf(key)
		case strings.HasPrefix(id, "mix-") || attractor.EffectLead(id):
			of = attractor.LookPartSound
		}
		if of == part && !named[id] && !attractor.LookKept(key) {
			out[id] = d
		}
	}
	return out
}

// lookForget puts back what one part of look says nothing of.
func (r *Rack) lookForget(look string, part attractor.LookPart, defaults map[string]string) {
	for id, v := range defaults {
		_ = r.linkSet(id, v) //nolint:errcheck // the catalog's own value
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	_, parts, _ := strings.Cut(look, "&")
	keys := map[string]bool{}
	for p := range strings.SplitSeq(parts, "&") {
		k, _, _ := strings.Cut(p, "=")
		keys[k] = true
	}
	model := attractor.LookModel(look)
	maps.DeleteFunc(r.mod.routes, func(id string, _ modRoute) bool {
		key := "m." + strings.TrimPrefix(id, model+"-")
		if name, view := strings.CutPrefix(id, "view-"); view {
			key = "vm." + name
		}
		return attractor.LookPartOf("m."+id) == part && !keys[key] && !keys["m."+id]
	})
	if part == attractor.LookPartSound {
		for id := range defaults {
			if attractor.EffectLead(id) {
				r.effectPanel.Forget(id)
			}
		}
		return
	}
	r.cellsForget()
	r.outline.Forget()
	r.analyzers.colors.Forget()
	r.analyzers.lastFlow = "lorenz"
}

// numberOf is control id's value, not ok for one that has no number.
func (r *Rack) numberOf(id string) (float64, bool) {
	v, err := strconv.ParseFloat(r.value(id), 64)
	return v, err == nil
}

// linkOwnSay says what a link carries that no one control holds: the constant swept,
// Custom's equations, the Player's song and the Looper's layers. Called with r.mu held.
func (r *Rack) linkOwnSay(model string, say func(key, value string), b *strings.Builder) {
	switch model {
	case "bifurcation":
		flow := r.analyzers.lastFlow
		idx := -1
		if v, err := strconv.Atoi(r.value("bif-sweep")); err == nil {
			idx = v
		}
		if id := attractor.BifSweepLink(flow, idx); id != "" {
			say(attractor.LinkBifSweep, id)
		}
		for _, p := range dynamics.Constants(flow) {
			if c, ok := r.byID[p.ID]; ok && !linkSame(r.ctls[c].Value, r.calib[p.ID]) {
				say("p."+p.ID, r.ctls[c].Value)
			}
		}
	case "custom":
		r.customKnobs()
		r.params.Use(func() { b.WriteString(r.custom.LinkString()) })
	}
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	if song := s.player.file; len(song) > 0 && len(song) <= attractor.PlayerLinkMost {
		say(attractor.LinkMIDI, base64.RawURLEncoding.EncodeToString(song))
	}
	if loop := s.loop.loop.Encode(); len(loop) > 0 && len(loop) <= looper.LinkMost {
		say(attractor.LinkLoop, base64.RawURLEncoding.EncodeToString(loop))
	}
}
