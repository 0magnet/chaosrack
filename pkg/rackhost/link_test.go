package rackhost

import (
	"context"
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
	applied, skipped, err := r.LinkLoad("https://chaosrack.magnetosphere.net/#torus&z=12&zz=3&rot=10,20,30")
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
	if _, skipped, err := r.LinkLoad("#lorenz&m.r=st~1,1,1,1,1,1,1,1~0.5&m.nope=st~1~0.5"); err != nil || len(skipped) != 1 {
		t.Errorf("a link's routes: skipped %q: %v", skipped, err)
	}
	r.mu.Lock()
	route := r.mod.routes["lorenz-r"]
	r.mu.Unlock()
	if route.channel == "" || route.level != 0.5 {
		t.Errorf("m.r routed lorenz-r as %+v", route)
	}
	if _, _, err := r.LinkLoad("#no-such-model"); err == nil {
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
