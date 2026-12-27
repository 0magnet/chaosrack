package mediaaddress

import (
	"strings"
	"testing"
)

func TestAnAddressIsToldFromAName(t *testing.T) {
	for _, text := range []string{
		"https://a.example/x.mp3", "HTTP://A.EXAMPLE/", " https://a.example/x.mp3 ", "http:", "https:", "https:/", "https:/a.example/x", "http//a.example/x",
		"https://", "https:a.example", "ftp://a.example/x", "file:///etc/passwd", "htps://a.example/x", "ttp:/a.example/x", "//a.example/x", "/stream",
		"www.example", "a.example/live", "a.example:8000", "a.example:80/live", "stream.radio.example", "stream.a.example", "192.168.1.5", "192.168.1.5:8000", "[::1]:8000", "::1",
		"localhost", "localhost:8000/x", "server:8000", "server:80/live", "me:secret@a.example/x", "listen https://a.example/x", "try www.a.example now",
	} {
		if !Recognized(text) {
			t.Errorf("%q would be searched for", text)
		}
	}
	for _, text := range []string{
		"", "jazz", "WRR 101.1", "101.1", "KEXP.org", "1.fm", "AC/DC", "24/7", "R&B", "B.B.King", "J.R.R.Tolkien", "U.S.A.", "St. John/St. Mary", "news: world", "http", "Radio 4", "drum'n'bass", "80:s",
	} {
		if Recognized(text) {
			t.Errorf("%q is taken for an address", text)
		}
	}
}

func TestAnAddressIsReadOrSaidToBeWrong(t *testing.T) {
	for text, want := range map[string]string{
		" https://a.example/x.mp3 ":                    "https://a.example/x.mp3",
		"HTTPS://a.example/a b.mp3?k=1&s=%2Fz#t=3":     "HTTPS://a.example/a%20b.mp3?k=1&s=%2Fz",
		"a.example/live":                               "https://a.example/live",
		"192.168.1.5/live":                             "http://192.168.1.5/live",
		"a.example:8000/live":                          "http://a.example:8000/live",
		"localhost:8000/x.mp3":                         "http://localhost:8000/x.mp3",
		"https://a.example/%E2%82%AC/a%2Fb.mp3?x=y%20": "https://a.example/%E2%82%AC/a%2Fb.mp3?x=y%20",
	} {
		a, why := Read(text)
		if !why.None() || !strings.EqualFold(a.String(), want) {
			t.Errorf("%q is %v %v, want %s", text, a, why, want)
		}
	}
	for text, want := range map[string]Trouble{
		"https://": TroubleHalf, "http:": TroubleHalf, "https:/a.example/x": TroubleHalf, "//a.example/x": TroubleHalf, "/stream": TroubleHalf,
		"listen https://a.example/x": TroubleHalf, "try www.a.example now": TroubleHalf, "https://a.example:/x": TroubleHalf, "http://a%zz/": TroubleHalf,
		"ftp://a.example/x": TroubleScheme, "file:///etc/passwd": TroubleScheme, "javascript://a.example/%0aalert(1)": TroubleScheme,
		"https://me:secret@a.example/x": TroubleSecret, "https://me@a.example/x": TroubleSecret, "me:secret@a.example/x": TroubleSecret,
		"https://a.example/" + strings.Repeat("x", LengthMost): TroubleLong,
	} {
		if a, why := Read(text); why != want {
			t.Errorf("%.40q is %v and %v, want %v", text, a.at, why, want)
		}
	}
}

func TestAnAddressIsNamedByItsFileOrItsHost(t *testing.T) {
	for text, want := range map[string]string{
		"https://a.example/m/My%20Song.mp3?k=1": "My Song", "https://www.a.example/": "a.example", "https://s.a.example:8000/live": "s.a.example",
		"https://a.example/tv/one.m3u8": "one", "https://a.example/watch.html": "a.example",
	} {
		if a, _ := Read(text); a.Name() != want {
			t.Errorf("%s is called %q, want %q", text, a.Name(), want)
		}
	}
}

func TestAPageOfAKnownSiteIsNoSound(t *testing.T) {
	for text, want := range map[string]bool{
		"https://soundcloud.com/a/b": true, "https://m.youtube.com/watch?v=x": true, "https://youtu.be/x": true, "https://a.example/watch.HTML?v=1": true, "https://a.example/live": false,
		"https://notsoundcloud.com/a": false, "https://a.example/soundcloud.com": false, "https://a.bandcamp.com/x.mp3": false,
	} {
		if a, _ := Read(text); a.Page() != want {
			t.Errorf("%s is a page: %v", text, a.Page())
		}
	}
}

func TestALinkCarriesNoPassword(t *testing.T) {
	for text, want := range map[string]bool{
		"https://a.example/x.mp3": true, "http://192.168.1.5:8000/live": true,
		"https://me:secret@a.example/x.mp3": false, "a.example/x.mp3": false, "javascript:alert(1)": false, "": false, "/stream": false, "https://a.example/x#y": false,
	} {
		if Linkable(text) != want {
			t.Errorf("a link has %q: %v", text, !want)
		}
	}
}

func TestATroubleFitsTheRadiosStatusLine(t *testing.T) {
	all := []Trouble{TroubleHalf, TroubleScheme, TroubleSecret, TroubleLong, TroublePage, TroubleList, TroublePlain, TroubleHLS, TroubleKind, TroubleShut, TroubleSilent,
		Refused("404"), Refused("403"), Refused("500"), Refused("no such word")}
	for word := range refusalTroubles {
		all = append(all, Refused(word))
	}
	for _, why := range all {
		if why.None() || why.Detail == "" || len(why.Short) > 40 {
			t.Errorf("%d characters: %+v", len(why.Short), why)
		}
	}
	if Refused("404") != Answered("404") || Refused("<b>") != TroubleShut {
		t.Error("a refusal is not understood")
	}
}
