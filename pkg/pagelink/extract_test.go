//go:build !js

package pagelink

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// What yt-dlp 2026.10.26 said of a page of each site, its media's addresses replaced.
func extractOf(t *testing.T, name string) Extract {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name + ".json") //nolint:gosec // G304: the test's own
	if err != nil {
		t.Fatal(err)
	}
	x, err := ExtractRead(b)
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestTheStreamOfAPageIsOneThatABrowserPlays(t *testing.T) {
	for _, c := range []struct {
		page, kind string
		hls        bool
		at, sound  string
		err        error
	}{
		{"soundcloud", KindSound, true, "hls_aac_160k", "", nil},
		{"soundcloud", KindSound, false, "", "", ErrOnlyHLS},
		{"soundcloud", KindVideo, true, "", "", ErrNothing},
		{"bandcamp", KindSound, false, "mp3-128", "", nil},
		{"youtube", KindSound, false, "140", "", nil},
		{"youtube", KindVideo, true, "311", "234", nil},
		{"youtube", KindVideo, false, "398", "", nil}, // a picture alone, as the sound is apart
	} {
		x := extractOf(t, c.page)
		got, err := x.Choose(c.kind, c.hls)
		if at, sound := strings.TrimPrefix(got.At.URL, "https://media.example/"), strings.TrimPrefix(got.Sound.URL, "https://media.example/"); at != c.at || sound != c.sound || !errors.Is(err, c.err) {
			t.Errorf("%s %s hls=%v: %q and %q, %v; want %q and %q, %v", c.page, c.kind, c.hls, at, sound, err, c.at, c.sound, c.err)
		}
	}
}

func text(s string) *string { return &s }

func TestAVideoIsChosenWithItsSoundAndNoTallerThanAModelShows(t *testing.T) {
	file := func(at string, height float64, sound string) Format {
		return Format{URL: at, Protocol: "https", Ext: "mp4", Height: height, Video: text("avc1"), Audio: text(sound)}
	}
	drm := file("drm", 700, "aac")
	drm.Encrypted = []byte("true")
	x := Extract{Formats: []Format{file("small", 240, "aac"), file("mute", 720, "none"), file("tall", 2160, "aac"), file("right", 480, "aac"), drm}}
	if c, err := x.Choose(KindVideo, true); err != nil || c.At.URL != "right" {
		t.Errorf("chose %q, %v", c.At.URL, err)
	}
	x.Formats = x.Formats[2:3]
	if c, err := x.Choose(KindVideo, true); err != nil || c.At.URL != "tall" {
		t.Errorf("of a tall one alone chose %q, %v", c.At.URL, err)
	}
	x.Formats = []Format{drm}
	if _, err := x.Choose(KindVideo, true); !errors.Is(err, ErrNothing) {
		t.Errorf("of an encrypted one: %v", err)
	}
}

func TestAPageIsOneTrackOrThoseOfItsAlbum(t *testing.T) {
	x := extractOf(t, "album")
	x.Entries = append(x.Entries, Track{Title: "a file here", URL: "file:///etc/passwd"}, Track{URL: "https://a.example/me/city-ports"})
	p := x.About("https://a.example/album")
	if p.Title != "Minecraft - Volume Alpha" || len(p.Tracks) != 5 || p.Tracks[4].Title != "city ports" || p.Tracks[0] != (Track{"Key", "https://c418.bandcamp.com/track/key"}) {
		t.Errorf("%+v", p)
	}
	x = extractOf(t, "soundcloud")
	if p := x.About("https://a.example/one"); len(p.Tracks) != 1 || p.Tracks[0] != (Track{"Flickermood", "https://a.example/one"}) {
		t.Errorf("%+v", p)
	}
}

func TestAPictureAndItsSoundAreOnePlaylist(t *testing.T) {
	x := extractOf(t, "youtube")
	c, err := x.Choose(KindVideo, true)
	if err != nil {
		t.Fatal(err)
	}
	list := c.Playlist()
	for _, want := range []string{
		`URI="/relay?url=https%3A%2F%2Fmedia.example%2F234"`, `CODECS="avc1.4D4020,mp4a.40.2",AUDIO="sound"`,
		"\n/relay?url=https%3A%2F%2Fmedia.example%2F311\n",
	} {
		if !strings.Contains(list, want) {
			t.Errorf("no %s in\n%s", want, list)
		}
	}
}
