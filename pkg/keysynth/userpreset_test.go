package keysynth

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/preset"
)

func TestUserPresetState(t *testing.T) {
	vals := map[string]string{"syn-str": "0.5", "syn-shape": "organ", "keys-lvl": "80", "syn-preset": "piano"}
	s := UserPresetState([]string{"syn-preset", "keys-lvl", "syn-str", "syn-shape"}, func(id string) string { return vals[id] })
	got := UserPresetValues(s)
	if len(got) != 2 || got["syn-str"] != "0.5" || got["syn-shape"] != "organ" {
		t.Errorf("%q reads back as %v", s, got)
	}
}

func TestUserPresetSaveName(t *testing.T) {
	saved := preset.List{}.Put("user 1", "syn-str=1")
	for _, c := range []struct{ asked, option, want string }{
		{"  warm bass pad ", "piano", "warm bas"},
		{"", "piano", "user 2"},
		{"", UserPresetOption("user 1"), "user 1"},
		{"Bell", UserPresetOption("user 1"), "Bell"},
	} {
		if got := UserPresetSaveName(c.asked, c.option, saved); got != c.want {
			t.Errorf("%q on %s saves as %q, want %q", c.asked, c.option, got, c.want)
		}
	}
	if _, ok := UserPresetName("piano"); ok {
		t.Error("a built-in preset passes for a saved one")
	}
}
