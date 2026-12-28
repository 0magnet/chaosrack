//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/pagelink"
	"github.com/0magnet/chaosrack/pkg/radiobrowser"
)

// pageLinksPage is an address page (addressPage) whose server finds what is on pages.
func pageLinksPage(t *testing.T) {
	t.Helper()
	addressPage(t, "http:", true)
	js.Global().Set("__crPageLinks", 1)
	t.Cleanup(func() { js.Global().Set("__crPageLinks", js.Undefined()) })
}

func TestAPageIsPlayedFromTheServerThatFindsWhatIsOnIt(t *testing.T) {
	const page, sound = "https://soundcloud.com/a/b", "https://a.example/x.mp3"
	hls := func() bool { return true }
	if at, relayed := addressSource(page, pagelink.KindSound, hls); at != page || relayed {
		t.Errorf("a server that finds nothing plays it from %q", at)
	}
	pageLinksPage(t)
	if _, why := addressRead(page, hls); !why.None() {
		t.Errorf("a page is refused: %+v", why)
	}
	if at, relayed := addressSource(page, pagelink.KindSound, hls); at != pagelink.Media(page, pagelink.KindSound, true) || !relayed {
		t.Errorf("a page is played from %q", at)
	}
	if at, relayed := addressSource(sound, pagelink.KindSound, hls); at != sound || relayed {
		t.Errorf("a sound is played from %q", at)
	}
}

func TestWhyAPageDoesNotPlayIsItsServersWord(t *testing.T) {
	const page, other = "https://soundcloud.com/a/b", "https://a.example/watch"
	pageLinksPage(t)
	hls := func() bool { return true }
	for _, c := range []struct {
		name, at   string
		relayed    bool
		answer, by string
		why        mediaaddress.Trouble
	}{
		{"a protected one", page, true, `function () { return [502, "", "page-protected"]; }`, "", mediaaddress.Refused(mediaaddress.RefusalPageProtected)},
		{"one of a kind not played", page, true, `function () { return [200, "audio/x-odd"]; }`, "", mediaaddress.TroubleKind},
		{"a page of a site not known by name", other, false, `function () { return [415, "", "page"]; }`, pagelink.Media(other, pagelink.KindVideo, true), mediaaddress.Trouble{}},
	} {
		addressAnswers(t, c.answer)
		if by, _, why := addressOtherWay(c.at, pagelink.KindVideo, hls, c.relayed); by != c.by || why != c.why {
			t.Errorf("%s: by %q, %+v", c.name, by, why)
		}
	}
}

// The tracks of an album are numbered in its order, whatever their names say.
func TestAnAlbumsTracksStandInTheirOrder(t *testing.T) {
	tracks := []radiobrowser.Station{{Name: "Zebra", Track: true}, {Name: "Live at 101.5 FM", Track: true}, {Name: "Apple", Track: true}}
	on := radiobrowser.DialBand(tracks, radiobrowser.BandOf(tracks[0]))
	if len(on) != 3 || on[0].Name != "Zebra" || on[2].Name != "Apple" {
		t.Errorf("on the dial: %+v", on)
	}
	r := &radioTuner{stations: on, playing: 2, onAir: on[2]}
	if r.trackNext() {
		t.Error("something follows the last track")
	}
	r.playing, r.onAir = 0, radiobrowser.Station{Name: "x", URL: "https://a.example/x"}
	if r.trackNext() {
		t.Error("something follows a station")
	}
}
