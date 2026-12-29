//go:build !js

package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/mediarelay"
	"github.com/0magnet/chaosrack/pkg/pagelink"
)

const pageTestAddress = "https://a.example/one"

// pageLinksEngine is a server whose pages are read by read, with the site as in
// relaySite.
func pageLinksEngine(t *testing.T, say http.HandlerFunc, read func(site, address string) (pagelink.Extract, error)) (*relayTestSite, *gin.Engine) {
	t.Helper()
	site, _ := relaySite(t, say)
	here := netip.MustParseAddrPort(site.Listener.Addr().String())
	r := gin.New()
	pageLinksServe(r, mediarelay.Client(func(at netip.AddrPort) error {
		if at == here {
			return nil
		}
		return mediarelay.DialAllowed(at)
	}), newPageReader(func(_ context.Context, address string) (pagelink.Extract, error) { return read(site.URL, address) }))
	return site, r
}

// pageSoundOf is a page with one sound, at at.
func pageSoundOf(at string) pagelink.Extract {
	none := "none"
	return pagelink.Extract{Title: "One", Formats: []pagelink.Format{{
		URL: at, Protocol: "https", Ext: "mp3", Video: &none,
		Headers: map[string]string{"Referer": "https://a.example/", "Cookie": "secret=1"},
	}}}
}

func TestAPagesSoundIsServedInPartAndItsPageReadOnce(t *testing.T) {
	reads := 0
	site, r := pageLinksEngine(t, func(w http.ResponseWriter, q *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		http.ServeContent(w, q, "", time.Time{}, strings.NewReader(relayTestSound))
	}, func(site, address string) (pagelink.Extract, error) {
		reads++
		if address != pageTestAddress {
			t.Errorf("read %q", address)
		}
		return pageSoundOf(site + "/one.mp3"), nil
	})
	rec := musicAsk(r, pagelink.About(pageTestAddress), nil)
	var p pagelink.Page
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || len(p.Tracks) != 1 || p.Tracks[0] != (pagelink.Track{Title: "One", URL: pageTestAddress}) {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
	for range 2 {
		rec = musicAsk(r, pagelink.Media(pageTestAddress, pagelink.KindSound, false), func(q *http.Request) { q.Header.Set("Range", "bytes=3-5") })
		if rec.Code != http.StatusPartialContent || rec.Body.String() != "345" {
			t.Errorf("%d %q", rec.Code, rec.Body)
		}
		if asked := <-site.asked; asked.Header.Get("Referer") != "https://a.example/" || asked.Header.Get("Cookie") != "" {
			t.Errorf("the site was sent %v", asked.Header)
		}
	}
	if reads != 1 {
		t.Errorf("the page was read %d times", reads)
	}
}

func TestAPageIsReadAnewWhenItsAddressHasRunOut(t *testing.T) {
	reads := 0
	_, r := pageLinksEngine(t, func(w http.ResponseWriter, q *http.Request) {
		if q.URL.Path == "/1" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		relaySays("audio/mpeg", relayTestSound)(w, q)
	}, func(site, _ string) (pagelink.Extract, error) {
		reads++
		return pageSoundOf(site + "/" + strconv.Itoa(reads)), nil
	})
	rec := musicAsk(r, pagelink.Media(pageTestAddress, pagelink.KindSound, false), nil)
	if rec.Code != http.StatusOK || rec.Body.String() != relayTestSound || rec.Header().Get(mediaaddress.RelayRefusal) != "" || reads != 2 {
		t.Errorf("%d %q %v after %d reads", rec.Code, rec.Body, rec.Header(), reads)
	}
}

func TestAPageLinkIsRefusedWithAReason(t *testing.T) {
	own := false
	_, r := pageLinksEngine(t, relaySays("text/html", "hello"), func(site, address string) (pagelink.Extract, error) {
		switch {
		case strings.HasSuffix(address, "/login"):
			return pagelink.Extract{}, pageRefusalOf("ERROR: [x] Sign in to confirm")
		case strings.HasSuffix(address, "/none"):
			return pagelink.Extract{Kind: "playlist"}, nil
		case strings.HasSuffix(address, "/machine"):
			own = true
			return pageSoundOf("http://127.0.0.1:1/a.mp3"), nil
		}
		return pageSoundOf(site + "/page"), nil
	})
	for at, want := range map[string]string{
		pagelink.About("https://a.example/login"):                                mediaaddress.RefusalPageLogin,
		pagelink.About("https://a.example/none"):                                 mediaaddress.RefusalPageEmpty,
		pagelink.About("file:///etc/passwd"):                                     mediaaddress.RefusalAddress,
		pagelink.Media("https://a.example/machine", pagelink.KindSound, false):   mediaaddress.RefusalMachine,
		pagelink.Media("https://a.example/a-page", pagelink.KindSound, false):    mediaaddress.RefusalPage,
		pagelink.Media("https://a.example/a-page", pagelink.KindVideo, false):    mediaaddress.RefusalPageEmpty,
		pagelink.Media("https://a.example/login?x=1", pagelink.KindVideo, false): mediaaddress.RefusalPageEmpty,
	} {
		rec := musicAsk(r, at, nil)
		if got := rec.Header().Get(mediaaddress.RelayRefusal); got != want || rec.Code < 400 {
			t.Errorf("%s: %d %q, want %q", at, rec.Code, got, want)
		}
	}
	if !own {
		t.Error("the page of this machine's sound was not read")
	}
	for name, change := range map[string]func(*http.Request){
		"another site": func(q *http.Request) { q.Header.Set("Sec-Fetch-Site", "cross-site") },
		"another host": func(q *http.Request) { q.RemoteAddr = "192.168.1.9:1000" },
	} {
		if rec := musicAsk(r, pagelink.About(pageTestAddress), change); rec.Code != http.StatusForbidden {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
}

// The program is run with no settings of the operator's and the address after a --.
func TestYtDlpIsAskedForWhatThereIsAndToFetchNothing(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "yt-dlp")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" >" + dir + "/asked\nfor last; do :; done\ncase $last in *bad) echo 'ERROR: [DRM] The requested site is known to use DRM' >&2; exit 1;; esac\necho '{\"title\":\"One\"}'\n"
	if err := os.WriteFile(program, []byte(script), 0o700); err != nil { //nolint:gosec // it has to run
		t.Fatal(err)
	}
	read := ytdlpRead(program)
	x, err := read(t.Context(), pageTestAddress)
	if err != nil || x.Title != "One" {
		t.Errorf("%+v, %v", x, err)
	}
	f, err := os.Open(filepath.Join(dir, "asked")) //nolint:gosec // the test's own
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()           //nolint:errcheck // read only
	asked, _ := io.ReadAll(f) //nolint:errcheck // the test sees what came
	if s := string(asked); !strings.HasPrefix(s, "--ignore-config\n") || !strings.Contains(s, "\n--skip-download\n") || !strings.HasSuffix(s, "\n--\n"+pageTestAddress+"\n") {
		t.Errorf("asked with\n%s", s)
	}
	if _, err := read(t.Context(), "https://a.example/bad"); !errors.Is(err, pageRefusalError(mediaaddress.RefusalPageProtected)) {
		t.Errorf("a protected one: %v", err)
	}
}
