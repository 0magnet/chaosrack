package attractor

import (
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// linkFloat reads a number out of a link. ok is false for text that is not a
// number, and also for NaN and the infinities: ParseFloat reads "NaN" and
// "Inf" as numbers and returns no error, and a link is text anybody can
// write. One of them in a pose or a step size reaches the model matrix or
// the integrator, and the scene is blank with nothing to say why.
func linkFloat(s string) (float64, bool) {
	v, err := strconv.ParseFloat(s, 32)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

// LinkTextUnescape reads text out of a link. Text with a broken escape in it,
// as a link cut short has, is taken as written.
func LinkTextUnescape(s string) string {
	if t, err := url.PathUnescape(s); err == nil {
		return t
	}
	return s
}

// isAppHash reports whether a URL fragment is one of ours.
//
// A permalink is a mode token, followed by &key=value pairs for whatever is
// not at its default. With everything at its default it is the bare token,
// #lorenz, which is what the rack writes itself; so a bare word is ours when
// it names a model the rack has. Anything else — #about, #links, a plain
// anchor on a page this rack is only part of — belongs to whoever put it
// there.
//
// A bare model name used to count as somebody else's, and since the rack
// writes exactly that, reloading a link to a model at its defaults left the
// rack never writing the fragment again for the rest of the session.
//
// It lives here rather than beside the rest of the permalink code because it
// is pure string handling with no js in it, and that file cannot be built or
// tested off js/wasm. The rule it encodes is the one thing in this area worth
// pinning down with a test.
func isAppHash(h string) bool {
	h = strings.TrimPrefix(h, "#")
	if h == "" {
		return false
	}
	parts := strings.Split(h, "&")
	return len(parts) >= 2 || knownMode(parts[0])
}

// foldedModes are models that became settings of another, and what they are
// there. A link is a promise that what was shared is what is seen, so a link
// to one of these opens the model it is now, set to be it.
//
// The five Platonic solids are the Polyhedron at their Schläfli symbols; the
// Sphere was the Globe without its parallels, so it is the Globe at lat 0.
var foldedModes = map[string]string{
	"tetrahedron":  "polyhedron&p.p=3&p.q=3",
	"cube":         "polyhedron&p.p=4&p.q=3",
	"octahedron":   "polyhedron&p.p=3&p.q=4",
	"dodecahedron": "polyhedron&p.p=5&p.q=3",
	"icosahedron":  "polyhedron&p.p=3&p.q=5",
	"sphere":       "globe&p.lat=0",
}

// wobbulatorModel was the wobbulator while it was a model: the spectrogram of
// what it made of the rack's signal, which is the Spectrogram with it on now.
const wobbulatorModel, wobbulatorPicture = "fvf", "spectrogram"

// ModelNow is what model key is called now, and the switch that has to be on
// for it to be what it was, "" for none.
func ModelNow(key string) (model, on string) {
	if key == wobbulatorModel {
		return wobbulatorPicture, WobbulatorSwitch
	}
	return key, ""
}

// wobbulatorLink is a link to that model, its parts after the name, as it is
// now. Its knobs had keys without the fvf-, and its switch, FX, was on unless said.
func wobbulatorLink(parts []string) string {
	out := []string{wobbulatorPicture}
	fx := false
	for _, p := range parts {
		k, v, _ := strings.Cut(p, "=")
		for _, kind := range []string{"p.", "m."} {
			if name, ok := strings.CutPrefix(k, kind); ok && moduleWobbulator.control("fvf-"+name) != nil {
				p = kind + "fvf-" + name + "=" + v
			}
		}
		fx = fx || k == LinkFVFEffect
		out = append(out, p)
	}
	if !fx {
		out = append(out, LinkFVFEffect+"=1")
	}
	return strings.Join(out, "&")
}

// foldedKeys renames a folded model's own parameter keys to the ones they
// became. The Sphere's meridian count is the Globe's lon, and its stacks and
// radius have no counterpart (the Globe's meridians are already smooth; zoom
// is the size).
var foldedKeys = map[string]map[string]string{
	"sphere": {"p.slices": "p.lon", "p.stacks": "", "p.r": ""},
	// The solids' operator was poly-op, which no link could reach: a link's
	// p.KEY is looked up as MODEL-KEY. On the Polyhedron it is polyhedron-op.
	"tetrahedron":  {"p.poly-op": "p.op"},
	"cube":         {"p.poly-op": "p.op"},
	"octahedron":   {"p.poly-op": "p.op"},
	"dodecahedron": {"p.poly-op": "p.op"},
	"icosahedron":  {"p.poly-op": "p.op"},
}

// tubeLink is the start of a link to the Sound Tube, and tubeLook the key its
// LOOK has in one.
const tubeLink, tubeLook = "soundtube&", "p.look"

// tubeLinkSolid has a link to the Sound Tube that says nothing of its LOOK say
// solid: that was how the tube was drawn when such links were made. A link made
// now always says (serializeState), and the model's name alone is no old view.
func tubeLinkSolid(h string) string {
	if !strings.HasPrefix(strings.TrimPrefix(h, "#"), tubeLink) || strings.Contains(h, "&"+tubeLook+"=") || strings.Contains(h, "&p.soundtube-look=") {
		return h
	}
	return h + "&" + tubeLook + "=1"
}

// migrateHash is link h as it is written now: to what a folded model has become,
// and with the effects as their knobs have them.
func migrateHash(h string) string {
	return insideLink(openingLink(effectLinkMigrate(ruttColorLink(foldedLink(h)))))
}

// foldedLink rewrites a link to a folded model as a link to what it is now,
// keeping everything else it carries. Anything else comes back unchanged.
func foldedLink(h string) string {
	body := strings.TrimPrefix(h, "#")
	parts := strings.Split(body, "&")
	if parts[0] == wobbulatorModel {
		return h[:len(h)-len(body)] + wobbulatorLink(parts[1:])
	}
	to, ok := foldedModes[parts[0]]
	if !ok {
		return tubeLinkSolid(h)
	}
	rename := foldedKeys[parts[0]]
	out := []string{to}
	for _, p := range parts[1:] {
		k, v, _ := strings.Cut(p, "=")
		if nk, ok := rename[k]; ok {
			if nk == "" {
				continue
			}
			p = nk + "=" + v
		}
		out = append(out, p)
	}
	res := strings.Join(out, "&")
	if strings.HasPrefix(h, "#") {
		res = "#" + res
	}
	return res
}

// LinkMigrate is migrateHash, for a native rack loading a page's link.
func LinkMigrate(h string) string { return migrateHash(h) }

// LinkPoseStill reports whether a link holds the model still: it gives a pose
// with rot= and says nothing of auto-rotate. The rack writes rot= only for a
// model at rest, always with ar=0, so only a link written by hand leaves ar=
// out.
func LinkPoseStill(link string) bool {
	posed := false
	for _, part := range strings.Split(link, "&") {
		key, val, _ := strings.Cut(part, "=")
		switch key {
		case "ar":
			return false
		case "rot":
			_, posed = linkAngles(val)
		}
	}
	return posed
}

// linkAngles is a link's rot=X,Y,Z in degrees.
func linkAngles(val string) (deg [3]float64, ok bool) {
	f := strings.Split(val, ",")
	if len(f) != 3 {
		return deg, false
	}
	for i := range f {
		if deg[i], ok = linkFloat(f[i]); !ok {
			return deg, false
		}
	}
	return deg, true
}

// permaCtl maps a hash key to a DOM control. check = checkbox (else the
// element's .value is used; color inputs are stored without the leading #).
type permaCtl struct {
	key   string
	id    string
	check bool
}

// Numeric registry-owned controls (zoom, pans, spin rates, speed, trail,
// line, rainbow, sonify rate/level, …) are NOT listed here: they serialize
// and restore straight from builtControls via their ControlDesc.PermaKey —
// the row below would just duplicate the descriptor. This table now carries
// only the kinds the registry can't express yet: selects, colors, checkboxes.
//
// It is the native rack's too (LinkControls), so it is outside the page's files.
var permaCtls = slices.Concat(panelCtls, moduleSwitchCtls(), []permaCtl{{LinkRackBay, "handles-on", true}})

// panelCtls are the rows for the controls of the panel's markup.
var panelCtls = []permaCtl{
	// The backdrop was carried by nothing at all while it was four switches —
	// none of them was ever enrolled here, so a link with a spectrogram behind
	// the model arrived without one. It is a select now, which is a kind this
	// table can express, so it is in.
	{"bd", "bg-visual", false},
	{"gs", "gradient-source", false},
	{"gc", "gradient-colors", false},
	{"cb", "color-base", false},
	{"cm", "color-mid", false},
	{"ct", "color-top", false},
	{"cg", "color-bg", false},
	{"ar", "auto-rotate", true},
	{"tb", "tbc-sw", true},
	{"pt", "use-points", true},
	{"sw", "swarm-sw", true},
	{"dn", "density-sw", true},
	{"ps", "persist-trail", true},
	{"rb", "ring-sw", true},
	{"pm", "persist-model", true},
	{"pw", "persist-sweep", true},
	{LissajousKeysLink, LissajousKeysID, true},
	{"vo", "grid-ovl", true},
	{"rlp", "radio-loop", true},
	{"rsh", "radio-shuffle", true},
	{"vt", "grid-lbl", true},
	{"vq", "grid-log", true},
	{"vr", "grid-lbl-rec", true},
	{"vw", "view-n", false},
	{"wp", "sweep-p", false},
	{"w2", "sweep2-p", false},
	{"sg", "scope-grat", true},
	{"zb", "beam-rest", true},
	{"rm", "rec-mon-on", true},
	{"vm", "view-mon-on", true},

	{"po", "sect-sw", true},
	{"mb", "mo-beam", true},
	{"mc", "mo-cam", true},
	{"la", "lat-on", true},
	{"rp", "rhythm-preset", false},
	{"ph", "phys-sw", true},
	{"gr", "gradient-reverse", true},
	{"ky", "color-key-sw", true},
	{"bn", "back-negative-sw", true},
	{"wt", "water-touch", true},
	{"sk", "skin-visual", false},
	{"fl", "spect-fill", true},
	{"in", "show-info", true},
	// Which measure MODE is armed for. The points already picked stay out.
	{"me", "measure-mode", false},
}

// Link keys the page and the native rack both read by name.
const (
	LinkRackBay       = "hb"  // the frame's ears and rails, Console's Rack bay
	LinkBifSweep      = "bfs" // the constant the bifurcation diagram sweeps, by its id
	LinkFVFEffect     = "fvx" // the wobbulator's switch, once named FX
	LinkFVFWave       = "fvw" // and its two selectors
	LinkFVFMod        = "fvm"
	LinkRadio         = "radio" // the address on air (radioaddress_js.go)
	LinkMIDI          = "midi"  // the Player's tune, a small MIDI file in base64
	LinkVideoChannels = "vc"    // the Video bay's channels (videochannels.go)
	LinkCubeCamera    = "vce"   // where the camera at the Video Solids stands (modulecubecamera.go)
	LinkVideoPassed   = "vcp"   // how often their faces took the next one (videofaces.go)
	LinkInput         = "inp"   // the input at the knobs, from 1 (inputselect.go)
	LinkLoop          = "loop"  // the Looper's layers (pkg/looper Encode), in base64

)

// moduleSwitchCtls are the rows for the modules' own switches.
func moduleSwitchCtls() (out []permaCtl) {
	for _, s := range moduleSwitches() {
		if s.LinkKey != "" {
			out = append(out, permaCtl{s.LinkKey, s.ID, true})
		}
	}
	return out
}

// LinkControls are the controls a link carries by the table above, by key,
// and Model Out's two (modelOutKeys).
func LinkControls() map[string]string {
	out := make(map[string]string, len(permaCtls))
	out["ov"], out["ol"] = "mo-spd", "mo-lvl"
	for _, c := range permaCtls {
		out[c.key] = c.id
	}
	return out
}

// currentLinkKey is a link's key and value as they are spelled now, for a
// link h written when they were spelled otherwise; not ok for a key that no
// longer says anything.
func currentLinkKey(h, key, val string) (string, string, bool) {
	// fr was the Front SWITCH, which the Fore knob replaced. A link written
	// before that carries fr=1 and no fo, and it meant "all of the model in
	// front of the rack" — which is the knob at +1. Translated rather than
	// ignored, because a permalink is a promise that what you shared is what
	// they see, and silently dropping it would put the model behind the rack
	// for everyone holding an old link.
	if key == "fr" {
		if val == "1" && !strings.Contains(h, "&fo=") {
			key, val = "fo", "1"
		} else {
			return "", "", false
		}
	}
	// sk was the Spectro-skin SWITCH, which the skin SELECTOR replaced when
	// the terminal and the desk became skins too. A link written before that
	// carries sk=1, meaning the one skin there was; the selector spells that
	// "spectrogram". Same key, because the meaning is the same — what is
	// painted on the model — and a link should not stop working over a
	// widening.
	if key == "sk" {
		switch val {
		case "1":
			val = "spectrogram"
		case "0":
			val = ""
		}
	}
	// gc=1 was the mono palette, which is now the src ring's OFF position: the
	// map ring has no such value to be set to, so a link written before the
	// split would silently land on nothing and the trace would come up colored.
	// Translated rather than dropped, because a permalink records a LOOK and
	// "one flat color" is one somebody chose.
	if key == "gc" && val == "1" {
		key, val = "gs", strconv.Itoa(GradientSourceOff)
	}
	return key, val, true
}

// LinkKeyCurrent is currentLinkKey, for a native rack loading a page's link.
func LinkKeyCurrent(link, key, val string) (string, string, bool) {
	return currentLinkKey(link, key, val)
}
