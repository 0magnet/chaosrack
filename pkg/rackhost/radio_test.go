package rackhost

import (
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
	count := r.pic.Items[r.itemTitled("4.2.1 · Radio / LED readout / How many stations")].Text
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
