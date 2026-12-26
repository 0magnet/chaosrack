package songdeck

import (
	"math"
	"slices"
	"testing"
)

func TestSongsAreToldFromOtherFiles(t *testing.T) {
	for _, c := range []struct {
		name, mediaType string
		want            bool
	}{
		{"a.mp3", "audio/mpeg", true}, {"A.FLAC", "", true}, {"b/c.ogg", "video/ogg", true},
		{"noending", "audio/mpeg", true}, {"clip.mp4", "video/mp4", false}, {"clip.webm", "video/webm", false},
		{"tune.mid", "audio/midi", false}, {"tune.mid", "audio/mid", false}, {"cover.jpg", "image/jpeg", false},
		{"list.m3u", "", false}, {"notes.txt", "text/plain", false}, {".mp3x", "", false},
		{"list.m3u", "audio/x-mpegurl", false}, {"list.m3u8", "audio/mpegurl", false}, {"list.pls", "audio/x-scpls", false},
		{"Album/._x.mp3", "audio/mpeg", false}, {".x", "audio/mpeg", false}, {"x", "audio/mpeg", true},
	} {
		if got := Song(c.name, c.mediaType); got != c.want {
			t.Errorf("%s as %q is a song: %v", c.name, c.mediaType, got)
		}
	}
}

func TestSongsStandFolderByFolderWithNumbersInOrder(t *testing.T) {
	want := []string{"Album/1 one.mp3", "Album/02 two.mp3", "Album/10 ten.mp3", "Album 2/1.mp3", "b.mp3", "B2.mp3", "c.mp3"}
	got := slices.Clone(want)
	slices.Reverse(got)
	Sort(got, func(s string) string { return s })
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

func TestATitleIsTheNameAlone(t *testing.T) {
	for name, want := range map[string]string{"a/b/03 Song.v2.mp3": "03 Song.v2", "plain": "plain", ".mp3": ".mp3"} {
		if got := Title(name); got != want {
			t.Errorf("%s is titled %q, want %q", name, got, want)
		}
	}
}

func TestTheSongAfterTheLastIsNone(t *testing.T) {
	for _, c := range []struct {
		at, count, by, next int
		ok                  bool
	}{{0, 3, 1, 1, true}, {2, 3, 1, 3, false}, {0, 3, -1, -1, false}, {2, 3, -1, 1, true}, {0, 0, 1, 1, false}} {
		if next, ok := After(c.at, c.count, c.by); next != c.next || ok != c.ok {
			t.Errorf("%d along from %d of %d is %d, %v", c.by, c.at, c.count, next, ok)
		}
	}
}

func TestClockAndShare(t *testing.T) {
	for s, want := range map[float64]string{0: "0:00", 61.9: "1:01", 600: "10:00", math.Inf(1): "0:00", -3: "0:00"} {
		if got := Clock(s); got != want {
			t.Errorf("%v is %q, want %q", s, got, want)
		}
	}
	if Clock(math.NaN()) != "0:00" || Share(5, math.NaN()) != 0 || Share(5, 0) != 0 {
		t.Error("a song of no known length has a position")
	}
	if Share(30, 120) != 25 || Share(200, 120) != 100 {
		t.Error("a quarter through is not 25 percent, or past the end not 100")
	}
}

// The song goes where the knob was left, once, and the knob does not follow the
// song while a hand is turning it.
func TestTheSongSeeksOnceTheKnobRests(t *testing.T) {
	var h SeekHand
	if h.On(0) {
		t.Fatal("a hand is on a knob nobody turned")
	}
	h.Turn(20, 1000)
	h.Turn(30, 1100)
	if _, ok := h.Rested(1200); ok || !h.On(1200) {
		t.Error("it seeks while the knob turns")
	}
	if share, ok := h.Rested(1250); !ok || share != 30 {
		t.Errorf("rested, it goes to %v, %v", share, ok)
	}
	if _, ok := h.Rested(1300); ok {
		t.Error("it seeks twice")
	}
	if !h.On(1400) || h.On(1500) {
		t.Error("the knob follows too soon, or never again")
	}
}

func TestALengthThatIsNotKnownIsSaid(t *testing.T) {
	for length, want := range map[float64]string{200: "0:05 of 3:20", math.Inf(1): "0:05 length not known", 0: "0:05"} {
		if got := Times(5, length); got != want {
			t.Errorf("5 s of %g reads %q, want %q", length, got, want)
		}
	}
	if Times(5, math.NaN()) != "0:05" || Known(math.NaN()) || Known(0) || Known(math.Inf(1)) || !Known(1) || Share(5, math.Inf(1)) != 0 {
		t.Error("a length that is no length is taken for one")
	}
}
