//go:build !js

package server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/mediarelay"
)

const relayTestSound = "0123456789"

// relayTestSite is a site to relay from, and what it was last asked.
type relayTestSite struct {
	*httptest.Server
	asked chan *http.Request
}

// relaySite is a site that answers target with say, and the relay as a server has
// it but that it may connect to that site, which is on this machine.
func relaySite(t *testing.T, say http.HandlerFunc) (*relayTestSite, *gin.Engine) {
	t.Helper()
	site := &relayTestSite{asked: make(chan *http.Request, 100)}
	site.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		site.asked <- r
		say(w, r)
	}))
	t.Cleanup(site.Close)
	here := netip.MustParseAddrPort(site.Listener.Addr().String())
	return site, relayEngine(func(at netip.AddrPort) error {
		if at == here {
			return nil
		}
		return mediarelay.DialAllowed(at)
	})
}

func relayEngine(allowed func(netip.AddrPort) error) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mountRelay(r, mediarelay.Client(allowed))
	return r
}

// relaySays is a site's answer of kind.
func relaySays(kind, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header()["Content-Type"] = []string{kind}
		_, _ = io.WriteString(w, body) //nolint:errcheck // the test sees what came
	}
}

func TestTheRelayServesASoundWholeAndInPart(t *testing.T) {
	site, r := relaySite(t, func(w http.ResponseWriter, q *http.Request) {
		w.Header().Set("Set-Cookie", "a=b")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "audio/mpeg")
		http.ServeContent(w, q, "", time.Time{}, strings.NewReader(relayTestSound))
	})
	at := mediaaddress.Relayed(site.URL + "/a.mp3?k=1&l=2")
	rec := musicAsk(r, at, func(q *http.Request) {
		q.Header.Set("Range", "bytes=3-5")
		q.Header.Set("Cookie", "secret=1")
		q.Header.Set("Authorization", "Basic x")
		q.Header.Set("Referer", "http://127.0.0.1:8080/#here")
		q.Header.Set("User-Agent", "a browser")
	})
	h := rec.Header()
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "345" || h.Get("Content-Range") != "bytes 3-5/10" || h.Get("Content-Type") != "audio/mpeg" {
		t.Errorf("%d %q %v", rec.Code, rec.Body, h)
	}
	if h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Set-Cookie") != "" || h.Get("Access-Control-Allow-Origin") != "" || h.Get("Cross-Origin-Resource-Policy") != "same-origin" {
		t.Errorf("answered with %v", h)
	}
	asked := <-site.asked
	if asked.URL.String() != "/a.mp3?k=1&l=2" {
		t.Errorf("asked for %s", asked.URL)
	}
	for name := range asked.Header {
		if name != "Range" && name != "User-Agent" {
			t.Errorf("the site was sent %s", name)
		}
	}
	if ua := asked.Header.Get("User-Agent"); ua != "chaosrack" {
		t.Errorf("the site was told %q", ua)
	}
	if rec := musicAsk(r, at, func(q *http.Request) { q.Header.Set("Range", "bytes=90-") }); rec.Code != http.StatusRequestedRangeNotSatisfiable {
		t.Errorf("past its end: %d", rec.Code)
	}
	rec = musicAsk(r, at, func(q *http.Request) { q.Method = http.MethodHead })
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 || rec.Header().Get("Content-Length") != "10" {
		t.Errorf("HEAD: %d %q %v", rec.Code, rec.Body, rec.Header())
	}
}

