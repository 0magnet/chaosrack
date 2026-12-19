//go:build !js

package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSceneURLNamesAPlaylistOfSeveral(t *testing.T) {
	was := [4]any{sceneFiles, sceneEach, sceneCrossfade, sceneTransition}
	t.Cleanup(func() {
		sceneFiles, sceneEach, sceneCrossfade, sceneTransition = was[0].([]string), was[1].(float64), was[2].(float64), was[3].(string)
	})
	sceneFiles, sceneEach, sceneCrossfade, sceneTransition = []string{"a.wasm"}, 0, 2, ""
	if u := sceneURL(); u != "/?scene=/scene.wasm" {
		t.Errorf("one scene's link is %q", u)
	}
	sceneFiles, sceneEach, sceneCrossfade, sceneTransition = []string{"a.wasm", "b.wasm"}, 20, 3, "wipe:90"
	if u, want := sceneURL(), "/?scene=/scene/1.wasm,/scene/2.wasm&crossfade=3&each=20&transition=wipe%3A90"; u != want {
		t.Errorf("a playlist's link is %q, want %q", u, want)
	}
	sceneTransition = "spin"
	if err := sceneCheck(); err == nil {
		t.Error("a transition of no known kind was taken")
	}
}

func TestMountSceneServesEachOfAPlaylist(t *testing.T) {
	was := sceneFiles
	t.Cleanup(func() { sceneFiles = was })
	dir := t.TempDir()
	for _, n := range []string{"a", "b"} {
		if err := os.WriteFile(filepath.Join(dir, n+".wasm"), []byte(n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sceneFiles = []string{filepath.Join(dir, "a.wasm"), filepath.Join(dir, "b.wasm")}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mountScene(r)
	for path, want := range map[string]string{"/scene.wasm": "a", "/scene/1.wasm": "a", "/scene/2.wasm": "b", "/scene/3.wasm": "no such scene"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, http.NoBody))
		if w.Body.String() != want {
			t.Errorf("%s served %q, want %q", path, w.Body.String(), want)
		}
	}
}
