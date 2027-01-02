package rackhost

import (
	"encoding/base64"
	"fmt"
	"maps"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// LinkLoad sets the rack as a page's permalink says, such as
// https://chaosrack.magnetosphere.net/#lorenz&pm=1&pd=30 or its fragment
// alone: the controls a link can carry go back to their defaults, the
// model is chosen, and each key=value is set on the control whose
// permalink key it is (p.KEY on the model's own KEY, rot on the pose, which
// is held still unless the link has ar=1).
// An m. key routes the model's control on the Mod matrix, a vm. key a view
// row's, and mx is the Mixer's pins. What the native rack cannot take, such as
// a page's camera, is skipped and said. With merge
// the rest stay as they are. reset is the controls put back to their
// defaults that the link does not then set.
func (r *Rack) LinkLoad(link string, merge bool) (applied, skipped, reset []string, err error) {
	return r.linkLoad(link, merge, linkWhole)
}

// linkWhole has linkLoad take every key of a link, and not one part of a look.
const linkWhole attractor.LookPart = -1

// linkLoad is LinkLoad, or with a part of a look the change to that part of link alone:
// the rack's other half stays as it is.
func (r *Rack) linkLoad(link string, merge bool, part attractor.LookPart) (applied, skipped, reset []string, err error) {
	if i := strings.IndexByte(link, '#'); i >= 0 {
		link = link[i+1:]
	}
	link = attractor.LinkMigrate(link)
	parts := strings.Split(link, "&")
	if len(parts) == 0 || parts[0] == "" {
		return nil, nil, nil, fmt.Errorf("%q is not a chaosrack link", link)
	}
	r.mu.Lock()
	r.focusAll()
	r.backLinkBegin(part, merge)
	if !merge && part != attractor.LookPartSound {
		r.insideKnobsReset()
		r.videoChannelsForget()
	}
	r.mu.Unlock()
	byKey, defaults := r.linkKeys()
	defaults = r.linkDefaults(link, merge, part, byKey, defaults)

	var custom customLink
	model := ""
	if !strings.Contains(parts[0], "=") {
		model, parts = parts[0], parts[1:]
		if part != attractor.LookPartSound {
			if err := r.linkModelSet(link, model); err != nil {
				return nil, nil, nil, err
			}
		}
		applied = append(applied, "model="+model)
	}
	if part != attractor.LookPartSound {
		defer func() { // framed at what the link sets
			r.mu.Lock()
			r.frameAnew()
			r.mu.Unlock()
		}()
	}
	channels := ""
	for _, p := range parts {
		if p == "" {
			continue
		}
		k, v, _ := strings.Cut(p, "=")
		if !linkPartHas(part, k) {
			continue
		}
		if custom.read(k, v) {
			applied = append(applied, p)
			continue
		}
		v = linkUnescaped(v)
		k, v, says := attractor.LinkKeyCurrent(link, k, v)
		if !says {
			continue // it says nothing any more
		}
		id, ok := r.linkControl(byKey, model, k)
		delete(defaults, id)
		switch {
		case k == attractor.LinkOpening, k == attractor.LinkInsideOpening, k == attractor.LinkCubeEye, linkGridKey(k): // read above, and below once the grid is made
		case k == "rot":
			if deg, ok := linkPose(v); ok {
				r.PoseSet(deg)
				applied = append(applied, p)
				continue
			}
			skipped = append(skipped, p+" (not X,Y,Z)")
		case k == attractor.LinkVideoChannels:
			channels = v
		case k == attractor.LinkVideoPassed:
			if n, nerr := strconv.Atoi(v); nerr == nil {
				r.mu.Lock()
				r.videoChannels.faces = attractor.VideoFacesAt(n)
				r.mu.Unlock()
				applied = append(applied, p)
			}
		case k == attractor.LinkMixer:
			r.linkMixerSet(v)
			applied = append(applied, p)
		case strings.HasPrefix(k, "m."), strings.HasPrefix(k, "vm."):
			row := r.linkRouteRow(k)
			if rerr := r.Route(row, v); rerr != nil {
				skipped = append(skipped, p+" ("+rerr.Error()+")")
				continue
			}
			applied = append(applied, p)
		case k == attractor.LinkBifSweep:
			if serr := r.linkSweepSet(v); serr != nil {
				skipped = append(skipped, p+" ("+serr.Error()+")")
				continue
			}
			applied = append(applied, p)
		case linkColorKnobs[k] != "":
			if serr := r.linkColorSet(linkColorKnobs[k], v); serr != nil {
				skipped = append(skipped, p+" ("+serr.Error()+")")
				continue
			}
			delete(defaults, linkColorKnobs[k]+"-hue")
			delete(defaults, linkColorKnobs[k]+"-lvl")
			applied = append(applied, p)
		case linkNotesLoad[k] != nil:
			if merr := linkNotesLoad[k](r, v); merr != nil {
				skipped = append(skipped, p+" ("+merr.Error()+")")
				continue
			}
			applied = append(applied, p)

		case !ok:
			skipped = append(skipped, p+" (no native control has this key)")

		case id == synthPresetSelector && strings.HasPrefix(v, keysynth.UserPresetOption("")):
			// A saved preset may be another one here, and the link carries
			// every knob of it that is off its default.
			r.mu.Lock()
			serr := r.synthPresetTurn(v)
			r.mu.Unlock()
			if serr != nil {
				skipped = append(skipped, p+" (no preset of that name is saved here)")
				continue
			}
			applied = append(applied, p)
		default:
			if serr := r.linkSet(id, v); serr != nil {
				skipped = append(skipped, p+" ("+serr.Error()+")")
				continue
			}
			if id == "auto-rotate" && v == "1" {
				r.mu.Lock()
				r.flatTurning = r.model()
				r.mu.Unlock()
			}
			applied = append(applied, strings.Replace(p, "="+attractor.EffectLinkRemembered, "=", 1))
		}
	}
	if part == attractor.LookPartSound {
		return applied, skipped, nil, nil
	}
	applied = append(applied, r.linkCubeEyeSet(parts)...)
	if r.linkChannelsSet(channels) {
		applied = append(applied, attractor.LinkVideoChannels+"="+channels)
		delete(defaults, attractor.VideoCubeChannel)
	}
	r.linkCustomSet(custom)
	applied = append(applied, r.linkCellsSet(link, parts, merge)...)
	if attractor.LinkPoseStill(link) {
		delete(defaults, "auto-rotate")
		if serr := r.Set("auto-rotate", "0"); serr != nil {
			return applied, skipped, nil, serr
		}
	}
	for id := range defaults {
		reset = append(reset, id)
	}
	slices.Sort(reset)
	return applied, skipped, reset, nil
}

// linkControl is the control that key k of a link to model sets, byKey having those with
// a key of their own.
func (r *Rack) linkControl(byKey map[string]string, model, k string) (id string, ok bool) {
	if strings.HasPrefix(k, attractor.InsideKnobLink) { // the model inside is chosen by now
		return r.insideKnobLinked(k)
	}
	name, param := strings.CutPrefix(k, "p.")
	if !param || model == "" {
		id, ok = byKey[k]
		return id, ok
	}
	// A knob of the panel, as Water's, has its whole id for a name.
	if id = model + "-" + name; !r.controlOn(id) && r.controlOn(name) {
		id = name
	}
	return id, true
}

// linkCellsSet gives the grid's cells what the link has for them, and is the
// parts it read. A link merged in that has none leaves the cells.
func (r *Rack) linkCellsSet(link string, parts []string, merge bool) (applied []string) {
	for _, p := range parts {
		if k, _, _ := strings.Cut(p, "="); linkGridKey(k) {
			applied = append(applied, p)
		}
	}
	if merge && len(applied) == 0 {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cellsLinked(link)
	return applied
}

// linkMixerSet puts pins the link's Mixer value names on the Mixer. The rest
// are where the load has put them.
func (r *Rack) linkMixerSet(v string) {
	for _, p := range attractor.MixLinkPins(v) {
		_ = r.linkSet("mix-"+p.Row+"-"+p.Source, strconv.FormatFloat(float64(p.Gain), 'g', 3, 32)) //nolint:errcheck // a pin the Mixer has not is no pin
	}
}

// linkRouteRow is the Mod matrix's row that link key k routes: a view row for
// vm., and for m. the model's control, by its name after the model's or whole.
func (r *Rack) linkRouteRow(k string) string {
	if name, view := strings.CutPrefix(k, "vm."); view {
		return "view-" + name
	}
	name := strings.TrimPrefix(k, "m.")
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.modRow(name) >= 0 || r.routeAnywhere(name) {
		return name
	}
	return r.model() + "-" + name
}

// linkKeys is the controls a link can carry, by their permalink key, and
// the value each of them starts at where it is not there now.
func (r *Rack) linkKeys() (byKey, defaults map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	byKey, defaults = map[string]string{}, map[string]string{}
	// The page writes these by a table of its own, so the catalog has no keys
	// for them. The rings are left out of the defaults: they follow the model.
	for key, id := range attractor.LinkControls() {
		i, ok := r.byID[id]
		if !ok {
			continue
		}
		byKey[key] = id
		if d, ok := r.calib[id]; ok && d != r.ctls[i].Value && key != "gs" && key != "gc" && !attractor.EffectName(id) {
			defaults[id] = d
		}
	}
	for _, base := range linkColorKnobs {
		for _, id := range []string{base + "-hue", base + "-lvl"} {
			if d, ok := r.calib[id]; ok && d != r.value(id) {
				defaults[id] = d
			}
		}
	}
	for _, c := range r.ctls {
		if strings.HasPrefix(c.ID, "mix-") {
			if d, ok := r.calib[c.ID]; ok && d != c.Value {
				defaults[c.ID] = d
			}
		}
		if c.PermaKey == "" && !attractor.EffectLead(c.ID) { // the tape's is in a link by its names
			continue
		}
		if c.PermaKey != "" {
			byKey[c.PermaKey] = c.ID
		}
		if d, ok := r.calib[c.ID]; ok && d != c.Value {
			defaults[c.ID] = d
		}
	}
	return byKey, defaults
}

// finiteParse is s as a number of so many bits. NaN and the infinities, which
// strconv takes, are refused: one in a pose or a route stays in all it feeds.
func finiteParse(s string, bits int) (float64, error) {
	x, err := strconv.ParseFloat(strings.TrimSpace(s), bits)
	if err == nil && (math.IsNaN(x) || math.IsInf(x, 0)) {
		err = fmt.Errorf("%q is not a finite number", s)
	}
	return x, err
}

// linkPose is a link's rot=X,Y,Z in degrees.
func linkPose(v string) ([3]float64, bool) {
	var deg [3]float64
	f := strings.Split(v, ",")
	if len(f) != 3 {
		return deg, false
	}
	for i, s := range f {
		x, err := finiteParse(s, 64)
		if err != nil {
			return deg, false
		}
		deg[i] = x
	}
	return deg, true
}

// controlOn reports whether the panel has a control of that id.
func (r *Rack) controlOn(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.ContainsFunc(r.ctls, func(c racktui.Control) bool { return c.ID == id })
}

// linkColorKnobs are the color knobs a link's colors dial, by key. The page
// carries the swatches', which are colors and no controls here.
var linkColorKnobs = map[string]string{"cb": "ck-color-base", "cm": "ck-color-mid", "ct": "ck-color-top", "cg": "ck-color-bg"}

// linkSet is Set for a link's control. Only the two rings are the operator's
// choice of colors when a link names them (attractor.ColorFollow), as on the
// page: a link with a backdrop alone leaves them following the model.
func (r *Rack) linkSet(id, value string) error {
	r.mu.Lock()
	follow, noted := r.analyzers.colors, maps.Clone(r.opening.set)
	r.mu.Unlock()
	if at, found := strings.CutPrefix(value, attractor.EffectLinkRemembered); found && attractor.EffectLead(id) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.effectsPut(r.effectPanel.Remember(id, at))
		return nil
	}
	err := r.setPlain(id, value)
	r.mu.Lock()
	r.opening.set = noted // the link as a whole says how it is framed
	r.mu.Unlock()
	if id != "gradient-source" && id != "gradient-colors" {
		r.mu.Lock()
		r.analyzers.colors = follow
		r.mu.Unlock()
	}
	return err
}

// linkColorSet dials color knob base to a link's color, six hex digits.
func (r *Rack) linkColorSet(base, hex string) error {
	if _, err := strconv.ParseUint(hex, 16, 32); err != nil || len(hex) != 6 {
		return fmt.Errorf("%q is not a color", hex)
	}
	hue, level := attractor.KnobDial("#" + hex)
	if err := r.linkSet(base+"-hue", strconv.FormatFloat(hue, 'f', 2, 64)); err != nil {
		return err
	}
	return r.linkSet(base+"-lvl", strconv.FormatFloat(level, 'f', 2, 64))
}

// linkSweepSet has the bifurcation diagram sweep the constant with this id,
// of whichever flow it is.
func (r *Rack) linkSweepSet(id string) error {
	flow, idx, ok := attractor.BifSweepOf(id)
	if !ok {
		return fmt.Errorf("%q is no flow's constant", id)
	}
	r.mu.Lock()
	r.analyzers.lastFlow, r.analyzers.bif.flow = flow, flow
	r.sweepOptions(dynamics.Constants(flow))
	r.mu.Unlock()
	return r.Set("bif-sweep", strconv.Itoa(idx))
}

// linkNotesLoad are the keys that carry notes or a palette, and what loads them.
var linkNotesLoad = map[string]func(r *Rack, v string) error{
	attractor.LinkMIDI:        (*Rack).linkMIDILoad,
	attractor.LinkLoop:        (*Rack).linkLoopLoad,
	attractor.LinkBackPalette: (*Rack).backLinkLoad,
}

// linkMIDILoad loads the MIDI file a link carries into the Player, stopped at
// its start as on the page.
func (r *Rack) linkMIDILoad(v string) error {
	b, err := base64.RawURLEncoding.DecodeString(v)
	if err != nil {
		return err
	}
	_, err = r.MIDILoad("link.mid", b)
	return err
}

// linkForget puts the controls back at their defaults, what no control holds
// where the rack opens, and the rings back to following the model.
func (r *Rack) linkForget(defaults map[string]string) {
	for id, v := range defaults {
		_ = r.linkSet(id, v) //nolint:errcheck // the catalog's own value
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.looksReset() // what is on is the link, and no look
	r.cellsForget()
	r.effectPanel.ForgetAll()
	r.outline.Forget()
	r.analyzers.colors.Forget()
	r.analyzers.lastFlow = "lorenz"
	clear(r.mod.routes)
}

// linkModelSet selects the model a link names, posed as the link opens it.
func (r *Rack) linkModelSet(link, model string) error {
	r.openingLink(link)
	err := r.ModelSelect(model)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.opening.linked = false
	if err != nil {
		return fmt.Errorf("the model: %w", err)
	}
	r.followMode(r.colorsModel())
	r.openingPose(r.model())
	r.flatTurning = ""
	return nil
}

// linkDefaults puts back what a link is about to replace, and is what remains to be put
// back of what it does not name.
func (r *Rack) linkDefaults(link string, merge bool, part attractor.LookPart, byKey, defaults map[string]string) map[string]string {
	switch {
	case part != linkWhole:
		r.lookForget(link, part, r.lookDefaults(link, part, byKey, defaults))
	case !merge:
		r.linkKnobsForget(attractor.LookModel(link), defaults)
		r.linkForget(defaults)
		return defaults
	}
	return nil
}

// linkKnobsForget has in defaults the knobs of every model that are off theirs. All INTG
// knobs turn the one integrator, so that of the link's model stands for them.
func (r *Rack) linkKnobsForget(model string, defaults map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	integrator := model + dynamics.IntegratorSuffix
	if _, ok := r.byID[integrator]; !ok {
		integrator = "lorenz" + dynamics.IntegratorSuffix
	}
	for _, m := range attractor.CatalogKeys() {
		for _, id := range attractor.LookParams(m) {
			_, there := r.byID[id]
			if d, ok := r.calib[id]; there && ok && !linkSame(r.value(id), d) && (id == integrator || !strings.HasSuffix(id, dynamics.IntegratorSuffix)) {
				defaults[id] = d
			}
		}
	}
}

// linkPartHas reports whether a load of part takes link key k.
func linkPartHas(part attractor.LookPart, k string) bool {
	return part == linkWhole || attractor.LookPartOf(k) == part
}

// linkUnescaped is a link's value as it is meant, or as it stands if it cannot be read.
func linkUnescaped(v string) string {
	if u, err := url.QueryUnescape(v); err == nil {
		return u
	}
	return v
}

// linkCubeEyeSet takes where the Video Cube's faces are held as seen from out of a
// link's parts.
func (r *Rack) linkCubeEyeSet(parts []string) (applied []string) {
	eye := ""
	for _, p := range parts {
		if v, ok := strings.CutPrefix(p, attractor.LinkCubeEye+"="); ok {
			eye, applied = v, []string{p}
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.videoIn.inside.eye.LinkSet(eye)
	return applied
}