func TestTheRelayIsThisMachinesPagesAlone(t *testing.T) {
	site, r := relaySite(t, relaySays("audio/mpeg", relayTestSound))
	at := mediaaddress.Relayed(site.URL + "/a.mp3")
	for name, change := range map[string]func(*http.Request){
		"another site's fetch":         func(q *http.Request) { q.Header.Set("Origin", "https://evil.example") },
		"another site's audio element": func(q *http.Request) { q.Header.Set("Sec-Fetch-Site", "cross-site") },
		"another port's page":          func(q *http.Request) { q.Header.Set("Sec-Fetch-Site", "same-site") },
		"an address typed or a link":   func(q *http.Request) { q.Header.Set("Sec-Fetch-Site", "none") },
		"a browser that does not say":  func(q *http.Request) { q.Header.Del("Sec-Fetch-Site") },
		"a name turned to loopback":    func(q *http.Request) { q.Host = "evil.example:8080" },
		"another machine":              func(q *http.Request) { q.RemoteAddr = "192.168.1.9:40000" },
	} {
		if rec := musicAsk(r, at, change); rec.Code != http.StatusForbidden || rec.Body.Len() != 0 {
			t.Errorf("%s got %d %q", name, rec.Code, rec.Body)
		}
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions} {
		if rec := musicAsk(r, at, func(q *http.Request) { q.Method = method }); rec.Code != http.StatusNotFound {
			t.Errorf("%s got %d", method, rec.Code)
		}
	}
	if n := len(site.asked); n != 0 {
		t.Errorf("the site was asked %d times", n)
	}
}

// relayRefused is the word r refuses address with.
func relayRefused(t *testing.T, r *gin.Engine, address string) string {
	t.Helper()
	rec := musicAsk(r, mediaaddress.Relayed(address), nil)
	if rec.Code < 400 || rec.Body.Len() != 0 {
		t.Errorf("%s gave %d %q", address, rec.Code, rec.Body)
	}
	return rec.Header().Get(mediaaddress.RelayRefusal)
}

func TestTheRelayAnswersOnlySoundsVideosAndPictures(t *testing.T) {
	kind, body := "", "<script>alert(1)</script>"
	site, r := relaySite(t, func(w http.ResponseWriter, q *http.Request) { relaySays(kind, body)(w, q) })
	for _, c := range []struct{ kind, file, want string }{
		{"text/html; charset=utf-8", "/a.mp3", mediaaddress.RefusalPage},
		{"application/xhtml+xml", "/a", mediaaddress.RefusalPage},
		{"image/svg+xml", "/a.mp3", mediaaddress.RefusalKind},
		{"image/svg+xml", "/a.png", mediaaddress.RefusalKind},
		{"image/x-icon", "/a.png", mediaaddress.RefusalKind},
		{"text/plain", "/a.svg", mediaaddress.RefusalKind},
		{"text/javascript", "/a.mp3", mediaaddress.RefusalKind},
		{"application/json", "/a.mp4", mediaaddress.RefusalKind},
		{"application/octet-stream", "/a", mediaaddress.RefusalKind},
		{"text/plain", "/a.html", mediaaddress.RefusalKind},
		{"", "/", mediaaddress.RefusalKind},
		{"audio/x-scpls", "/a", mediaaddress.RefusalList},
		{"text/plain", "/a.m3u", mediaaddress.RefusalList},
		{"audio/x-mpegurl", "/a", mediaaddress.RefusalList},
		{"text/plain", "/a.m3u8", mediaaddress.RefusalList},
	} {
		kind = c.kind
		if got := relayRefused(t, r, site.URL+c.file); got != c.want {
			t.Errorf("%s as %q is refused with %q, want %q", c.file, c.kind, got, c.want)
		}
	}
	for _, c := range []struct{ kind, file, want string }{
		{"Audio/AAC; x=1", "/live", "audio/aac"}, {"video/mp2t", "/1", "video/mp2t"}, {"application/ogg", "/a", "audio/ogg"},
		{"application/octet-stream", "/a.MP3", "audio/mpeg"}, {"text/plain", "/1.ts", "video/mp2t"}, {"", "/1.m4s", "video/mp4"},
		{"image/jpg", "/a", "image/jpeg"}, {"Image/PNG; x=1", "/a.svg", "image/png"}, {"image/avif", "/a", "image/avif"}, {"application/octet-stream", "/a.webp", "image/webp"},
	} {
		kind = c.kind
		rec := musicAsk(r, mediaaddress.Relayed(site.URL+c.file), nil)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != c.want {
			t.Errorf("%s as %q is %d %q, want %q", c.file, c.kind, rec.Code, rec.Header().Get("Content-Type"), c.want)
		}
	}
}

