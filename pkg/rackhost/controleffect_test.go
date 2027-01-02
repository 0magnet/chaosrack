//go:build !js

package rackhost

import (
	"cmp"
	"encoding/base64"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/looper"

	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// What a turn must change to count: the scene's mean pixel in 255ths, the
// speakers' samples, or a screen or readout elsewhere on the panel. A trial
// run twice comes out the same to the bit, so any change is the control's.
const (
	effectScene = 0.01
	effectSound = 0.0005
)

func (e effect) felt() bool {
	return e.scene > effectScene || e.sound > effectSound || e.screen > effectScene || e.parts > 0
}

// size orders effects, the larger the plainer.
func (e effect) size() float64 {
	return e.scene + 1000*e.sound + e.screen + float64(e.parts)/1000
}

// controlTried is what came of one control's trials.
type controlTried struct {
	id, module, model string
	best              effect
	turns             []string // each value it was turned to, and what that changed
	failed            error
	took              time.Duration
}

// controlsTry turns each of ctls low and high in the state it matters in,
// four at a time, until one turn is felt.
func controlsTry(t *testing.T, ctls []racktui.Control) []controlTried {
	t.Helper()
	owner := controlOwners(t)
	var mu sync.Mutex
	stills := map[string]func() outcome{}
	still := func(tr trial) outcome {
		mu.Lock()
		run := stills[tr.key("", "")]
		if run == nil {
			run = sync.OnceValue(func() outcome { return tr.run("", "") })
			stills[tr.key("", "")] = run
		}
		mu.Unlock()
		return run()
	}
	out := make([]controlTried, len(ctls))
	turn := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i := range ctls {
		wg.Go(func() {
			turn <- struct{}{}
			defer func() { <-turn }()
			c := ctls[i]
			tr := trialFor(&c, owner)
			for j := 0; j+1 < len(tr.sets); j += 2 {
				if tr.sets[j] == c.ID {
					c.Value = tr.sets[j+1]
				}
			}
			began := time.Now()
			out[i] = controlTry(&c, tr, still(tr))
			out[i].took = time.Since(began)
		})
	}
	wg.Wait()
	return out
}

func controlTry(c *racktui.Control, tr trial, still outcome) controlTried {
	got := controlTried{id: c.ID, module: c.Module, model: tr.model, failed: still.err}
	if still.err != nil {
		return got
	}
	to := tr.tries
	if to == nil {
		to = ends(c)
	}
	for _, v := range to {
		if v == c.Value {
			continue
		}
		turned := tr.run(c.ID, v)
		if turned.err != nil {
			got.failed = cmp.Or(got.failed, turned.err)
			continue
		}
		e := still.apart(turned)
		got.turns = append(got.turns, fmt.Sprintf("%s:%.2f/%.4f/%.2f/%d", v, e.scene, e.sound, e.screen, e.parts))
		if e.size() > got.best.size() {
			got.best = e
		}
		if e.felt() {
			break
		}
	}
	return got
}

// TestControlsAreFelt turns every control of the rack in a state it matters
// in, and wants the picture, the sound or a readout to change. By default it
// takes one in controlShare of them, and fewer of the published flows' knobs,
// which one table makes; CONTROL_ALL=1 takes them all (make
// control-check), and CONTROL_TABLE=FILE writes what each changed.
func TestControlsAreFelt(t *testing.T) {
	if testing.Short() {
		t.Skip("runs hundreds of racks")
	}
	table, only := os.Getenv("CONTROL_TABLE"), strings.Fields(os.Getenv("CONTROL_ONLY"))
	all := os.Getenv("CONTROL_ALL") != "" || table != "" || len(only) > 0
	r := newRack(t)
	named := map[string]bool{}
	for _, f := range dynamics.NamedFlows {
		named[f.Key] = true
	}
	for _, m := range dynamics.NamedMaps {
		named[m.Key] = true
	}
	var ctls []racktui.Control
	for i, c := range r.ctls {
		if bankOnly(c.ID) || len(r.paging.insideOf[c.ID]) > 0 {
			continue // as the control or the model's knob that it stands for (bankpages_test.go)
		}
		share := controlShare
		if key, _, _ := strings.Cut(c.ID, "-"); named[key] {
			share *= 5
		}
		if len(only) > 0 && !slices.ContainsFunc(only, func(p string) bool { return strings.HasPrefix(c.ID, p) }) {
			continue
		}
		if all || i%share == 0 {
			ctls = append(ctls, c)
		}
	}
	start := time.Now()
	tried := controlsTry(t, ctls)
	t.Logf("%d controls in %v", len(tried), time.Since(start).Round(time.Second))
	slow := slices.SortedFunc(slices.Values(tried), func(a, b controlTried) int { return cmp.Compare(b.took, a.took) })
	for _, c := range slow[:min(len(slow), 12)] {
		t.Logf("%v for %s", c.took.Round(time.Millisecond), c.id)
	}
	var rows strings.Builder
	for _, c := range tried {
		why := unfeltReason(c.id)
		fmt.Fprintf(&rows, "%s\t%s\t%s\t%.3f\t%.5f\t%.3f\t%d\t%s\t%s\t%s\t%v\n", c.id, c.module, c.model,
			c.best.scene, c.best.sound, c.best.screen, c.best.parts, c.best.what, strings.Join(c.turns[:min(len(c.turns), 6)], " "), why, c.failed)
		felt := c.best.felt()
		switch {
		case felt && why != "":
			t.Errorf("%s changes something now (%s): take it out of unfelt", c.id, c.best.what)
		case !felt && why == "" && c.failed != nil:
			t.Errorf("%s: %v", c.id, c.failed)
		case !felt && why == "":
			t.Errorf("%s changes nothing on %s: %s", c.id, c.model, strings.Join(c.turns, " "))
		}
	}
	if table != "" {
		if err := os.WriteFile(table, []byte(rows.String()), 0o600); err != nil { //nolint:gosec // G703: the file the caller names
			t.Fatal(err)
		}
	}
}

// controlShare is how many controls there are to each one the plain test
// tries.
const controlShare = 5

// unfelt are the controls this test cannot see working: id
// prefixes, the reason, and whether the page does what the native rack does not, as
// testdata/differences.tsv then says.
var unfelt = []struct {
	ids, why string
	differs  bool
}{
	{"mixer-echo", "needs a capture of the speakers (apart_test.go)", false},
	{"midi-sw", "waits for a MIDI device (midi_test.go), which is heard on Linux only", true},
	{"cam-sw jam-sw mixer-mic", "opens the camera, a microphone or the network", false},
	{"radio-pos radio-loop radio-shuffle", "plays the songs of --music, and there are none", false},
	{"video-pos video-loop video-sound video-power", "plays the videos of --videos, and there are none", false},
	{"video-monitor", "shows what the Video has on, and nothing is", false},
	{"inside-layer", "says which model a hand on the scene has (insidehand_test.go)", false},
	{"reveal-start", "starts what runs by itself here, and springs back (reveal_test.go)", false},
	{"videocube-hear videocube-focus videocube-width", "says how the videos and stations on the faces are heard, and there are none (facesounds_test.go)", false},
	{"videocube-channel", "says which channel the Video bay is at, and the faces keep theirs (videochannels_test.go)", false},
	{"videocube-tv", "puts live stations on the faces, which only the page plays (facemodels_test.go)", false},
	{"videocube-endless", "changes only what faces turned away have, for when they are seen again (videosolid_test.go)", false},
	{"video-all", "chooses among the TV stations, whose list is not asked for here (stations_test.go)", false},
	{"rec-region-sw rec-sw", "waits for a drag on the scene, or starts a take, which writes a file (recordregion_test.go)", false},
	{"room-level room-cal room-do-load", "is for a press of MEASURE and its microphone (room_test.go)", false},
	{"persist-model persist-sweep persist-fade", "the GPU keeps the lines, and this picture is drawn without one", true},
	{"shader-e shader-f shader-g shader-h", "the built-in shaders have four controls: these are for a file's", false},
	{"stlfile-path midi-path", "names a file", false},
	{"string-play string-note", "waits for a hand on the figure (handsound_test.go)", false},
	{"fvf-rout", "asks a server, and the native rack has none", true},
	{"syn-name", "names the preset being saved", false},
	{"preset-list preset-name", "is for the presets saved, and there are none (presets_test.go)", false},
	{"syn-outl", "holds a frozen curve as text", false},
	{"measure-mode water-touch grid-back basins-hand escape-hand lyapunovmap-hand knobmap-hand buddhabrot-hand mandelbulb-hand mandelbox-hand quatjulia-hand", "waits for the mouse on the picture", false},
	{"looks-bank looks-store looks-change looks-length looks-start looks-chain looks-every looks-carry looks-shape", "says how a look comes, or is the projector's (looks_test.go)", false},
	{"look-pad-", "brings its look on the next bar (looks_test.go)", false},
	{"xy-lag oscilloscope-lag", "is for a source of one channel, and a native capture has two", true},
	{"grid-lbl show-info fullscreen-sw", "the window draws it over the picture", false},
	{"desk-pass", "is where the mouse goes", true},
	{"handles-on", "adds the frame to the panel, and only what was there is compared (rackstand_test.go)", false},
	{"desk-contain", "is the page's alone: a native window stands on the person's own desktop", true},
}

func unfeltReason(id string) string {
	if strings.HasPrefix(id, "mix-") && (strings.HasSuffix(id, "-scl") || strings.HasSuffix(id, "-scr")) {
		return "carries a scene's own sound, which only the page plays"
	}
	if mode, ok := strings.CutSuffix(id, dynamics.HoldSuffix); ok && dynamics.HoldKnown(mode) && dynamics.HoldLoops(mode) == 0 {
		return "no loop was found in this flow; its readout says so"
	}
	if mode, ok := strings.CutSuffix(id, dynamics.HoldLoopSuffix); ok && dynamics.HoldKnown(mode) && dynamics.HoldLoops(mode) < 2 {
		return "this flow has no second loop to change to"
	}
	for _, u := range unfelt {
		for _, p := range strings.Fields(u.ids) {
			if strings.HasPrefix(id, p) {
				return u.why
			}
		}
	}
	return ""
}

// controlOwners are the models each control of the model bank is drawn for.
func controlOwners(t *testing.T) map[string][]string {
	t.Helper()
	cat, err := rackcatalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for m, b := range cat.Banks {
		for id := range b.Ctls {
			out[id] = append(out[id], m)
		}
	}
	for id := range out {
		slices.Sort(out[id])
	}
	return out
}

// trialRule is what the controls whose ids start with one of ids are tried
// with.
type trialRule struct {
	ids  string
	with trial
}

// trialRules are the states in which controls matter, the first that fits
// winning. A control that no rule names is tried on the first model that has
// it, or on the Lorenz with a short trail.
var trialRules = []trialRule{
	// Colors, and what is behind and on the model.
	{"ck-color-mid-", trial{sets: []string{"gradient-colors", "3"}}},
	{"ck-color-base-", trial{sets: []string{"gradient-source", "5"}}},
	{"phosphor", trial{model: "xy"}},
	{"ck-color-bg-hue", trial{sets: []string{"ck-color-bg-lvl", "60"}}},
	{"rainbow-freq palette-", trial{sets: []string{"gradient-colors", "5"}}},
	{"gradient-reverse", trial{sets: []string{"gradient-colors", "5"}}},
	{"color-key-sw", trial{model: "lorenz"}},
	{"edit-back", trial{model: "lorenz", sets: []string{"bg-visual", "terminal"}, then: []string{"gradient-source", "0", "gradient-colors", "8"}}},
	{"flame-var", trial{model: "flame", mute: true, sets: []string{"flame-bend", "0.6"}, size: 40}},
	{"persist-fade", trial{sets: []string{"persist-model", "1", "persist-fade", "2", "rotation-controls-y", "1"}, size: 60}},
	{"color-lock", trial{model: "takens", rise: true, sets: []string{"gradient-source", "6"}, size: 30}},
	{"skin-visual", trial{model: "globe"}},
	{"spect-fill", trial{model: "spectrogram", size: 20}},
	{"water-foam", trial{model: "torus", sets: []string{"bg-visual", "water", "model-fore", "0", "rotation-controls-y", "1"}, size: 100}},
	{"water-", trial{model: "torus", sets: []string{"bg-visual", "water", "water-drive", "60", "water-amount", "100"}, size: 24}},
	{"model-fore", trial{model: "torus", sets: []string{"bg-visual", "water", "water-drive", "60", "water-amount", "100"}, size: 24}},
	{"rec-sw", trial{tries: []string{}}}, // it would write a take
	{"dash-duty", trial{model: "lorenz", tries: []string{"200"}, size: 30}},
	// Trails.
	{"density-sw", trial{model: "henon"}},
	{"ring-sw", trial{model: "lorenz", mute: true}},
	{"beam-rest", trial{model: "takens", mute: true, size: 30}},
	{"sect-sw", trial{sets: []string{"trail-slider", "8000"}, size: 40}},
	{"sect-", trial{sets: []string{"sect-sw", "1"}, size: 40}},
	// The Grid.
	{"sweep-lo sweep-hi sweep-drift", trial{model: "torus", sets: []string{"view-n", "2", "sweep-p", "1"}}},
	{"sweep-p sweep2-p", trial{model: "torus", sets: []string{"view-n", "2"}}},
	{"grid-page", trial{model: "torus", sets: []string{"view-n", "1", "sweep-p", "cmap"}}},
	{"grid-ovl grid-log", trial{model: "torus", sets: []string{"view-n", "2", "sweep-p", "1"}}},
	{"grid-focus", trial{model: "torus", sets: []string{"view-n", "2"}, tries: []string{"1"}, then: []string{"gradient-source", "0"}}},
	{"cell-clear", trial{model: "torus", sets: []string{"view-n", "2", "grid-focus", "1", "gradient-source", "0"}}},
	{"mutate-amount", trial{model: "torus", then: []string{"mutate-near", "1"}}},
	{"mutate-back", trial{model: "torus", sets: []string{"mutate-random", "1"}}},
	{"mutate-", trial{model: "torus"}},
	{"lissajou-keys", trial{model: "lissajou", held: true, mute: true, size: 20}},
	// Sources of sound.
	{"gen-x-atk gen-x-dcy", trial{sets: []string{"gen-x-out", "4", "gen-x-wave", "0", "gen-x-env", "rpt", "mix-sl-g1", "1"}, mute: true}},
	{"gen-y-atk gen-y-dcy", trial{sets: []string{"gen-y-out", "4", "gen-y-wave", "0", "gen-y-env", "rpt", "mix-sl-g2", "1"}, mute: true}},
	{"gen-z-atk gen-z-dcy", trial{sets: []string{"gen-z-out", "4", "gen-z-wave", "0", "gen-z-env", "rpt", "mix-sl-g3", "1"}, mute: true}},
	{"gen-v-atk gen-v-dcy", trial{sets: []string{"gen-v-lvl", "80", "gen-v-out", "4", "gen-v-wave", "0", "gen-v-env", "rpt", "mix-sl-g4", "1"}, mute: true}},
	{"gen-x-", trial{sets: []string{"gen-x-out", "4", "gen-x-wave", "0", "mix-sl-g1", "1"}, mute: true}},
	{"gen-y-", trial{sets: []string{"gen-y-out", "4", "gen-y-wave", "0", "mix-sl-g2", "1"}, mute: true}},
	{"gen-z-", trial{sets: []string{"gen-z-out", "4", "gen-z-wave", "0", "mix-sl-g3", "1"}, mute: true}},
	{"gen-v-", trial{sets: []string{"gen-v-lvl", "80", "gen-v-out", "4", "gen-v-wave", "0", "mix-sl-g4", "1"}, mute: true}},
	{"gen-solo", trial{sets: []string{"gen-x-out", "4", "gen-x-wave", "0", "gen-y-out", "4", "gen-y-wave", "1", "mix-sl-g1", "1", "mix-sl-g2", "1"}, mute: true}},
	{"mo-spd mo-lvl", trial{sets: []string{"mix-sl-mx", "1", "mix-sr-my", "1"}, mute: true}},
	{"mo-beam", trial{model: "globe", sets: []string{"mo-spd", "-48"}}},
	{"mo-cam", trial{model: "globe", sets: []string{"mo-spd", "-48", "mo-beam", "1"}}},
	{"basins-hear", trial{sets: []string{"mix-sl-mx", "1", "mix-sr-my", "1", "mo-lvl", "100"}, mute: true}},
	{"mixer-", trial{sets: append([]string{"mix-rl-ky", "1", "mix-rr-ky", "1", "mix-ma-ky", "1", "mix-mb-ky", "1"}, mixerSources...), keys: true, model: "xy", mute: true}},
	// The Synth.
	{"syn-part syn-tilt syn-inhm syn-strk syn-uni syn-damp syn-body", trial{sets: synthHeld("syn-str", "1"), keys: true, mute: true}},
	{"syn-crat", trial{sets: synthHeld("syn-chor", "1", "syn-wave", "1"), keys: true, mute: true}},
	{"syn-prat", trial{sets: synthHeld("syn-pan", "1", "syn-wave", "1"), keys: true, mute: true}},
	{"syn-shape syn-outl", trial{sets: synthHeld("syn-wave", "1"), keys: true, mute: true}},
	{"syn-mrph", trial{model: "polyhedron", sets: synthHeld("syn-wave", "1", "syn-shape", "outline", "syn-outl", "1.2ABBP-H_H_AA"), keys: true, mute: true, size: 16}},
	{"syn-frz", trial{model: "takens", sets: synthHeld("syn-wave", "1", "syn-shape", "outline"), keys: true, then: []string{"MODEL", "lorenz"}, size: 20}},
	{"syn-det2", trial{sets: synthHeld("syn-wav2", "1"), keys: true, mute: true}},
	{"syn-rato syn-indx syn-idec", trial{sets: synthHeld("syn-fm", "1"), keys: true, mute: true}},
	{"syn-tone syn-ndec", trial{sets: synthHeld("syn-nse", "1"), keys: true, mute: true}},
	{"syn-brgt syn-dark syn-fdec syn-reso", trial{sets: synthHeld("syn-wave", "1", "syn-shape", "sawtooth", "syn-brgt", "20", "syn-dark", "3", "syn-fdec", "0.1"), keys: true, mute: true}},
	{"syn-scal syn-root", trial{sets: synthHeld("syn-wave", "1", "syn-tune", "1"), keys: true, mute: true}},
	{"syn-dec syn-ktrk", trial{sets: []string{"syn-sus", "0", "syn-dec", "0.3", "trail-slider", "1000"}, keys: true, mute: true}},
	{"syn-phas", trial{sets: synthHeld("syn-rstk", "stack", "syn-rel", "3", "syn-wave", "1"), keys: true, again: true, mute: true}},
	{"syn-rstk", trial{sets: synthHeld("syn-rel", "3", "syn-wave", "1"), keys: true, again: true, mute: true}},
	{"syn-lfon", trial{sets: synthHeld("syn-lfod", "1", "syn-wave", "1"), keys: true, mute: true, tries: []string{"16", "8"}, size: 16}},
	{"syn-enot", trial{sets: synthHeld("syn-echo", "1", "syn-etim", "0.05"), keys: true, mute: true, tries: []string{"16", "8"}, size: 16}},
	{"syn-lfor syn-lfow syn-lfot", trial{sets: synthHeld("syn-lfod", "1", "syn-wave", "1"), keys: true, mute: true, size: 16}},
	{"syn-etim syn-efbk", trial{sets: synthHeld("syn-echo", "1", "syn-etim", "0.05"), keys: true, mute: true, size: 16}},
	{"syn-vsiz", trial{sets: synthHeld("syn-verb", "1"), keys: true, mute: true}},
	{"syn-arp", trial{sets: synthHeld("syn-wave", "0.5", "syn-arp", "up"), held: true, mute: true, size: 20}},
	{"syn-wxt syn-wyt syn-wzt", trial{sets: synthHeld("syn-wxd", "1", "syn-wyd", "1", "syn-wzd", "1", "syn-wave", "1", "syn-str", "1", "wander-rate", "40"), keys: true, mute: true, size: 16}},
	{"syn-wxd syn-wyd syn-wzd", trial{sets: synthHeld("syn-wave", "1", "syn-str", "1", "syn-brgt", "8", "syn-dark", "8", "wander-rate", "40"), keys: true, mute: true, size: 16}},
	{"syn-att syn-atd", trial{sets: synthHeld("syn-wave", "1", "syn-str", "0", "syn-atd", "1", "syn-brgt", "8", "syn-dark", "8", "syn-lfor", "8"), keys: true, lean: true, mute: true, size: 16}},
	{"syn-tch", trial{sets: synthHeld("syn-wave", "1", "syn-shape", "sawtooth"), keys: true, lean: true, mute: true}},
	{"syn-sync", trial{sets: synthHeld("syn-wav2", "1", "syn-shape", "sawtooth"), keys: true, mute: true}},
	{"syn-mout", trial{sets: synthHeld("syn-wave", "1", "syn-shape", "sawtooth", "syn-vowl", "1"), keys: true, mute: true}},
	{"syn-feed", trial{sets: []string{"syn-fdsw", "1"}, mute: true, size: 16}},
	{"syn-fdsw", trial{mute: true, size: 16}},
	{"syn- keys-lvl", trial{sets: synthHeld("syn-wave", "0.5"), keys: true, mute: true}},
	// The Drums and the Matrix.
	{"drm-flow", trial{mute: true, size: 40}},
	{"drm-", trial{hits: true, mute: true, size: 12}},
	{"tm-clock", trial{sets: synthHeld("syn-lfod", "1", "syn-lfon", "16", "syn-wave", "1", "tm-run", "0"), keys: true, mute: true, size: 20}},
	{"tm-duck tm-duckr tm-duckf", trial{pads: true, keys: true, mute: true, sets: []string{"syn-preset", "organ", "tm-duck", "-0.9", "tm-duckf", "all"}, size: 20}},
	{"tm-accent tm-swing tm-root tm-wave tm-decay tm-lvl tm-", trial{pads: true, mute: true, size: 20}},
	{"rhythm-", trial{pads: true, mute: true, size: 20}},
	// The measuring instruments.
	{"wf-win", trial{look: true, rise: true, size: 160}},
	{"lufs-target thd- lufs- wf- counter-", trial{look: true, rise: true, size: 60}},
	{"scope-tmode", trial{sets: append(scopeSets("scope", "2"), "scope-trig", "1", "gen-x-wave", "off")}},
	{"scope2-tmode", trial{sets: append(scopeSets("scope2", "0"), "scope2-trig", "1", "gen-x-wave", "off")}},
	{"scope3-tmode", trial{sets: append(scopeSets("scope3", "0"), "scope3-trig", "1", "gen-x-wave", "off")}},
	{"scope4-tmode", trial{sets: append(scopeSets("scope4", "0"), "scope4-trig", "1", "gen-x-wave", "off")}},
	{"scope-", trial{sets: scopeSets("scope", "2")}},
	{"scope2-", trial{sets: scopeSets("scope2", "0")}},
	{"scope3-", trial{sets: scopeSets("scope3", "0")}},
	{"scope4-", trial{sets: scopeSets("scope4", "0")}},
	// The Video scopes, and the two of them that are models.
	{"inside-model inside-size inside-frame inside-pos-x inside-pos-y inside-x inside-y inside-z inside-rate-x inside-rate-y inside-rate-z", trial{model: "ruttetra", mute: true, sets: []string{"inside-model", "globe", "rotation-controls-y", "0.5"}, size: 20}},
	{"vsc-level vsc-rate", trial{model: "ruttetra", mute: true, sets: []string{"video-band", "TEST", "video-power", "1", "vsc-rate", "0.5"}, size: 20}},
	{"vsc-", trial{video: true, mute: true, size: 20}},
	{"ccloud- wave3d-", trial{video: true, mute: true, size: 20}},
	// The Broadcast, on the test bars.
	{"slow-", trial{model: "slowscan", mute: true, sets: []string{"slow-send", "robot8", "mix-rl-fx", "1", "mix-rr-fx", "1"}, size: 40}},
	{"drawn-time", trial{model: "spectrogram", video: true, mute: true, sets: []string{"drawn-play", "scan", "mix-rl-fx", "1", "mix-rr-fx", "1"}, size: 40}},
	{"drawn-", trial{model: "spectrogram", video: true, mute: true, sets: []string{"drawn-play", "hold", "drawn-pos", "30", "mix-rl-fx", "1", "mix-rr-fx", "1"}, size: 40}},
	{"air-delay", trial{video: true, mute: true, model: "globe", sets: []string{"skin-visual", "camera", "air-ghost", "0.6"}, size: 20}},
	{"air-", trial{video: true, mute: true, model: "globe", sets: []string{"skin-visual", "camera"}, size: 20}},
	// The Video bay's live effects.
	{"vfx-mir-", trial{model: "globe", video: true, mute: true, sets: []string{"skin-visual", "camera", "vfx-mir-on", "1"}, size: 20}},
	{"vfx-key-wide", trial{model: "globe", video: true, mute: true, sets: []string{"skin-visual", "camera", "vfx-key-on", "1", "vfx-key-hue", "80"}, size: 20}},
	{"vfx-key-", trial{model: "globe", video: true, mute: true, sets: []string{"skin-visual", "camera", "vfx-key-on", "1"}, size: 20}},
	{"vfx-col-", trial{model: "globe", video: true, mute: true, sets: []string{"skin-visual", "camera", "vfx-col-on", "1"}, size: 20}},
	{"vfx-edg-", trial{model: "globe", video: true, mute: true, sets: []string{"skin-visual", "camera", "vfx-edg-on", "1"}, size: 20}},
	{"vfx-fbk-", trial{model: "globe", video: true, mute: true, sets: []string{"skin-visual", "camera", "vfx-fbk-on", "1"}, size: 20}},
	{"vfx-lev-", trial{model: "globe", video: true, mute: true, sets: []string{"skin-visual", "camera"}, size: 20}},
	{"cubecam-", trial{model: "videocube", mute: true, sets: []string{"inside-model", "globe", "videocube-faces", "4", "cubecam-rate-y", "0.5"}, size: 40}},
	{"reveal-", trial{model: "globe", mute: true, sets: []string{"auto-rotate", "1", "rotation-controls-y", "0.5", "reveal-effect", "films", "reveal-width", "20"}, size: 40}},
	{"vfx-mag-str", trial{model: "globe", video: true, mute: true, sets: []string{"skin-visual", "camera"}, size: 20}},
	{"vfx-mag-turn", trial{model: "globe", video: true, mute: true, sets: []string{"skin-visual", "camera", "vfx-mag-str", "60", "vfx-mag-tilt", "90"}, size: 20}},
	{"vfx-mag-", trial{model: "globe", video: true, mute: true, sets: []string{"skin-visual", "camera", "vfx-mag-str", "60"}, size: 20}},
	{"vfx-trl-", trial{model: "globe", video: true, mute: true, sets: []string{"skin-visual", "camera", "vfx-trl-on", "1"}, size: 20}},
	// The Mod matrix.
	{"modmx-dest", trial{sets: []string{"modmx-dest", "lorenz-r"}, tries: []string{"view-spinx"}, route: "lorenz-r=mono~1,1,1,1,1,1,1,1~0.3", then: []string{"modmx-depth", "1"}}},
	{"modmx-", trial{sets: []string{"modmx-dest", "lorenz-r"}, route: "lorenz-r=mono~1,1,1,1,1,1,1,1~0.3"}},
	// Models that wait for something.
	{"stext-", trial{model: "scopetext"}},
	{"bif-drive", trial{model: "bifurcation", tries: []string{"1"}, size: 20}},
	{"bif-sweep", trial{model: "bifurcation", tries: []string{"2", "0"}, size: 20}},
	{"bif-depth", trial{model: "bifurcation", sets: []string{"bif-drive", "1"}, size: 20}},
	{"globe-rev", trial{model: "globe", sets: []string{"globe-par", "1", "globe-lat", "9"}}},
	{"globe-par", trial{model: "globe"}},
	{"custom-", trial{model: "custom"}},
	{"gyroid-ripple gyroid-speed", trial{model: "gyroid", keys: true, mute: true, sets: append([]string{"gyroid-ripple", "1"}, chordHeard...), size: 20}},
	{"gyroid-chord", trial{model: "gyroid", held: true, mute: true, size: 20}},
	{"hyperrossler-", trial{model: "hyperrossler", sets: []string{"trail-slider", "20000"}, size: 20}},
	{"smorph-rate", trial{model: "sprottmorph", sets: []string{"smorph-rate", "10"}, size: 60}},
	{"turtle-grav turtle-fric turtle-bounce turtle-spin", trial{model: "turtle", sets: []string{"turtle-mod", "11", "phys-sw", "1"}, size: 40}},
	{"phys-sw", trial{model: "turtle", size: 20}},
	{"turtle-cycle", trial{model: "turtle", sets: []string{"turtle-cycle", "1"}, size: 40}},
	{"turtle-mul", trial{model: "turtle", sets: []string{"turtle-seq", "0"}}},
	{"ga-yb ga-yc ga-yd", trial{model: "graphicartist", sets: []string{"ga-hb", "2.3", "ga-hc", "12.4", "ga-hd", "1.3"}}},
	{"pong-pad-l", trial{model: "pong", size: 20}},
	{"pong-", trial{model: "pong", size: 200}},
	{"bounce-height", trial{model: "bounceball", size: 40, then: []string{"model-sw-0", "1"}}},
	{"model-sw-2", trial{model: "custom", sets: []string{"custom-eq-3", "x-w", "custom-eq-0", "sigma*(y-x)+w"}, size: 20}},
	{"model-sw-", trial{model: "custom", size: 20}},
	{"bounce-", trial{model: "bounceball", size: 40}},
	{"xy-lag", trial{model: "xy", mono: true}},
	{"xy-", trial{model: "xy"}},
	{"oscilloscope-basis oscilloscope-gain oscilloscope-win oscilloscope-smooth", trial{model: "oscilloscope", sets: []string{"oscilloscope-input", "2"}, size: 60}},
	{"oscilloscope-", trial{model: "oscilloscope", mute: true, size: 60}},
	{"takens-turn", trial{model: "takens", sets: []string{"takens-dim", "5"}, size: 20}},
	{"takens-axes", trial{model: "takens", sets: []string{"takens-dim", "5"}}},
	{"stereo-span", trial{model: "stereo", sets: []string{"stereo-axes", "1"}}},
	{"stereo-tau", trial{model: "stereo", sets: []string{"stereo-axes", "0"}}},
	{"stereo-tsrc stereo-tcpl stereo-lvl stereo-hyst stereo-trun stereo-hold stereo-tpos", trial{model: "stereo", sets: []string{"stereo-axes", "1", "stereo-trig", "1", "stereo-win", "30"}, size: 20}},
	{"fx-on", trial{sets: effectsOn("fx-on", "0", "fx-driv", "0.6"), keys: true, mute: true, size: 20}},
	{"fx-src fx-wet fx-gain", trial{sets: effectsOn("fx-driv", "0.6"), keys: true, mute: true, size: 20}},
	{"fx-mout", trial{sets: effectsOn("fx-vowl", "1"), keys: true, mute: true, size: 20}},
	{"fx-etim fx-efbk", trial{sets: effectsOn("fx-echo", "0.6", "fx-etim", "0.1"), keys: true, mute: true, size: 20}},
	{"fx-vsiz", trial{sets: effectsOn("fx-verb", "0.6"), keys: true, mute: true, size: 20}},
	{"fx-flt-", trial{sets: effectsOn("fx-flt-on", "1"), keys: true, mute: true, size: 20}},
	{"fx-phs-", trial{sets: effectsOn("fx-phs-on", "1"), keys: true, mute: true, size: 20}},
	{"fx-flg-", trial{sets: effectsOn("fx-flg-on", "1"), keys: true, mute: true, size: 20}},
	{"fx-cru-", trial{sets: effectsOn("fx-cru-on", "1"), keys: true, mute: true, size: 20}},
	{"fx-shf-", trial{sets: effectsOn("fx-shf-on", "1"), keys: true, mute: true, size: 20}},
	{"fx-stu-", trial{sets: effectsOn("fx-stu-on", "1", "fx-stu-time", "0.05"), keys: true, mute: true, size: 30}},
	{"fx-mdl-", trial{sets: effectsOn("fx-mdl-on", "1"), keys: true, mute: true, size: 20}},
	{"fx-voc-", trial{sets: effectsOn("fx-voc-on", "1"), keys: true, mute: true, size: 20}},
	{"fx-str-", trial{sets: effectsOn("fx-str-on", "1"), keys: true, mute: true, size: 20}},
	{"fx-pit-", trial{sets: effectsOn("fx-pit-on", "1"), keys: true, mute: true, size: 20}},
	{"fx-frz-evry", trial{sets: effectsOn("fx-frz-on", "1"), keys: true, mute: true, tries: []string{"0.1"}, size: 40}},
	{"fx-frz-", trial{sets: effectsOn("fx-frz-on", "1"), keys: true, mute: true, size: 30}},
	{"fx-grn-", trial{sets: effectsOn("fx-grn-on", "1"), keys: true, mute: true, size: 40}},
	{"fx-tap-time", trial{sets: effectsOn("fx-tap-on", "1"), then: []string{"fx-tap-stop", "1"}, keys: true, mute: true, size: 30}},
	{"fx-tap-", trial{sets: effectsOn("fx-tap-on", "1"), keys: true, mute: true, size: 40}},
	{"fx-", trial{sets: effectsOn(), keys: true, mute: true, size: 20}},
	{"fvf-fx", trial{model: "spectrogram", size: 20}},
	{"fvf-", trial{model: "spectrogram", sets: []string{"fvf-fx", "1", "fvf-mix", "0.8"}, size: 20}},
	{"rec-dim", trial{model: "recurrence", sets: []string{"rec-src", "1"}, size: 20}},
	{"rec-src rec-win rec-eps", trial{model: "recurrence", size: 20}},
	{"spect-", trial{model: "spectrogram", size: 30}},
	{"xf-", trial{model: "xfer", size: 60}},
	{"wfall-swap", trial{model: "waterfall", sets: []string{"gen-x-wave", "swp", "gen-x-out", "1"}, size: 100}},
	{"wfall-", trial{model: "waterfall", sets: []string{"wfall-src", "1"}, size: 60}},
	{"rta-", trial{model: "rta", size: 30}},
	{"songsphere-keep", trial{model: "songsphere", keys: true, mute: true, sets: chordHeard, size: 20}},
	{"songsphere-fade", trial{model: "songsphere", keys: true, mute: true, sets: chordHeard, size: 100}},
	{"harmony-key harmony-scale", trial{model: "harmony", keys: true, mute: true, sets: append([]string{"harmony-chord", "1"}, chordHeard...), size: 20}},
	{"harmony-", trial{model: "harmony", keys: true, mute: true, sets: chordHeard, size: 20}},
	{"songsphere-", trial{model: "songsphere", keys: true, mute: true, sets: chordHeard, size: 20}},
	{"string-", trial{model: "string", keys: true, mute: true, size: 20}},
	{"padic-move", trial{model: "padic", mute: true, sets: []string{"padic-slide", "1", "padic-move", "0"}, size: 40}},
	{"padic-", trial{model: "padic", mute: true, sets: []string{"padic-dim", "1", "padic-slide", "1"}, size: 20}},
	{"bands-share", trial{model: "bands", mute: true, sets: []string{"bands-values", "16"}, size: 20}},
	{"bands-notes bands-names bands-values unitdist-names", trial{keys: true, mute: true, sets: chordHeard, size: 20}},
	{"bands- unitdist-", trial{mute: true, size: 40}},
	{"coupled-differ", trial{model: "coupled", mute: true, sets: []string{"coupled-couple", "1.5", "coupled-view", "0"}, size: 100}},
	{"coupled-listen", trial{model: "coupled", mute: true, sets: []string{"coupled-couple", "0.5"}, size: 40}},
	{"coupled-", trial{model: "coupled", mute: true, size: 40}},
	{"chair-marks", trial{mute: true, sets: []string{"chair-levels", "1"}, size: 40}},
	{"remainder-times", trial{mute: true, sets: []string{"remainder-seq", "5"}, size: 40}},
	{"elliptic-prime", trial{mute: true, sets: []string{"elliptic-over", "1"}, size: 40}},
	{"mandelbrot-edge mandelbrot-round", trial{mute: true, sets: []string{"mandelbrot-bulb", "3"}, size: 40}},
	{"basins-", trial{model: "basins", mute: true, size: 40}},
	{"escape-", trial{model: "escape", mute: true, size: 40}},
	{"lyapunovmap-", trial{model: "lyapunovmap", mute: true, size: 40}},
	{"knobmap-y", trial{model: "knobmap", mute: true, sets: []string{"knobmap-flow", "18", "knobmap-run", "0"}, tries: []string{"2"}, size: 40}},
	{"knobmap-", trial{model: "knobmap", mute: true, sets: []string{"knobmap-flow", "17", "knobmap-run", "0"}, size: 40}},
	{"buddhabrot-", trial{model: "buddhabrot", mute: true, size: 40}},
	// Each frame of these is worked out whole as the figure turns, for seconds.
	{"quatjulia-", trial{model: "quatjulia", mute: true, size: 2}},
	{"mandelbox-", trial{model: "mandelbox", mute: true, size: 2}},
	{"mandelbulb-", trial{model: "mandelbulb", mute: true, size: 2}},
	{"kleinian-", trial{model: "kleinian", mute: true, size: 40}},
	{"dla-feed", trial{model: "dla", keys: true, mute: true, sets: []string{"dla-grow", "1000"}, size: 40}},
	{"dla-", trial{model: "dla", mute: true, size: 40}},
	{"flatchord-pick", trial{mute: true, sets: []string{"flatchord-beside", "2"}, size: 40}},
	{"hilbert-show hilbert-names", trial{keys: true, mute: true, sets: chordHeard, size: 40}},
	{"rutt-win rutt-step", trial{model: "ruttetra", sets: []string{"rutt-src", "1"}, size: 20}},
	{"scanimate-xw", trial{model: "scanimate", mute: true, sets: []string{"scanimate-x", "0.5"}, size: 20}},
	{"scanimate-dim", trial{model: "scanimate", mute: true, size: 20}},
	{"scanimate-", trial{model: "scanimate", mute: true, size: 20}},
	{"videomusic-rate videomusic-scan", trial{model: "videomusic", sets: []string{"videomusic-shape", "4"}, size: 60}},
	{"videomusic-", trial{model: "videomusic", size: 20}},
	{"videocube-size", trial{model: "videocube", mute: true, sets: []string{"videocube-solid", "9", "videocube-faces", "5"}, size: 40}},
	{"videocube-count", trial{model: "videocube", mute: true, sets: []string{"videocube-solid", "6"}, size: 40}},
	{"rutt-paints", trial{model: "ruttetra", mute: true, sets: []string{"inside-model", "globe"}, size: 20}},
	{"rutt-height", trial{model: "ruttetra", mute: true, sets: []string{"gradient-source", "0"}, size: 20}},
	{"rutt-", trial{model: "ruttetra", sets: []string{"rutt-src", "1"}, size: 20}},
	{"lattice-shape", trial{model: "lattice", sets: []string{"lattice-src", "solid:sphere"}, tries: []string{"0"}, size: 20}},
	{"lattice-", trial{model: "lattice", sets: []string{"lattice-src", "solid:cube"}, size: 30}},

	// Wander, seen on the rack's signal and turning fast enough to tell.
	{"wander-", trial{mute: true, sets: []string{"mix-rl-cl", "0", "mix-rl-wx", "1", "mix-rl-wz", "0.5", "wander-rate", "60"}, size: 20}},

	// The Looper, with a loop in it.
	{"loop-rec", trial{mute: true, sets: loopLoaded(4), size: 20}},
	{"loop-snap", trial{mute: true, keys: true, sets: append(loopLoaded(1), "loop-rec", "1"), then: []string{"loop-rec", "1"}, size: 40}},
	{"loop-snd", trial{mute: true, sets: append(loopLoaded(4), "syn-preset", "organ", "loop-rec", "1"), size: 20}},
	{"loop-", trial{mute: true, sets: append(loopLoaded(4), "loop-rec", "1"), size: 20}},

	{"whitney-low whitney-play", trial{model: "whitney", mute: true, sets: []string{"whitney-dots", "48", "whitney-phase", "0.335", "whitney-run", "1", "whitney-play", "1"}, size: 20}},
	{"mp-loop", trial{file: true, mute: true, sets: []string{"mp-play", "1"}, size: 32}},
	{"mp-play", trial{file: true, mute: true, size: 16}},
	{"mp-", trial{file: true, mute: true, sets: []string{"mp-play", "1"}, size: 16}},
}

// effectsOn is the Keys through the Effects bay with this on it.
func effectsOn(sets ...string) []string {
	return append([]string{"syn-wave", "1", "syn-sus", "0.8", "fx-on", "1"}, sets...)
}

// loopLoaded sets the Looper to a loop of a second with this many layers, a
// note in each.
func loopLoaded(layers int) []string {
	l := looper.Loop{Voice: func() string { return "keys-lvl=80" }}
	for i := range layers {
		at := float64(i)
		l.Press(at)
		l.Pass(48+5*i, 100, at+0.13, 0.4)
		l.Press(at + 1)
	}
	return []string{attractor.LinkLoop, base64.RawURLEncoding.EncodeToString(l.Encode())}
}

// mixerSources are the columns of the Mixer sounding: every generator, the
// model and the Matrix, with nothing sent anywhere it is not already.
var mixerSources = []string{
	"gen-x-out", "4", "gen-x-wave", "0", "gen-y-out", "4", "gen-y-wave", "1",
	"gen-z-out", "4", "gen-z-wave", "2", "gen-v-lvl", "80", "gen-v-out", "4", "gen-v-wave", "3",
}

func synthHeld(more ...string) []string {
	return append([]string{"syn-sus", "0.8", "trail-slider", "1000"}, more...)
}

func scopeSets(prefix, in string) []string {
	return []string{prefix + "-in1", in, prefix + "-in2", "1", prefix + "-volts", "5", "gen-x-out", "4", "gen-x-wave", "0", "mix-rl-g1", "1"}
}

// trialFor is the trial control c is turned in.
func trialFor(c *racktui.Control, owner map[string][]string) trial {
	var tr trial
	ruled := false
	for _, r := range trialRules {
		for _, p := range strings.Fields(r.ids) {
			if !ruled && strings.HasPrefix(c.ID, p) {
				tr, ruled = r.with, true
			}
		}
	}
	if o := owner[c.ID]; !ruled && len(o) == 1 && attractor.SilentFigure(o[0]) {
		tr = trial{mute: true, size: 40}
	}
	if strings.HasPrefix(c.ID, "mix-") {
		tr = pinTrial(c.ID)
	}
	if mode, ok := strings.CutSuffix(c.ID, dynamics.HoldLoopSuffix); ok && dynamics.HoldKnown(mode) {
		tr = trial{model: mode, sets: []string{mode + dynamics.HoldSuffix, "1"}, size: 40}
	} else if ok := strings.HasSuffix(c.ID, dynamics.HoldSuffix); ok {
		tr.size = 40
	}
	if tr.model == "" {
		tr.model = "lorenz"
		if o := owner[c.ID]; len(o) > 0 && len(o) < 60 {
			tr.model = o[0]
		}
	}
	if !slices.Contains(tr.sets, "trail-slider") && c.ID != "trail-slider" {
		tr.sets = append(slices.Clone(tr.sets), "trail-slider", "2000")
	}
	return tr
}

// chordHeard has the Keys on the rack's signal, for the models that draw the
// notes it hears.
var chordHeard = []string{"mix-rl-ky", "1", "mix-rr-ky", "1", "syn-sus", "0.8"}

// pinTrial is what a pin of the Mixer is tried with: its column's source
// playing, and a route that reads its row turning a knob of the model.
func pinTrial(id string) trial {
	tr := trial{model: "lorenz", mute: true, sets: append([]string{"mo-lvl", "100"}, mixerSources...)}
	row, col := id[4:6], id[7:]
	knob := "lorenz-r"
	switch col {
	case "cl", "cr":
		tr.mute = false
	case "ky":
		tr.keys = true
	case "dr":
		tr.hits = true
	case "tm":
		tr.pads = true
	case "wx", "wy", "wz":
		tr.size, tr.sets = 20, append(tr.sets, "wander-rate", "105")
	case "l1", "l2", "l3", "l4":
		tr.size, tr.sets = 20, append(tr.sets, append(loopLoaded(4), "loop-rec", "1")...)
	case "fx":
		tr.model, tr.size, knob = "pong", 100, "view-spinz"
		tr.sets = append(tr.sets, "pong-pad-l", "0.5", "pong-speed", "3")
	}
	if from := map[string]string{"rl": "L", "rr": "R", "ma": "A", "mb": "B"}[row]; from != "" {
		tr.route = knob + "=" + from + "~1,1,1,1,1,1,1,1~0.4"
	}
	return tr
}
