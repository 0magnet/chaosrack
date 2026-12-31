package rackhost

import (
	"bytes"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// BEHIND has the Rutt-Etra after the video, as the page does, and called as there.
func TestBehindHasTheRuttEtra(t *testing.T) {
	r := newRack(t)
	c := r.ctls[r.byID["bg-visual"]]
	at := slices.Index(c.Options, "ruttetra")
	if at < 1 || c.Options[at-1] != "camera" {
		t.Fatalf("BEHIND has %v", c.Options)
	}
	if got := attractor.SettingOf("bg-visual").Short; len(got) != len(c.Options) || got[at] != "ruttetra" {
		t.Errorf("BEHIND's names are %v", got)
	}
}

// behindRack is idleRack with that option, whether or not the catalog has it yet.
func behindRack(t *testing.T, model string) (*Rack, *clock) {
	t.Helper()
	r, c := idleRack(t, model)
	b := &r.ctls[r.byID["bg-visual"]]
	if !slices.Contains(b.Options, "ruttetra") {
		b.Options = append(slices.Clone(b.Options), "ruttetra")
	}
	return r, c
}

// The lines behind are a picture, which nothing but their own controls changes, and the
// model in front is drawn as it is without them.
func TestTheRuttEtraBehindIsBehindAndNoMore(t *testing.T) {
	for _, model := range []string{"lorenz", "torus", "henon", "video"} {
		for _, own := range [][]string{
			nil,
			{attractor.RuttSource, "1"},
			{attractor.RuttHeight, "1"},
			{attractor.RuttLines, "240", attractor.RuttDisplace, "2"},
			{"skin-visual", "camera"},
			{"view-n", "4"},
			{"persist-trail", "1"},
		} {
			r, c := behindRack(t, model)
			r.grid.offline = true
			set(t, r, "auto-rotate", "0", "pause-sw", "1", "gradient-source", "0", "gradient-colors", "5")
			if own != nil {
				set(t, r, own...)
			}
			looks(t, r, c, 0.2)
			before, err := r.SceneFrame(200, 100)
			if err != nil {
				t.Fatal(err)
			}
			framed := r.scene.framing
			set(t, r, "bg-visual", "ruttetra")
			after, err := r.SceneFrame(200, 100)
			if err != nil {
				t.Fatal(err)
			}
			if after.Backdrop == nil || len(slices.Compact(slices.Clone(after.Backdrop.Pix))) < 50 {
				t.Errorf("%s, %v: nothing is behind", model, own)
				continue
			}
			if !reflect.DeepEqual(before.Cells, after.Cells) || !reflect.DeepEqual(framed, r.scene.framing) {
				t.Errorf("%s, %v: the model in front is another", model, own)
			}
			pic := bytes.Clone(after.Backdrop.Pix)
			set(t, r, "camera-zoom", "80", "rotation-controls-x", "1", "gradient-source", "2", "gradient-colors", "8", "pan-x", "3")
			again, err := r.SceneFrame(200, 100)
			if err != nil {
				t.Fatal(err)
			}
			if own == nil && !bytes.Equal(pic, again.Backdrop.Pix) {
				t.Errorf("%s: the view turns what is behind", model)
			}
		}
	}
}

func TestTheRuttEtraIsNotDrawnBehindItself(t *testing.T) {
	r, _ := behindRack(t, "ruttetra")
	set(t, r, "bg-visual", "ruttetra")
	if f, err := r.SceneFrame(200, 100); err != nil || f.Backdrop != nil {
		t.Errorf("there is a picture behind it (%v)", err)
	}
}

// B puts the panel on the lines: their knobs in the bank with SOURCE, and the Colors
// module theirs. The model inside takes the palette while COLOR is on model.
func TestBackEditsTheRuttEtraBehind(t *testing.T) {
	r, c := behindRack(t, "lorenz")
	r.grid.offline = true
	set(t, r, "auto-rotate", "0", "bg-visual", "ruttetra", "edit-back", "1")
	r.mu.Lock()
	bank, model := r.grid.hand.panelOf, r.model()
	r.mu.Unlock()
	if bank != "ruttetra" || model != "lorenz" || !attractor.BankSourced(bank) {
		t.Errorf("the bank is of %q and the model %q", bank, model)
	}
	look := func() []byte {
		looks(t, r, c, 0.05)
		f, err := r.SceneFrame(200, 100)
		if err != nil || f.Backdrop == nil {
			t.Fatal("nothing is behind", err)
		}
		return bytes.Clone(f.Backdrop.Pix)
	}
	set(t, r, videoBand, videodeck.BandModel, attractor.InsideModel, "globe")
	looks(t, r, c, 0.2)
	look()
	was := look()
	for _, turned := range [][]string{
		{attractor.RuttLines, "20"}, {"gradient-source", "0", "gradient-colors", "8"}, {attractor.RuttColor, "1"},
	} {
		set(t, r, turned...)
		look()
		now := look()
		if bytes.Equal(was, now) {
			t.Errorf("%v changes nothing", turned)
		}
		was = now
	}
	if v := r.number("gradient-source"); v != 2 {
		t.Errorf("the model's SRC is %v", v)
	}

	link := r.LinkNow()
	for _, want := range []string{"&bd=ruttetra", "&p.rutt-lines=20", "&" + attractor.LinkBackPalette + "=0_8_"} {
		if !strings.Contains(link, want) {
			t.Errorf("the link %q has no %s", link, want)
		}
	}
	other, _ := behindRack(t, "globe")
	if _, skipped, _, err := other.LinkLoad(link, false); err != nil || len(skipped) > 0 {
		t.Fatal(err, skipped)
	}
	unposed := func(link string) string { return regexp.MustCompile("&rot=[^&]*").ReplaceAllString(link, "") }
	if got := other.LinkNow(); unposed(got) != unposed(link) { // it is turned as it is next drawn
		t.Errorf("the link %q comes back %q", link, got)
	}
	if _, _, _, err := other.LinkLoad("lorenz", false); err != nil {
		t.Fatal(err)
	}
	if got := other.LinkNow(); strings.Contains(got, "rutt") {
		t.Errorf("after a link without them it is %q", got)
	}
}
