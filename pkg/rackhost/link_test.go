package rackhost

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// A page's link sets the model and the controls it carries, and says what
// it could not take.
func TestLinkLoadSetsWhatTheLinkCarries(t *testing.T) {
	r := newRack(t)
	set(t, r, "persist-fade", "45")
	applied, skipped, _, err := r.LinkLoad("https://chaosrack.magnetosphere.net/#torus&z=12&zz=3&rot=10,20,30", false)
	if err != nil {
		t.Fatal(err)
	}
	if r.model() != "torus" {
		t.Errorf("the model is %q", r.model())
	}
	if v := r.value("camera-zoom"); v != "12" {
		t.Errorf("z=12 left camera-zoom at %q", v)
	}
	if v := r.value("persist-fade"); v != "10" {
		t.Errorf("persist-fade, not in the link, is %q, want its default", v)
	}
	if !slices.Contains(applied, "z=12") || !slices.Contains(applied, "rot=10,20,30") || len(skipped) != 1 {
		t.Errorf("applied %q, skipped %q", applied, skipped)
	}
	if _, skipped, _, err := r.LinkLoad("#lorenz&m.r=st~1,1,1,1,1,1,1,1~0.5&m.nope=st~1~0.5", false); err != nil || len(skipped) != 1 {
		t.Errorf("a link's routes: skipped %q: %v", skipped, err)
	}
	r.mu.Lock()
	route := r.mod.routes["lorenz-r"]
	r.mu.Unlock()
	if route.channel == "" || route.level != 0.5 {
		t.Errorf("m.r routed lorenz-r as %+v", route)
	}
	if _, _, _, err := r.LinkLoad("#no-such-model", false); err == nil {
		t.Error("a link to no model loaded")
	}
}

