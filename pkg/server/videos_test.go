//go:build !js

package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/videodeck"
)

func TestTheVideosFolderHasTheMusicsGuards(t *testing.T) {
	const held = "0123456789"
	top := t.TempDir()
	dir := filepath.Join(top, "clips")
	for _, name := range []string{"clips/a b.mp4", "clips/sub/ü.webm", "clips/notes.txt", "clips/song.mp3", "clips/.hidden.mp4", "clips/photo.JPG", "clips/drawing.svg", "secret.mp4"} {
		file := filepath.Join(top, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(held), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for link, to := range map[string]string{"out.mp4": "../secret.mp4", "up": ".."} {
		if err := os.Symlink(to, filepath.Join(dir, link)); err != nil {
			t.Skip("no links here:", err)
		}
	}
	defer func(was string) { videosDir = was }(videosDir)
	gin.SetMode(gin.TestMode)

	videosDir = ""
	without := gin.New()
	if err := mountVideos(without); err != nil || musicAsk(without, videodeck.ServedPath, nil).Code != http.StatusNotFound {
		t.Errorf("without --videos there is a folder, or %v", err)
	}
	videosDir = filepath.Join(top, "none")
	if err := mountVideos(gin.New()); err == nil {
		t.Error("a folder that is not there is served")
	}

	videosDir = dir
	r := gin.New()
	if err := mountVideos(r); err != nil {
		t.Fatal(err)
	}
	rec := musicAsk(r, videodeck.ServedPath, nil)
	var got videodeck.Listing
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || !slices.Equal(got.Videos, []string{"a b.mp4", "photo.JPG", "sub/ü.webm"}) || strings.Contains(rec.Body.String(), top) {
		t.Errorf("listed %s, %v", rec.Body, err)
	}
	rec = musicAsk(r, "/videos/a%20b.mp4", func(q *http.Request) { q.Header.Set("Range", "bytes=3-5") })
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "345" || rec.Header().Get("Content-Type") != "video/mp4" {
		t.Errorf("a part of it: %d %q %v", rec.Code, rec.Body, rec.Header())
	}
	if rec := musicAsk(r, "/videos/photo.JPG", nil); rec.Body.String() != held || rec.Header().Get("Content-Type") != "image/jpeg" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("a picture: %d %v", rec.Code, rec.Header())
	}
	for _, target := range []string{
		"/videos/notes.txt", "/videos/drawing.svg", "/videos/song.mp3", "/videos/.hidden.mp4", "/videos/sub", "/videos/out.mp4", "/videos/up/secret.mp4", "/videos/../secret.mp4",
		"/videos/%2e%2e/secret.mp4", "/videos/..%2fsecret.mp4", "/videos/sub/%2e%2e/%2e%2e/secret.mp4", "/videos//etc/passwd", "/videos/..%5csecret.mp4", "/videos/a%20b.mp4%00",
	} {
		if rec := musicAsk(r, target, nil); rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), held) {
			t.Errorf("%s gave %d %q", target, rec.Code, rec.Body)
		}
	}
	for name, change := range map[string]func(*http.Request){
		"another site's fetch":         func(q *http.Request) { q.Header.Set("Origin", "https://evil.example") },
		"another site's video element": func(q *http.Request) { q.Header.Set("Sec-Fetch-Site", "cross-site") },
		"a name turned to loopback":    func(q *http.Request) { q.Host = "evil.example:8080" },
		"another machine":              func(q *http.Request) { q.RemoteAddr = "192.168.1.9:40000" },
	} {
		for _, target := range []string{videodeck.ServedPath, "/videos/a%20b.mp4"} {
			if rec := musicAsk(r, target, change); rec.Code != http.StatusForbidden || rec.Body.Len() != 0 {
				t.Errorf("%s got %s: %d %q", name, target, rec.Code, rec.Body)
			}
		}
	}
	q := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	if q.Host, q.RemoteAddr = "127.0.0.1:8080", "192.168.1.9:40000"; videosOffered(q) {
		t.Error("another machine's page is told of the folder")
	}
	if q.RemoteAddr = "127.0.0.1:40000"; !videosOffered(q) {
		t.Error("this machine's page is not told of the folder")
	}
}
