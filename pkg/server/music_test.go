//go:build !js

package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/songdeck"
)

const musicTestSong = "0123456789"

// musicServed is a server of a folder with two songs, a text and links out of
// it, and the path of the folder.
func musicServed(t *testing.T) (r *gin.Engine, dir string) {
	t.Helper()
	top := t.TempDir()
	dir = filepath.Join(top, "music")
	for _, name := range []string{"music/a b#1.mp3", "music/sub/ü.flac", "music/notes.txt", "secret.mp3"} {
		file := filepath.Join(top, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(musicTestSong), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for link, to := range map[string]string{"out.mp3": "../secret.mp3", "up": ".."} {
		if err := os.Symlink(to, filepath.Join(dir, link)); err != nil {
			t.Skip("no links here:", err)
		}
	}
	was := musicDirs
	t.Cleanup(func() { musicDirs = was })
	musicDirs = []string{dir}
	gin.SetMode(gin.TestMode)
	r = gin.New()
	if err := mountMusic(r, io.Discard); err != nil {
		t.Fatal(err)
	}
	return r, dir
}

// musicAsk is the answer to a request for target from this machine's own page,
// with headers over it.
func musicAsk(r *gin.Engine, target string, change func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, http.NoBody)
	req.Host, req.RemoteAddr = "127.0.0.1:8080", "127.0.0.1:40000"
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	if change != nil {
		change(req)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestTheMusicFolderIsListedWithoutItsPlace(t *testing.T) {
	r, dir := musicServed(t)
	rec := musicAsk(r, songdeck.ServedPath, nil)
	var got songdeck.Listing
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("%d %v", rec.Code, err)
	}
	if want := []string{"a b#1.mp3", "sub/ü.flac"}; strings.Join(got.Songs, "|") != strings.Join(want, "|") {
		t.Errorf("listed %q, want %q", got.Songs, want)
	}
	if strings.Contains(rec.Body.String(), filepath.Dir(dir)) || strings.Contains(rec.Body.String(), "notes") {
		t.Errorf("the list says more than the songs: %s", rec.Body)
	}
}

func TestASongIsServedWholeAndInPart(t *testing.T) {
	r, _ := musicServed(t)
	rec := musicAsk(r, "/music/a%20b%231.mp3", nil)
	if rec.Code != http.StatusOK || rec.Body.String() != musicTestSong || rec.Header().Get("Content-Type") != "audio/mpeg" || rec.Header().Get("Accept-Ranges") != "bytes" {
		t.Errorf("%d %q %v", rec.Code, rec.Body, rec.Header())
	}
	rec = musicAsk(r, "/music/sub/%C3%BC.flac", func(q *http.Request) { q.Header.Set("Range", "bytes=3-5") })
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "345" || rec.Header().Get("Content-Range") != "bytes 3-5/10" {
		t.Errorf("a part of it: %d %q %v", rec.Code, rec.Body, rec.Header())
	}
}

func TestNothingButTheSongsIsServed(t *testing.T) {
	r, _ := musicServed(t)
	for _, target := range []string{
		"/music/notes.txt", "/music/sub", "/music/sub/", "/music/out.mp3", "/music/up/secret.mp3", "/music/up/music/a%20b%231.mp3",
		"/music/../secret.mp3", "/music/%2e%2e/secret.mp3", "/music/..%2fsecret.mp3", "/music/sub/%2e%2e/%2e%2e/secret.mp3",
		"/music//etc/passwd", "/music/%2fetc%2fpasswd", "/music/..%5csecret.mp3", "/music/a%20b%231.mp3%00",
	} {
		if rec := musicAsk(r, target, nil); rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), musicTestSong) {
			t.Errorf("%s gave %d %q", target, rec.Code, rec.Body)
		}
	}
}