// RecordStop waits for the take and says where it went: in the directory
// SaveDirSet named.
func TestRecordStopReportsTheFile(t *testing.T) {
	r, c := idleRack(t, "lorenz")
	set(t, r, recordGIFSwitch, "1")
	dir := t.TempDir()
	r.SaveDirSet(dir)
	if err := r.RecordStart(); err != nil {
		t.Fatal(err)
	}
	if err := r.RecordStart(); err == nil {
		t.Error("a second take started over the first")
	}
	watch(t, r, c, 0.5)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	file, err := r.RecordStop(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(file) != dir {
		t.Errorf("the take went to %s, not %s", file, dir)
	}
	if _, err := os.Stat(file); err != nil {
		t.Error(err)
	}
	if _, err := r.RecordStop(ctx); err == nil {
		t.Error("a take stopped with none running")
	}
}

// Without merge the load says what it put back; with it, the rest stays.
func TestLinkLoadMergeKeepsWhatTheLinkDoesNotCarry(t *testing.T) {
	r := newRack(t)
	set(t, r, "persist-fade", "45")
	_, _, reset, err := r.LinkLoad("#torus&z=12", true)
	if err != nil || len(reset) != 0 {
		t.Fatalf("merge reset %q: %v", reset, err)
	}
	if v := r.value("persist-fade"); v != "45" {
		t.Errorf("merge moved persist-fade to %q", v)
	}
	if v := r.value("camera-zoom"); v != "12" {
		t.Errorf("merge left camera-zoom at %q", v)
	}
	if _, _, reset, err = r.LinkLoad("#torus&z=10", false); err != nil || !slices.Contains(reset, "persist-fade") || slices.Contains(reset, "camera-zoom") {
		t.Errorf("reset %q: %v", reset, err)
	}
}

// A link keeps Fourier Text's words, as the page writes them (tx).
func TestLinkKeepsTheBanner(t *testing.T) {
	r := newRack(t)
	if _, skipped, _, err := r.LinkLoad("#scopetext&tx=HELLO%20WORLD", false); err != nil || len(skipped) != 0 {
		t.Fatalf("err %v, skipped %v", err, skipped)
	}
	if got := r.value("stext-in"); got != "HELLO WORLD" {
		t.Errorf("TEXT reads %q", got)
	}
}

// A pose that is not three finite numbers is skipped: a NaN angle drew
// nothing, and no drag brought the model back.
func TestLinkLoadSkipsAPoseThatIsNotFinite(t *testing.T) {
	r, c := idleRack(t, "lorenz")
	for _, pose := range []string{"NaN,0,0", "0,Inf,0", "0,0,-Inf"} {
		_, skipped, _, err := r.LinkLoad("#lorenz&rot="+pose, false)
		if err != nil {
			t.Fatal(err)
		}
		if len(skipped) != 1 {
			t.Errorf("rot=%s: skipped %v", pose, skipped)
		}
		watch(t, r, c, 0.1)
		if a := r.scene.angle; math.IsNaN(a[0]+a[1]+a[2]) || math.IsInf(a[0]+a[1]+a[2], 0) {
			t.Errorf("rot=%s left the model at %v", pose, a)
		}
	}
}

// Water is no model's, and a link writes its knobs by their whole names.
func TestLinkLoadSetsTheWaterKnobs(t *testing.T) {
	r := newRack(t)
	_, skipped, _, err := r.LinkLoad("#lorenz&p.water-speed=0.3&p.r=40", false)
	if err != nil || len(skipped) != 0 {
		t.Fatalf("err %v, skipped %v", err, skipped)
	}
	if v := r.value("water-speed"); v != "0.3" {
		t.Errorf("water-speed is %q, want 0.3", v)
	}
	if v := r.value("lorenz-r"); v != "40" {
		t.Errorf("lorenz-r is %q, want 40", v)
	}
}

// A link that gives a pose and says nothing of auto-rotate holds the model
// still. One with ar= does as it says.
func TestLinkLoadHoldsALinkedPoseStill(t *testing.T) {
	r := newRack(t)
	for _, c := range []struct{ link, want string }{
		{"#harmony&rot=20,30,0", "0"},
		{"#harmony", "1"},
		{"#harmony&ar=1&rot=20,30,0", "1"},
		{"#harmony&rot=20,30,0&ar=0", "0"},
	} {
		_, _, reset, err := r.LinkLoad(c.link, false)
		if err != nil {
			t.Fatal(err)
		}
		if got := r.value("auto-rotate"); got != c.want {
			t.Errorf("%s leaves auto-rotate at %q, want %q", c.link, got, c.want)
		}
		if c.want == "0" && slices.Contains(reset, "auto-rotate") {
			t.Errorf("%s says auto-rotate went to its default", c.link)
		}
	}
}

// The keys the page writes by its own table are taken too: the rings, the
// switches, the colors, what the bifurcation sweeps and the wobbulator's FX.
// What the next link leaves out goes back to where the rack opens.
func TestLinkLoadTakesThePagesOwnKeys(t *testing.T) {
	r := newRack(t)
	applied, skipped, _, err := r.LinkLoad("#bifurcation&gs=4&gc=5&pm=1&bd=spectrogram&hb=1&lp=1&me=2&cb=00ff00&bfs=rossler-c&p.rossler-a=0.3&fvx=0", false)
	if err != nil || len(skipped) > 0 {
		t.Fatalf("applied %q, skipped %q: %v", applied, skipped, err)
	}
	want := map[string]string{
		"gradient-source": "4", "gradient-colors": "5", "persist-model": "1", "bg-visual": "spectrogram", "handles-on": "1",
		"mp-loop": "1", "measure-mode": "2", "ck-color-base-hue": "120", "ck-color-base-lvl": "50", "rossler-a": "0.3",
	}
	for id, v := range want {
		if got := r.value(id); got != v {
			t.Errorf("%s is %q, want %q", id, got, v)
		}
	}
	r.mu.Lock()
	r.bifFigure(true)
	idx := attractor.SweepParam(dynamics.Constants(r.analyzers.bif.flow), int(r.number("bif-sweep")))
	if id := dynamics.Constants(r.analyzers.bif.flow)[idx].ID; id != "rossler-c" {
		t.Errorf("the diagram sweeps %s", id)
	}
	r.mu.Unlock()
	if _, _, _, err := r.LinkLoad("#spectrogram", false); err != nil {
		t.Fatal(err)
	}
	heat := attractor.ModelColorDefault("spectrogram")
	for id, v := range map[string]string{
		"gradient-source": heat.Src, "gradient-colors": heat.Map, "persist-model": "0", "bg-visual": "", "handles-on": "0",
		"mp-loop": "0", "measure-mode": "0", "ck-color-base-hue": "0",
	} {
		if got := r.value(id); got != v {
			t.Errorf("after a bare link %s is %q, want %q", id, got, v)
		}
	}
}

// The wobbulator was a model, and links to it open the Spectrogram with it on.
func TestALinkToTheWobbulatorAsAModel(t *testing.T) {
	for link, want := range map[string]map[string]string{
		"#fvf":                                 {attractor.WobbulatorSwitch: "1", "fvf-wave": "1", "fvf-mod": "0", "fvf-gain": "1"},
		"#fvf&p.gain=2&p.fmin=100&fvw=2&fvm=1": {attractor.WobbulatorSwitch: "1", "fvf-gain": "2", "fvf-fmin": "100", "fvf-wave": "2", "fvf-mod": "1"},
		"#fvf&fvx=0&p.mix=0.5":                 {attractor.WobbulatorSwitch: "0", "fvf-mix": "0.5"},
		"#fvf&m.gain=L~1,0,0,0,0,0,0,0~0.4":    {attractor.WobbulatorSwitch: "1"},
	} {
		r := newRack(t)
		if _, skipped, _, err := r.LinkLoad(link, false); err != nil || len(skipped) > 0 {
			t.Fatalf("%s: skipped %q: %v", link, skipped, err)
		}
		if r.value(r.selector) != "spectrogram" {
			t.Errorf("%s opens %s", link, r.value(r.selector))
		}
		for id, v := range want {
			if got := r.value(id); got != v {
				t.Errorf("%s has %s at %q, want %q", link, id, got, v)
			}
		}
		if routed := r.mod.routes["fvf-gain"].on(); routed != strings.Contains(link, "m.gain") {
			t.Errorf("%s has a route to the gain: %v", link, routed)
		}
		if on := r.sound.effects.Heard() > 0; on != (want[attractor.WobbulatorSwitch] == "1") {
			t.Errorf("%s has the effects heard: %v", link, on)
		}
		// The next link leaves nothing of it.
		if _, _, _, err := r.LinkLoad("#lorenz", false); err != nil || r.value(attractor.WobbulatorSwitch) != "0" {
			t.Errorf("after %s a bare link has FX at %q: %v", link, r.value(attractor.WobbulatorSwitch), err)
		}
	}
	r := newRack(t)
	if _, _, _, err := r.LinkLoad("#takens&cs=B:.m:fvf", false); err != nil {
		t.Fatal(err)
	}
}

// A scene names it still, and has it for as long as it is the model.
func TestAModelByItsOldName(t *testing.T) {
	r := newRack(t)
	for _, c := range [][3]string{{"fvf", "spectrogram", "1"}, {"lorenz", "lorenz", "0"}} {
		if err := r.ModelSelect(c[0]); err != nil {
			t.Fatal(err)
		}
		if r.value(r.selector) != c[1] || r.value(attractor.WobbulatorSwitch) != c[2] {
			t.Errorf("%s gives %s with FX at %s", c[0], r.value(r.selector), r.value(attractor.WobbulatorSwitch))
		}
	}
	set(t, r, r.selector, "fvf")
	if r.value(r.selector) != "spectrogram" || r.value(attractor.WobbulatorSwitch) != "1" {
		t.Errorf("the selector at fvf gives %s with FX at %s", r.value(r.selector), r.value(attractor.WobbulatorSwitch))
	}
}

// A plane figure comes up still, and turns when its link says so.
func TestALinkTurnsAFlatModel(t *testing.T) {
	for link, turns := range map[string]bool{"#spectrogram": false, "#fvf": false, "#fvf&ar=1": true, "#bifurcation": false, "#bifurcation&ar=1": true, "#lorenz": true} {
		r, c := idleRack(t, "torus")
		if _, _, _, err := r.LinkLoad(link, false); err != nil {
			t.Fatal(err)
		}
		watch(t, r, c, 0.2)
		at := r.scene.angle[1]
		watch(t, r, c, 1)
		if got := r.scene.angle[1] != at; got != turns {
			t.Errorf("%s turns %v, want %v", link, got, turns)
		}
	}
}

// The tune of a page's link is in the Player, stopped at its start, and Play
// plays it.
func TestLinkLoadLoadsTheTune(t *testing.T) {
	r := newRack(t)
	_, skipped, _, err := r.LinkLoad("https://chaosrack.magnetosphere.net/#polyhedron&ar=1&rot=20,30,0&yz=outline&midi=TVRoZAAAAAYAAAABAeBNVHJrAAAADgCQMEaBlgCAMAAA_y8A", false)
	if err != nil || len(skipped) != 0 {
		t.Fatalf("skipped %q: %v", skipped, err)
	}
	p := r.Player()
	if p.Name != "link.mid" || p.Playing || p.Length <= 0 {
		t.Fatalf("the Player holds %+v", p)
	}
	set(t, r, playerPlay, "1")
	if !r.Player().Playing {
		t.Error("Play does not play it")
	}
	if _, skipped, _, err := r.LinkLoad("#lorenz&midi=nope", false); err != nil || len(skipped) != 1 {
		t.Errorf("a broken file: skipped %q: %v", skipped, err)
	}
}

// A link carries the Mixer's pins and the routes of view knobs and of
// constants not named after their model, and the next link lets them go.
func TestLinkLoadSetsPinsAndRoutes(t *testing.T) {
	r := newRack(t)
	_, skipped, _, err := r.LinkLoad("burkeshaw&m.burke-s=mono~1,1,1,1,1,1,1,1~0.5&vm.spinx=mono~1,1,1,1,1,1,1,1~0.25&mx=sl.g1:0.5,rl.cl:0&ov=12&ol=30", false)
	if err != nil || len(skipped) > 0 {
		t.Fatalf("skipped %q: %v", skipped, err)
	}
	if a, b := r.mod.routes["burke-s"].level, r.mod.routes["view-spinx"].level; a != 0.5 || b != 0.25 {
		t.Errorf("the routes' depths are %v and %v", a, b)
	}
	if a, b := r.value("mo-spd"), r.value("mo-lvl"); a != "12" || b != "30" {
		t.Errorf("Model Out is at %s and %s", a, b)
	}
	if a, b := r.value("mix-sl-g1"), r.value("mix-rl-cl"); a != "0.5" || b != "0" {
		t.Errorf("the pins are at %s and %s", a, b)
	}
	if _, _, _, err := r.LinkLoad("lorenz", false); err != nil {
		t.Fatal(err)
	}
	if n := len(r.mod.routes); n > 0 {
		t.Errorf("%d routes left by the last link", n)
	}
	if a, b := r.value("mix-sl-g1"), r.value("mix-rl-cl"); a != "0" || b != "1" {
		t.Errorf("the last link's pins stay at %s and %s", a, b)
	}
}

// A link to Custom carries its equations, their constants and its step.
func TestLinkLoadSetsCustom(t *testing.T) {
	r := newRack(t)
	_, skipped, _, err := r.LinkLoad("custom&eq=s*(y-x)%2Bw;x*(rho-z)-y;x*y-beta*z;-w&cp.s=9&cp.rho=28&cp.beta=2.5&cdt=0.01&crk=1", false)
	if err != nil || len(skipped) > 0 {
		t.Fatalf("skipped %q: %v", skipped, err)
	}
	if got := r.custom.Equation(0); got != "s*(y-x)+w" {
		t.Errorf("dx/dt is %q", got)
	}
	for name, want := range map[string]float32{"s": 9, "rho": 28, "beta": 2.5} {
		if got, ok := r.custom.Param(name); !ok || got != want {
			t.Errorf("%s is %v, want %v", name, got, want)
		}
	}
	if _, _, w := r.custom.Flavor(); !w || r.custom.Dt() != 0.01 || r.value("custom-int-select") != "1" {
		t.Errorf("w %v, dt %v, integrator %s", w, r.custom.Dt(), r.value("custom-int-select"))
	}
	if err := r.custom.Err(); err != "" {
		t.Error(err)
	}
}

// A link to a surface typed into Custom carries how much of space is drawn.
func TestLinkLoadSetsTheSizeOfASurface(t *testing.T) {
	r := newRack(t)
	_, skipped, _, err := r.LinkLoad("custom&csf=1&cex=3&eq=x*x%2By*y%2Bz*z-r;0;0&cp.r=4", false)
	if err != nil || len(skipped) > 0 {
		t.Fatalf("skipped %q: %v", skipped, err)
	}
	if _, surface, _ := r.custom.Flavor(); !surface || r.custom.Extent() != 3 {
		t.Errorf("surface %v, size %v", surface, r.custom.Extent())
	}
}
