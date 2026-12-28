//go:build js && wasm && !canvasonly

package attractor

import (
	"strings"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/pagelink"
	"github.com/0magnet/chaosrack/pkg/radiobrowser"
)

// addressPage is a page at protocol whose server relays or not, on a network, for
// as long as the test lasts.
func addressPage(t *testing.T, protocol string, relays bool) {
	t.Helper()
	for name, value := range map[string]any{
		"location":  map[string]any{"protocol": protocol, "search": ""},
		"navigator": map[string]any{"onLine": true},
		"__crRelay": relays,
	} {
		js.Global().Get("Object").Call("defineProperty", js.Global(), name, map[string]any{"value": js.ValueOf(value), "configurable": true, "writable": true})
	}
	t.Cleanup(func() { js.Global().Set("__crRelay", js.Undefined()) })
}

// addressAnswers has fetch answer as answer says, a function of the address, and
// counts what it was asked.
func addressAnswers(t *testing.T, answer string) (asked func() string) {
	t.Helper()
	was := js.Global().Get("fetch")
	t.Cleanup(func() { js.Global().Set("fetch", was) })
	js.Global().Set("fetch", js.Global().Get("Function").New(`var asked = [], answer = `+answer+`;
var f = function (url, opts) {
  if (opts.credentials !== "omit" || opts.referrerPolicy !== "no-referrer") throw new Error("it says who asks");
  asked.push(url);
  var a = answer(url);
  if (!a) return Promise.reject(new Error("CORS"));
  return Promise.resolve({status: a[0], headers: {get: function (n) { return n === "Content-Type" ? a[1] : a[2] || null; }}});
};
f.asked = asked;
return f;`).Invoke())
	return func() string { return js.Global().Get("fetch").Get("asked").Call("join", " ").String() }
}

func TestAnAddressTheBrowserCannotReadGoesThroughTheServerOrSaysWhy(t *testing.T) {
	const at = "https://a.example/x.mp3"
	relayed := mediaaddress.Relayed(at)
	for _, c := range []struct {
		name            string
		relays, relayed bool
		answer, by      string
		why             mediaaddress.Trouble
		asked           string
	}{
		{"it relays it", true, false, `function () { return [200, "audio/mpeg"]; }`, relayed, mediaaddress.Trouble{}, relayed},
		{"it says that it is a page", true, false, `function () { return [415, "", "page"]; }`, "", mediaaddress.TroublePage, relayed},
		{"the address is not there", true, false, `function () { return [502, "", "404"]; }`, "", mediaaddress.Answered("404"), relayed},
		{"the relayed one does not play either", true, true, `function () { return [200, ""]; }`, "", mediaaddress.TroubleKind, ""},
		{"a static page, and a shut site", false, false, `function () { return null; }`, "", mediaaddress.TroubleShut, at},
		{"a static page, and a web page", false, false, `function () { return [200, "text/html; charset=utf-8"]; }`, "", mediaaddress.TroublePage, at},
		{"a static page, and nothing there", false, false, `function () { return [404, "text/html"]; }`, "", mediaaddress.Answered("404"), at},
		{"a static page, and a sound of another kind", false, false, `function () { return [200, "audio/x-odd"]; }`, "", mediaaddress.TroubleKind, at},
	} {
		addressPage(t, "http:", c.relays)
		asked := addressAnswers(t, c.answer)
		if by, _, why := addressOtherWay(at, pagelink.KindSound, func() bool { return true }, c.relayed); by != c.by || why != c.why || asked() != c.asked {
			t.Errorf("%s: by %q, %+v, asked %q", c.name, by, why, asked())
		}
	}
}