func TestTheRelayTakesOnlyWebAddresses(t *testing.T) {
	r := relayEngine(mediarelay.DialAllowed)
	for _, address := range []string{"", "file:///etc/passwd", "ftp://a.example/x", "gopher://a.example/", "https://me:secret@a.example/x", "http://", "/stream"} {
		if got := relayRefused(t, r, address); got != mediaaddress.RefusalAddress {
			t.Errorf("%q is refused with %q", address, got)
		}
	}
}

func TestTheRelayConnectsToNothingOfThisMachine(t *testing.T) {
	for at, want := range map[string]bool{
		"127.0.0.1": false, "127.9.9.9": false, "0.0.0.0": false, "0.1.2.3": false, "169.254.169.254": false, "224.0.0.1": false, "::1": false, "::": false,
		"::ffff:127.0.0.1": false, "::ffff:169.254.1.1": false, "fe80::1%eth0": false, "ff02::1": false,
		"192.168.1.5": true, "10.0.0.1": true, "172.16.0.1": true, "fd00::1": true, "93.184.216.34": true, "2606:2800:220:1::1": true,
	} {
		if err := mediarelay.DialAllowed(netip.AddrPortFrom(netip.MustParseAddr(at), 80)); (err == nil) != want {
			t.Errorf("%s: %v", at, err)
		}
	}
	// By the client itself, with a server there to be reached.
	site := httptest.NewServer(relaySays("audio/mpeg", relayTestSound))
	defer site.Close()
	_, port, _ := strings.Cut(strings.TrimPrefix(site.URL, "http://"), ":")
	r := relayEngine(mediarelay.DialAllowed)
	for _, host := range []string{"127.0.0.1", "localhost", "[::1]", "[::ffff:127.0.0.1]", "0.0.0.0", "2130706433", "127.1"} {
		if got := relayRefused(t, r, "http://"+host+":"+port+"/a.mp3"); got != mediaaddress.RefusalMachine && got != mediaaddress.RefusalSilent {
			t.Errorf("%s is refused with %q", host, got)
		}
	}
	if got := relayRefused(t, r, site.URL); got != mediaaddress.RefusalMachine {
		t.Errorf("it is refused with %q", got)
	}
}

// The names are asked for by the dialer, so what one comes to is what is checked.
func TestARedirectIsHeldToTheSameRules(t *testing.T) {
	inner := httptest.NewServer(relaySays("audio/mpeg", "of this machine"))
	defer inner.Close()
	var to string
	site, r := relaySite(t, func(w http.ResponseWriter, q *http.Request) {
		switch q.URL.Path {
		case "/a.mp3":
			relaySays("audio/mpeg", relayTestSound)(w, q)
		case "/round":
			http.Redirect(w, q, "/round", http.StatusFound)
		default:
			http.Redirect(w, q, to, http.StatusFound)
		}
	})
	for at, want := range map[string]string{
		inner.URL: mediaaddress.RefusalMachine, strings.Replace(inner.URL, "127.0.0.1", "localhost", 1): mediaaddress.RefusalMachine,
		"file:///etc/passwd": mediaaddress.RefusalAddress, "https://me:secret@a.example/": mediaaddress.RefusalAddress, "/round": mediaaddress.RefusalRound,
	} {
		to = at
		if got := relayRefused(t, r, site.URL+"/go"); got != want {
			t.Errorf("sent on to %s it is refused with %q, want %q", at, got, want)
		}
	}
	for len(site.asked) > 0 {
		<-site.asked
	}
	to = "/a.mp3"
	if rec := musicAsk(r, mediaaddress.Relayed(site.URL+"/go?key=1"), nil); rec.Code != http.StatusOK || rec.Body.String() != relayTestSound {
		t.Errorf("sent on to a sound: %d %q", rec.Code, rec.Body)
	}
	<-site.asked
	if second := <-site.asked; second.Referer() != "" {
		t.Errorf("the next site is told of %s", second.Referer())
	}
}

