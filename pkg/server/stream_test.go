//go:build !js

package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestTheStreamIsRelayedAtSlashStream(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		if _, err := w.Write([]byte("ID3 not really mp3")); err != nil {
			t.Error(err)
		}
	}))
	defer up.Close()
	defer func(was string) { streamSource = was }(streamSource)
	streamSource = up.URL
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mountStream(r)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stream", http.NoBody))
	if rec.Code != http.StatusOK || rec.Body.String() != "ID3 not really mp3" || rec.Header().Get("Content-Type") != "audio/mpeg" {
		t.Errorf("/stream gave %d %q %q, want the upstream's bytes as audio/mpeg", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}
}

func TestAStreamThatFailsIsABadGateway(t *testing.T) {
	up := httptest.NewServer(http.NotFoundHandler())
	defer up.Close()
	defer func(was string) { streamSource = was }(streamSource)
	streamSource = up.URL
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mountStream(r)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stream", http.NoBody))
	if rec.Code != http.StatusBadGateway {
		t.Errorf("/stream for a missing upstream gave %d, want 502", rec.Code)
	}
}
