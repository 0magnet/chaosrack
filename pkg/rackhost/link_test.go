package rackhost

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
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