func TestAPlaylistsPartsComeThroughTheRelay(t *testing.T) {
	site, r := relaySite(t, func(w http.ResponseWriter, q *http.Request) {
		switch q.URL.Path {
		case "/old/live.m3u8":
			http.Redirect(w, q, "/tv/live.m3u8", http.StatusFound)
		case "/tv/live.m3u8":
			relaySays("text/plain", "#EXTM3U\n#EXT-X-VERSION:3\n#EXTINF:4,\n1.ts\n")(w, q)
		case "/tv/1.ts":
			relaySays("application/octet-stream", relayTestSound)(w, q)
		case "/key.m3u8":
			relaySays("application/x-mpegURL", "#EXTM3U\n#EXT-X-KEY:METHOD=AES-128,URI=\"k\"\n1.ts\n")(w, q)
		}
	})
	rec := musicAsk(r, mediaaddress.Relayed(site.URL+"/old/live.m3u8"), func(q *http.Request) { q.Header.Set("Range", "bytes=0-") })
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != mediaaddress.TypeHLS {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	if asked := <-site.asked; asked.Header.Get("Range") != "" {
		t.Error("a part of the playlist was asked for")
	}
	lines := strings.Split(strings.TrimSpace(rec.Body.String()), "\n")
	part := lines[len(lines)-1]
	if want := mediaaddress.Relayed(site.URL + "/tv/1.ts"); part != want {
		t.Fatalf("its part is at %s, want %s", part, want)
	}
	if rec := musicAsk(r, part, nil); rec.Body.String() != relayTestSound || rec.Header().Get("Content-Type") != "video/mp2t" {
		t.Errorf("the part: %d %q %v", rec.Code, rec.Body, rec.Header())
	}
	if got := relayRefused(t, r, site.URL+"/key.m3u8"); got != mediaaddress.RefusalEncrypted {
		t.Errorf("an encrypted one is refused with %q", got)
	}
}

func TestAnAnswerThatIsNoneSaysWhichItWas(t *testing.T) {
	site, r := relaySite(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	if got := relayRefused(t, r, site.URL+"/gone.mp3"); got != "404" {
		t.Errorf("refused with %q", got)
	}
	site.Close()
	if got := relayRefused(t, r, site.URL+"/gone.mp3"); got != mediaaddress.RefusalSilent {
		t.Errorf("with no server, refused with %q", got)
	}
}

func TestTheRelayStopsWhenThePageGoes(t *testing.T) {
	gone := make(chan struct{})
	site, r := relaySite(t, func(w http.ResponseWriter, q *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		for q.Context().Err() == nil {
			fmt.Fprint(w, relayTestSound) //nolint:errcheck // it ends as the reader goes
			w.(http.Flusher).Flush()      //nolint:errcheck,forcetypeassert // net/http's own
			time.Sleep(time.Millisecond)
		}
		close(gone)
	})
	page := httptest.NewServer(r)
	defer page.Close()
	ctx, leave := context.WithCancel(context.Background())
	defer leave()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, page.URL+mediaaddress.RelayPath+"?url="+url.QueryEscape(site.URL+"/live"), http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck // cut short
	if _, err := io.ReadFull(resp.Body, make([]byte, 100)); err != nil {
		t.Fatal(err)
	}
	leave()
	select {
	case <-gone:
	case <-time.After(10 * time.Second):
		t.Error("the site is still read from")
	}
}
