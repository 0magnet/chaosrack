package rackmcp

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/scenebuild"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// fakeScenes reads every scene as one plan and plays nothing.
type fakeScenes struct{ ran []string }

func (f *fakeScenes) Plan(_ context.Context, name string, _ []byte, models []string) (scenekit.Plan, []string, error) {
	var warn []string
	if models != nil && !slices.Contains(models, "lorenz") {
		warn = append(warn, "the rack has no model lorenz")
	}
	return scenekit.Plan{Title: "Scene " + name}, warn, nil
}
func (f *fakeScenes) Run(_ Rack, name string, _ []byte) error {
	f.ran = append(f.ran, name)
	return nil
}
func (f *fakeScenes) Stop() error { f.ran = append(f.ran, "stop"); return nil }

func scenesForTest(t *testing.T) *fakeScenes {
	t.Helper()
	oldDir, oldHost := ScenesDir, Scenes
	f := &fakeScenes{}
	ScenesDir, Scenes = t.TempDir(), f
	t.Cleanup(func() { ScenesDir, Scenes = oldDir, oldHost })
	return f
}

const sceneSource = `package main

import "github.com/0magnet/chaosrack/pkg/scenekit"

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

func setup(scenekit.Setup) scenekit.Plan { return scenekit.Plan{Title: "T", LoopSeconds: 2} }

func frame(in scenekit.In) scenekit.Out {
	return scenekit.Out{Layers: []scenekit.Layer{{Model: "lorenz"}}}
}

func main() {}
`

// A scene that does not parse is answered by line, and nothing is kept.
func TestSceneWriteSaysWhatIsWrongByLine(t *testing.T) {
	scenesForTest(t)
	cs, _ := connect(t)
	ans := structured(t, call(t, cs, "scene_write", map[string]any{"name": "bad", "source": strings.Replace(sceneSource, "func main() {}", "func main() {", 1)}))
	ps := ans["problems"].([]any)
	if ans["ok"] != false || len(ps) == 0 || num(ps[0].(map[string]any)["line"]) != 13 {
		t.Errorf("scene_write of a broken scene: %v", ans)
	}
	for _, name := range []string{"../up", "a/b", "Bad"} {
		if got := toolErr(t, cs, "scene_write", map[string]any{"name": name, "source": sceneSource}); !strings.Contains(got, "not a scene name") {
			t.Errorf("name %q: %q", name, got)
		}
	}
	if got := toolErr(t, cs, "scene_run", map[string]any{"name": "nothing"}); !strings.Contains(got, "no scene") {
		t.Errorf("running no scene: %q", got)
	}
}

// A scene built is kept, listed and run; on a page it is sent to the page.
func TestScenesAreWrittenListedAndRun(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a scene with the go toolchain")
	}
	if _, err := exec.LookPath("go"); err != nil || runtime.GOOS == "js" {
		t.Skip("no go toolchain to build a scene with")
	}
	f := scenesForTest(t)
	cs, _ := connect(t)
	ans := structured(t, call(t, cs, "scene_write", map[string]any{"name": "turn", "source": sceneSource}))
	if ans["ok"] != true || ans["title"] != "Scene turn" || num(ans["wasm_bytes"]) < 1000 {
		t.Fatalf("scene_write: %v", ans)
	}
	if _, err := os.Stat(filepath.Join(ScenesDir, "turn", scenebuild.WasmFile)); err != nil {
		t.Fatal(err)
	}
	ls := structured(t, call(t, cs, "scene_list", nil))["scenes"].([]any)
	if len(ls) != 1 || ls[0].(map[string]any)["name"] != "turn" || ls[0].(map[string]any)["source"] != true {
		t.Errorf("scene_list: %v", ls)
	}
	structured(t, call(t, cs, "scene_run", map[string]any{"name": "turn"}))
	structured(t, call(t, cs, "scene_stop", nil))
	if !slices.Equal(f.ran, []string{"turn", "stop"}) {
		t.Errorf("the host was asked %v", f.ran)
	}
	page := &playPage{}
	pcs := connectPage(t, page)
	structured(t, call(t, pcs, "scene_run", map[string]any{"name": "turn"}))
	structured(t, call(t, pcs, "scene_stop", nil))
	structured(t, call(t, pcs, "scene_set", map[string]any{"names": []string{"turn", "turn"}, "transition": "wipe:90"}))
	if got := toolErr(t, pcs, "scene_set", map[string]any{"names": []string{"turn"}, "transition": "spin"}); !strings.Contains(got, "spin") {
		t.Errorf("a set with no such transition: %q", got)
	}
	if got := toolErr(t, cs, "scene_set", map[string]any{"names": []string{"turn"}}); !strings.Contains(got, "page") {
		t.Errorf("a set on a native rack: %q", got)
	}
	if len(page.played) != 3 || page.played[0] != "scene turn \x00asm" || page.played[1] != "scenestop" || page.played[2] != "sceneset turn,turn wipe:90" {
		t.Errorf("the page was asked %q", page.played)
	}
}

// With nowhere to keep scenes, the tools name the flag every command that
// serves MCP has.
func TestScenesWithNoDirectoryNameTheFlag(t *testing.T) {
	was := ScenesDir
	t.Cleanup(func() { ScenesDir = was })
	ScenesDir = ""
	if _, err := sceneDir("orbit"); err == nil || !strings.Contains(err.Error(), "--scenes DIR") {
		t.Errorf("the error is %v", err)
	}
}
