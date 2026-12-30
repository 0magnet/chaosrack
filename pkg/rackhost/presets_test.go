package rackhost

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/preset"
)

// itemClick presses the middle of the item whose title begins with title.
func itemClick(t *testing.T, r *Rack, title string) {
	t.Helper()
	r.mu.Lock()
	i := r.itemNamed(title)
	r.mu.Unlock()
	if i < 0 {
		t.Fatalf("nothing on the panel is titled %q", title)
	}
	it := r.pic.Items[i]
	if err := r.Act(0, it.X+it.W/2, it.Y+it.H/2, "click", 0); err != nil {
		t.Fatal(err)
	}
}

func valueNow(r *Rack, id string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.value(id)
}

// Reset All puts the knobs, the switches and the routes back, and leaves the model on.
func TestResetAllPutsTheRackBack(t *testing.T) {
	r := presetRack(t, mapStore{})
	was := map[string]string{}
	for id, v := range map[string]string{
		"camera-zoom": "30", "trail-slider": "4000", "syn-echo": "0.5", "gen-x-freq": "220", "drm-lvl": "20",
		"grid-lbl": "0", "sect-sw": "1", "water-foam": "40", "thomas-b": "0.1", "led-color": "green", "pause-sw": "1",
	} {
		was[id] = valueNow(r, id)
		if v != "" {
			set(t, r, id, v)
		}
	}
	set(t, r, r.selector, "thomas")
	set(t, r, "video-sound", "1")
	if err := r.Route("thomas-b", "wx~1,1,1,1,1,1,1,1~1"); err != nil {
		t.Fatal(err)
	}
	itemClick(t, r, presetKeys[resetAllKey])
	if len(r.mod.routes) != 0 {
		t.Errorf("Reset All leaves the routes %v", r.mod.routes)
	}
	for id, v := range was {
		if got := valueNow(r, id); !linkSame(got, v) {
			t.Errorf("%s is at %s after Reset All, and the rack opens with %s", id, got, v)
		}
	}
	if got := valueNow(r, r.selector); got != "thomas" {
		t.Errorf("the model is %s after Reset All", got)
	}
	if got := valueNow(r, "video-sound"); got != "1" {
		t.Error("Reset All moved a switch the page leaves")
	}
}

// A preset saved in one rack is recalled in the next, whole, and is gone when deleted.
func TestAPresetComesBack(t *testing.T) {
	store := mapStore{}
	r := presetRack(t, store)
	set(t, r, r.selector, "lorenz")
	set(t, r, "lorenz-r", "31")
	set(t, r, "camera-zoom", "12")
	set(t, r, presetName, "Mine")
	itemClick(t, r, presetKeys[presetSave])
	if p, ok := preset.Decode(store[preset.StoreKey]).Find("Mine"); !ok || !strings.HasPrefix(p.State, "lorenz&") {
		t.Fatalf("the store has %q", store[preset.StoreKey])
	}
	r = presetRack(t, store)
	set(t, r, "syn-echo", "0.5")
	if got := valueNow(r, presetSaved); got != "Mine" {
		t.Fatalf("the list is on %q", got)
	}
	itemClick(t, r, presetKeys[presetRecall])
	for id, want := range map[string]string{r.selector: "lorenz", "lorenz-r": "31", "camera-zoom": "12", presetName: "Mine"} {
		if got := valueNow(r, id); got != want {
			t.Errorf("%s comes back as %s, want %s", id, got, want)
		}
	}
	if got := valueNow(r, "syn-echo"); got == "0.5" {
		t.Error("what the preset says nothing of stayed")
	}
	itemClick(t, r, presetKeys[presetDelete])
	if got := preset.Decode(store[preset.StoreKey]); len(got) != 0 || valueNow(r, presetSaved) != "" {
		t.Errorf("after Delete there are %v", got)
	}
}

// STO and a number keep the rack, the number alone brings it back, and one kept of a
// model there is not here changes nothing.
func TestAPatchMemoryKeepsTheRack(t *testing.T) {
	store := mapStore{}
	r := presetRack(t, store)
	set(t, r, r.selector, "thomas")
	itemClick(t, r, presetKeys[patchStore])
	itemClick(t, r, "Patch memory 3 ")
	set(t, r, r.selector, "lorenz")
	itemClick(t, r, "Patch memory 3 ")
	if got := valueNow(r, r.selector); got != "thomas" {
		t.Errorf("memory 3 brings back %s", got)
	}
	bank := preset.BankDecode(store[preset.BankKey])
	bank[3] = "nosuchmodel&zm=5"
	store.Save(preset.BankKey, bank.Encode())
	r.mu.Lock()
	it := r.pic.Items[r.itemNamed("Patch memory 4 ")]
	r.mu.Unlock()
	if err := r.Act(0, it.X+it.W/2, it.Y+it.H/2, "click", 0); err == nil || valueNow(r, r.selector) != "thomas" {
		t.Errorf("a memory of no model says %v, and the rack is on %s", err, valueNow(r, r.selector))
	}
}

// STILL saves the scene as a PNG, as large as it is drawn.
func TestStillSavesThePicture(t *testing.T) {
	r := presetRack(t, mapStore{})
	dir := t.TempDir()
	r.SaveDirSet(dir)
	itemClick(t, r, presetKeys[stillKey])
	if _, err := r.Scene(320, 200, 1); err != nil {
		t.Fatal(err)
	}
	for range 200 {
		if names, _ := filepath.Glob(filepath.Join(dir, "*.png")); len(names) > 0 { //nolint:errcheck // the pattern is right
			f, err := os.Open(names[0])
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close() //nolint:errcheck // only read
			if c, err := png.DecodeConfig(f); err == nil && c.Width == 320 && c.Height == 200 {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Error("no picture was saved")
}
