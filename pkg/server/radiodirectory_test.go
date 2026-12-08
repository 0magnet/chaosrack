//go:build !js

package server

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/radiobrowser"
)

// radioDirectoryOver is a relay over the given mirrors, with no waits
// between rounds, and the router serving it.
func radioDirectoryOver(t *testing.T, mirrors ...string) (*radioDirectory, *gin.Engine) {
	t.Helper()
	d := newRadioDirectory()
	d.servers = mirrors
	d.retries = []time.Duration{0, 0}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mountRadioDirectory(r, d)
	return d, r
}

func radioGet(r *gin.Engine, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, http.NoBody))
	return rec
}

func TestTheRadioRelayWaitsOutABusyDirectory(t *testing.T) {
	var asked atomic.Int32
	busy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer busy.Close()
	// The second mirror is busy for its first answer, as both are at times.
	var second atomic.Int32
	flaky := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if second.Add(1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		if r.URL.Path != "/json/stations/search" || r.URL.Query().Get("state") != "Texas" {
			t.Errorf("asked for %s", r.URL)
		}
		if _, err := w.Write([]byte(`[{"name":"KERA"}]`)); err != nil {
			t.Error(err)
		}
	}))
	defer flaky.Close()
	_, r := radioDirectoryOver(t, busy.URL, flaky.URL)
	rec := radioGet(r, "/radiobrowser/json/stations/search?state=Texas")
	if rec.Header().Get(radiobrowser.RelayHeader) == "" {
		t.Error("the answer does not say it is from the relay")
	}
	if rec.Code != http.StatusOK || rec.Body.String() != `[{"name":"KERA"}]` {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
	// Kept: asked again, neither mirror hears of it.
	before := asked.Load() + second.Load()
	if rec := radioGet(r, "/radiobrowser/json/stations/search?state=Texas"); rec.Code != http.StatusOK {
		t.Fatalf("second ask: %d", rec.Code)
	}
	if after := asked.Load() + second.Load(); after != before {
		t.Errorf("the kept answer went to the directory again (%d asks, then %d)", before, after)
	}
}

func TestTheRadioRelayRefusesWhatTheModuleDoesNotAsk(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("relayed %s", r.URL)
	}))
	defer up.Close()
	_, r := radioDirectoryOver(t, up.URL)
	for _, p := range []string{"/radiobrowser/json/url/abc", "/radiobrowser/json/stations", "/radiobrowser/../etc/passwd", "/radiobrowser/json/vote/1"} {
		if rec := radioGet(r, p); rec.Code == http.StatusOK {
			t.Errorf("%s was relayed", p)
		}
	}
}

func TestTheRadioRelayGivesUpAsABadGateway(t *testing.T) {
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer down.Close()
	_, r := radioDirectoryOver(t, down.URL)
	if rec := radioGet(r, "/radiobrowser/json/countries"); rec.Code != http.StatusBadGateway {
		t.Errorf("got %d, want 502", rec.Code)
	}
}

func TestAStaleRadioAnswerIsAskedForAgain(t *testing.T) {
	var n atomic.Int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		if _, err := w.Write([]byte(`[]`)); err != nil {
			t.Error(err)
		}
	}))
	defer up.Close()
	d, r := radioDirectoryOver(t, up.URL)
	at := time.Now()
	d.now = func() time.Time { return at }
	radioGet(r, "/radiobrowser/json/stations/search?name=x")
	at = at.Add(11 * time.Minute)
	radioGet(r, "/radiobrowser/json/stations/search?name=x")
	if n.Load() != 2 {
		t.Errorf("the directory was asked %d times, want 2", n.Load())
	}
}

func TestPagesAskingTogetherShareOneRadioRequest(t *testing.T) {
	var n atomic.Int32
	release := make(chan struct{})
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		<-release
		if _, err := w.Write([]byte(`[]`)); err != nil {
			t.Error(err)
		}
	}))
	defer up.Close()
	_, r := radioDirectoryOver(t, up.URL)
	done := make(chan int, 5)
	for range 5 {
		go func() { done <- radioGet(r, "/radiobrowser/json/countries").Code }()
	}
	for n.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond)
	close(release)
	for range 5 {
		if code := <-done; code != http.StatusOK {
			t.Errorf("a page got %d", code)
		}
	}
	if n.Load() != 1 {
		t.Errorf("the directory was asked %d times, want 1", n.Load())
	}
}
