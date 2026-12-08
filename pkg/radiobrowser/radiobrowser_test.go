package radiobrowser

import (
	"net/url"
	"strings"
	"testing"
)

func TestSearchPathSetsOnlyWhatIsGiven(t *testing.T) {
	p := SearchPath(Query{CountryCode: "US", State: " Texas ", Tag: "jazz"})
	path, raw, _ := strings.Cut(p, "?")
	if path != "/json/stations/search" {
		t.Fatalf("path %q", path)
	}
	v, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"countrycode": "US", "state": "Texas", "tag": "jazz", "limit": "100", "hidebroken": "true", "order": "clickcount", "reverse": "true"}
	for k, w := range want {
		if got := v.Get(k); got != w {
			t.Errorf("%s = %q, want %q", k, got, w)
		}
	}
	if v.Has("name") {
		t.Error("an empty name was sent")
	}
}

func TestPlacesKeepsTheCommonOnesByName(t *testing.T) {
	ps, err := Places([]byte(`[{"name":"Texas","stationcount":454},{"name":"Texs","stationcount":1},{"name":"Alaska","stationcount":40},{"name":" ","stationcount":90}]`), 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 2 || ps[0].Name != "Alaska" || ps[1].Name != "Texas" {
		t.Errorf("got %+v", ps)
	}
}

func TestUnplayable(t *testing.T) {
	plain, secure, hls := Page{}, Page{Secure: true}, Page{HLS: true}
	for _, c := range []struct {
		s  Station
		p  Page
		ok bool
	}{
		{Station{URL: "https://a.example/live.mp3"}, secure, true},
		{Station{URL: "http://a.example/live.mp3"}, plain, true},
		{Station{URL: "http://a.example/live.mp3"}, secure, false},
		{Station{URL: "https://a.example/live.m3u8"}, plain, false},
		{Station{URL: "https://a.example/live", HLS: 1}, plain, false},
		{Station{URL: "https://a.example/live.m3u8"}, hls, true},
		{Station{URL: "https://a.example/live", HLS: 1}, hls, true},
		{Station{}, hls, false},
	} {
		if got := Unplayable(c.s, c.p) == ""; got != c.ok {
			t.Errorf("%+v on %+v: playable %v, want %v", c.s, c.p, got, c.ok)
		}
	}
}

func TestStationsAndPlayable(t *testing.T) {
	ss, err := Stations([]byte(`[
		{"stationuuid":"1","name":"KERA  News","url_resolved":"https://s.example/kera","codec":"MP3","bitrate":128},
		{"stationuuid":"2","name":"Dup","url_resolved":"https://s.example/kera"},
		{"stationuuid":"3","name":"Old","url_resolved":"http://s.example/old"},
		{"stationuuid":"4","name":"Hls","url_resolved":"https://s.example/x.m3u8","hls":1}]`))
	if err != nil {
		t.Fatal(err)
	}
	got := Playable(ss, Page{Secure: true})
	if len(got) != 1 || got[0].UUID != "1" {
		t.Fatalf("playable %+v", got)
	}
	if l := Label(got[0]); l != "KERA News · 128k mp3" {
		t.Errorf("label %q", l)
	}
	if l := Label(Station{Name: "Plain", Codec: "UNKNOWN"}); l != "Plain" {
		t.Errorf("label %q", l)
	}
}

func TestClickAndStatesPathsEscape(t *testing.T) {
	if p := StatesPath("The United States Of America"); p != "/json/states/The%20United%20States%20Of%20America/?hidebroken=true" {
		t.Errorf("states %q", p)
	}
	if p := ClickPath("a/b"); p != "/json/url/a%2Fb" {
		t.Errorf("click %q", p)
	}
}
