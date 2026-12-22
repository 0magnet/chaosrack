package rackhost

import (
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

type mapStore map[string]string

func (s mapStore) Load(key string) (string, bool) { v, ok := s[key]; return v, ok }
func (s mapStore) Save(key, value string)         { s[key] = value }

func presetRack(t *testing.T, s Store) *Rack {
	t.Helper()
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	r.StoreSet(s)
	return r
}

// A preset saved on one rack is on PRST of the next, sets the bay as it was
// saved, and is gone when deleted, the sound staying as it is.
func TestSynthPresetSaveRecallDelete(t *testing.T) {
	store := mapStore{}
	r := presetRack(t, store)
	want := [][2]string{{"syn-preset", "organ"}, {"syn-wav2", "0.4"}, {"syn-rstk", "cut"}, {"syn-echo", "0.5"}, {"syn-lfot", "level"}, {synthPresetField, "Warm"}}
	for _, kv := range want {
		if err := r.Set(kv[0], kv[1]); err != nil {
			t.Fatal(err)
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.press("btn " + synthPresetSaveID) {
		t.Fatal("SAVE did nothing")
	}
	warm := keysynth.UserPresetOption("Warm")
	if got := r.value(synthPresetSelector); got != warm {
		t.Errorf("after SAVE PRST is on %q", got)
	}
	if got := r.value("syn-wav2"); got != "0.4" {
		t.Errorf("SAVE moved WAV2 to %s", got)
	}

	next := presetRack(t, store)
	if err := next.Set(synthPresetSelector, warm); err != nil {
		t.Fatal(err)
	}
	for _, kv := range want[1 : len(want)-1] {
		if got := next.value(kv[0]); got != kv[1] {
			t.Errorf("%s comes back as %s, want %s", kv[0], got, kv[1])
		}
	}
	if got := next.value("syn-shape"); got != "organ" {
		t.Errorf("the shape comes back as %s", got)
	}
	next.mu.Lock()
	defer next.mu.Unlock()
	if !next.press("btn " + synthPresetDeleteID) {
		t.Fatal("DEL did nothing")
	}
	if got := next.value("syn-wav2"); got != "0.4" {
		t.Errorf("DEL moved WAV2 to %s", got)
	}
	if opts := next.ctls[next.byID[synthPresetSelector]].Options; slices.Contains(opts, warm) || len(opts) != len(keysynth.Presets) {
		t.Errorf("after DEL PRST has %v", opts)
	}
	if next.press("btn " + synthPresetDeleteID) {
		t.Error("DEL deleted a built-in preset")
	}
}

// Keys held with the arpeggiator on sound one after another, on the
// Matrix's beat while it runs, and stop when let go.
func TestKeysArpeggiator(t *testing.T) {
	k := newKeyBank()
	k.p = restrikePiano
	k.lvl = 1
	k.arpSet(keysynth.Arp{Mode: keysynth.ArpUp, Rate: "8", Octaves: 2})
	k.arp.bpm, k.arp.swing = 120, 50
	k.down(64, 0)
	k.down(60, 0)
	out := make([]float32, sampleRate/100)
	var got []int
	seen := map[*keyVoice]bool{}
	for range 110 {
		k.render(out, len(out))
		for _, v := range k.voices {
			if !seen[v] {
				seen[v] = true
				got = append(got, v.midi)
			}
		}
	}
	if want := []int{60, 64, 72, 76, 60}; !slices.Equal(got, want) {
		t.Errorf("1.1 s of eighths at 120 plays %v, want %v", got, want)
	}
	k.up(60)
	k.up(64)
	n := len(seen)
	for range 50 {
		k.render(out, len(out))
		for _, v := range k.voices {
			seen[v] = true
		}
	}
	if len(seen) != n {
		t.Error("it plays on with no key held")
	}
}

// While the Matrix runs the arpeggiator falls on its beat, wherever the keys
// went down, and its off sixteenths are as late as the Matrix's.
func TestKeysArpeggiatorOnTheBeat(t *testing.T) {
	k := newKeyBank()
	k.p = restrikePiano
	k.lvl = 1
	k.arpSet(keysynth.Arp{Mode: keysynth.ArpUp, Rate: keysynth.ArpRateSixteenths, Octaves: 4})
	const beat = sampleRate / 10
	k.arp.bpm, k.arp.swing, k.arp.running, k.arp.beat = 120, 75, true, beat
	k.down(60, 0)
	out := make([]float32, sampleRate/200)
	var got []int
	seen := map[*keyVoice]bool{}
	for k.clock < sampleRate {
		k.render(out, len(out))
		for _, v := range k.voices {
			if !seen[v] && v.n > 0 {
				seen[v] = true
				got = append(got, (k.clock-v.n-beat)*1000/sampleRate)
			}
		}
	}
	if want := []int{0, 187, 250, 437}; !slices.Equal(got[:min(len(got), len(want))], want) {
		t.Errorf("notes at %v ms after the beat, want %v", got, want)
	}
}