func TestAnAddressThatCannotPlayIsAskedOfNoOne(t *testing.T) {
	yes, no := func() bool { return true }, func() bool { return false }
	for _, c := range []struct {
		text, protocol string
		relays         bool
		hls            func() bool
		want           mediaaddress.Trouble
	}{
		{"https://a.example/x.mp3", "https:", false, no, mediaaddress.Trouble{}},
		{"http://a.example/x.mp3", "https:", false, no, mediaaddress.TroublePlain},
		{"http://a.example/x.mp3", "https:", true, no, mediaaddress.Trouble{}},
		{"http://127.0.0.1:9000/x.mp3", "https:", false, no, mediaaddress.Trouble{}},
		{"https://a.example/x.m3u8", "https:", false, no, mediaaddress.TroubleHLS},
		{"https://a.example/x.m3u8", "https:", false, yes, mediaaddress.Trouble{}},
		{"https://a.example/x.pls", "https:", true, yes, mediaaddress.TroubleList},
		{"https://soundcloud.com/a/b", "http:", true, yes, mediaaddress.TroublePage},
		{"https:/a", "http:", true, yes, mediaaddress.TroubleHalf},
	} {
		addressPage(t, c.protocol, c.relays)
		if _, why := addressRead(c.text, c.hls); why != c.want {
			t.Errorf("%s on %s: %+v, want %+v", c.text, c.protocol, why, c.want)
		}
	}
}

func TestAnAddressInFINDIsNotSearchedFor(t *testing.T) {
	r := &radioTuner{}
	for text, want := range map[string]string{" jazz ": "jazz", "https://a.example/secret": "", "http:": "", "a.example/x": "", "WRR 101.1": "WRR 101.1"} {
		r.find = js.ValueOf(map[string]any{"value": text})
		if got := r.findName(); got != want {
			t.Errorf("%q is searched for as %q", text, got)
		}
	}
}

func TestALinkHasTheAddressOnAirAndDoesNotPlayIt(t *testing.T) {
	was := aud.tuned
	defer func() { aud.tuned = was }()
	r := &radioTuner{onAir: radiobrowser.Station{Name: "x", URL: "https://a.example/x.mp3"}}
	if aud.tuned = r.onAir.URL; r.linkAddress() != r.onAir.URL || r.linkStation() != "" {
		t.Errorf("on air, the link has %q", r.linkAddress())
	}
	if aud.tuned = mediaaddress.Relayed(r.onAir.URL); r.linkAddress() != "https://a.example/x.mp3" {
		t.Errorf("relayed, the link has %q", r.linkAddress())
	}
	r.songs.onAir = true
	if got := r.linkAddress(); got != "" {
		t.Errorf("with a song on, the link has %q", got)
	}
	r.songs.onAir = false
	for _, url := range []string{"https://me:secret@a.example/x.mp3", "blob:x", ""} {
		if r.onAir.URL = url; r.linkAddress() != "" {
			t.Errorf("the link has %q", url)
		}
	}
	r.onAir = radiobrowser.Station{UUID: "u", URL: "https://a.example/x"}
	if r.linkAddress() != "" {
		t.Error("a station is in the link twice")
	}

	aud.tuned = ""
	asked := addressAnswers(t, `function () { return [200, "audio/mpeg"]; }`)
	linked := &radioTuner{}
	linked.addressLinked("https://a.example/x.mp3")
	if linked.addressOn() || linked.airing() || asked() != "" || linked.linkAddress() != "https://a.example/x.mp3" {
		t.Errorf("a link's address is on air %v, asked %q, and the link has %q", linked.airing(), asked(), linked.linkAddress())
	}
	linked = &radioTuner{}
	linked.addressLinked("https://me:secret@a.example/x.mp3")
	if linked.address.waiting != "" {
		t.Error("a link with a password in it is taken")
	}
}

func TestPOSOfAnAddressIsNotTheSongs(t *testing.T) {
	s := &radioSongs{from: 40}
	s.addressed = true
	*s.fromNow() = 7
	if s.from != 40 || s.addressFrom != 7 {
		t.Errorf("the song is to start at %v, the address at %v", s.from, s.addressFrom)
	}
}

func TestAVideosAddressKeepsItsHostsName(t *testing.T) {
	for want, c := range map[string]videoClip{
		"clip": {name: "A/clip.mp4"}, "a.example": {name: "a.example", address: true}, "News 7.5": {name: "News 7.5", about: "news"},
	} {
		if got := c.title(); got != want || !strings.Contains(c.label(0), want) {
			t.Errorf("it is called %q and %q, want %q", got, c.label(0), want)
		}
	}
}