func TestTheMusicIsThisMachinesPagesAlone(t *testing.T) {
	r, _ := musicServed(t)
	for name, change := range map[string]func(*http.Request){
		"another site's fetch":         func(q *http.Request) { q.Header.Set("Origin", "https://evil.example") },
		"another site's audio element": func(q *http.Request) { q.Header.Set("Sec-Fetch-Site", "cross-site") },
		"another port's page":          func(q *http.Request) { q.Header.Set("Sec-Fetch-Site", "same-site") },
		"a name turned to loopback":    func(q *http.Request) { q.Host = "evil.example:8080" },
		"another machine":              func(q *http.Request) { q.RemoteAddr = "192.168.1.9:40000" },
		"another machine, lying": func(q *http.Request) {
			q.RemoteAddr = "192.168.1.9:40000"
			q.Header.Set("Origin", "http://127.0.0.1:8080")
		},
	} {
		for _, target := range []string{songdeck.ServedPath, "/music/a%20b%231.mp3"} {
			if rec := musicAsk(r, target, change); rec.Code != http.StatusForbidden || rec.Body.Len() != 0 {
				t.Errorf("%s got %s: %d %q", name, target, rec.Code, rec.Body)
			}
		}
	}
	for name, change := range map[string]func(*http.Request){
		"an old browser": func(q *http.Request) { q.Header.Del("Sec-Fetch-Site") },
		"localhost":      func(q *http.Request) { q.Host = "localhost:8080" },
	} {
		if rec := musicAsk(r, songdeck.ServedPath, change); rec.Code != http.StatusOK {
			t.Errorf("%s got %d", name, rec.Code)
		}
	}
}

func TestWithoutMusicThereIsNoFolder(t *testing.T) {
	defer func(was []string) { musicDirs = was }(musicDirs)
	musicDirs = []string{""}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if err := mountMusic(r, io.Discard); err != nil {
		t.Fatal(err)
	}
	if rec := musicAsk(r, songdeck.ServedPath, nil); rec.Code != http.StatusNotFound {
		t.Errorf("%s answers %d", songdeck.ServedPath, rec.Code)
	}
	q := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	q.Host, q.RemoteAddr = "127.0.0.1:8080", "127.0.0.1:40000"
	if musicOffered(q) {
		t.Error("the page is told of a folder")
	}
}

// A drive not plugged in does not keep the server from starting, and its songs
// are there on the next visit once it is.
func TestAMusicFolderMayComeLater(t *testing.T) {
	defer func(was []string) { musicDirs = was }(musicDirs)
	top := t.TempDir()
	put := func(dir string) {
		if err := os.MkdirAll(filepath.Join(top, dir), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(top, dir, "a.mp3"), []byte(dir), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put("here")
	musicDirs = []string{filepath.Join(top, "drive"), filepath.Join(top, "here")}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	var warned strings.Builder
	if err := mountMusic(r, &warned); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(warned.String(), filepath.Join(top, "drive")) || strings.Contains(warned.String(), filepath.Join(top, "here")) || strings.Count(warned.String(), "\n") != 1 {
		t.Errorf("it warned %q", &warned)
	}
	for _, in := range []bool{false, true, false, true} {
		want, code := `{"songs":["here/a.mp3"]}`, http.StatusNotFound
		if in {
			put("drive")
			want, code = `{"songs":["drive/a.mp3","here/a.mp3"]}`, http.StatusOK
		} else if err := os.RemoveAll(filepath.Join(top, "drive")); err != nil {
			t.Fatal(err)
		}
		if rec := musicAsk(r, songdeck.ServedPath, nil); rec.Code != http.StatusOK || rec.Body.String() != want {
			t.Errorf("with the drive in %v: %d %s", in, rec.Code, rec.Body)
		}
		if rec := musicAsk(r, "/music/drive/a.mp3", nil); rec.Code != code {
			t.Errorf("with the drive in %v its song gives %d", in, rec.Code)
		}
	}
	if rec := musicAsk(r, "/music/here/a.mp3", nil); rec.Body.String() != "here" {
		t.Errorf("a song of the other folder is %q", rec.Body)
	}
	for _, target := range []string{"/music/a.mp3", "/music/here/../drive/../a.mp3", "/music/here", "/music/other/a.mp3"} {
		if rec := musicAsk(r, target, nil); rec.Code != http.StatusNotFound {
			t.Errorf("%s gives %d", target, rec.Code)
		}
	}
}

// The native rack starts too, with the songs that are there.
func TestARackStartsWithoutAMusicFolder(t *testing.T) {
	was := rackMusic
	t.Cleanup(func() { rackMusic = was })
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.wav"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, dirs := range [][]string{{filepath.Join(dir, "none")}, {filepath.Join(dir, "none"), dir}} {
		if err := rackMusic.Replace(dirs); err != nil {
			t.Fatal(err)
		}
		_, stop, err := rackStart()
		if err != nil {
			t.Fatalf("%q: %v", dirs, err)
		}
		stop()
	}
}
