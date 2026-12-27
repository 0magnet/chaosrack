package rackhost

import (
	"fmt"
	"testing"

	"github.com/0magnet/chaosrack/pkg/radiobrowser"
)

// Stations found put their count, the first one's frequency and a tick each
// on the Radio, as the page shows them.
func TestTheRadioShowsTheStationsFound(t *testing.T) {
	r := newRack(t)
	found := radiobrowser.DialOrder([]radiobrowser.Station{
		{Name: "KXYZ 88.3 FM", URL: "https://a"},
		{Name: "WABC 101.1", URL: "https://b"},
		{Name: "Jazz 104.9 FM", URL: "https://c"},
	})
	r.mu.Lock()
	r.radioShow(found)
	count := r.pic.Items[r.itemNamed(fmt.Sprintf(receiverCountTitle, "Radio"))].Text
	dial := len(r.radio.dial)
	r.mu.Unlock()
	if count != "  3" {
		t.Errorf("count %q, want %q", count, "  3")
	}
	tune := ""
	for _, it := range r.pic.Items[:r.outside] {
		if it != nil && it.Text == "88.3" {
			tune = it.Text
		}
	}
	if tune == "" {
		t.Error("the TUNE display does not show 88.3")
	}
	if dial < 3+2 {
		t.Errorf("the dial printed %d items for three stations", dial)
	}
	if r.grid.markAt < 0 {
		t.Error("the dial's printing is not in the picture")
	}
	box := r.pic.Items[r.itemNamed("The dial — the band")]
	for _, it := range r.pic.Items[:r.outside] {
		if it != nil && it.Title == "" && it.H < 3 && it.X >= box.X && it.X+it.W <= box.X+box.W && it.Y > box.Y && it.Y < box.Y+box.H {
			t.Errorf("the catalog's needle is still on the dial at %g", it.Y)
		}
	}
}

// The dial stands on end: a band's low end is at the foot of it, and everything
// printed is on its glass.
func TestTheDialReadsFromTheBottomUp(t *testing.T) {
	const x, y, w, h = 1000, 2000, 113, 460
	for _, d := range []radiobrowser.Dial{
		radiobrowser.DialSongs(700, radiobrowser.DialLabelGap),
		radiobrowser.DialLayout([]radiobrowser.Station{{Name: "KXYZ 88.1 FM"}, {Name: "WABC 107.9 FM"}}, radiobrowser.DialLabelGap),
	} {
		low, high := radioDialItems(x, y, w, h, d, d.At[0]), radioDialItems(x, y, w, h, d, d.At[len(d.At)-1])
		if low[len(low)-1].Y < high[len(high)-1].Y+h/2 {
			t.Errorf("the needle is at %g on the first and at %g on the last", low[len(low)-1].Y, high[len(high)-1].Y)
		}
		for _, it := range low {
			if it.X < x || it.Y < y || it.X+it.W > x+w+1 || it.Y+it.H > y+h {
				t.Errorf("%q at %g, %g, %g by %g, is off the dial", it.Text, it.X, it.Y, it.W, it.H)
			}
		}
	}
}

// A family's member is named as the page names it, by its letter.
func TestAFamilyMemberIsNamedByItsLetter(t *testing.T) {
	r := newRack(t)
	r.mu.Lock()
	defer r.mu.Unlock()
	for key, want := range map[string]string{"sprotta": "Sprott A", "sprottj": "Sprott J", "lorenz": "Lorenz"} {
		if got := r.modelName(key); got != want {
			t.Errorf("%s named %q, want %q", key, got, want)
		}
	}
}
