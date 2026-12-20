//go:build !js

package subcmds

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	playerassets "github.com/0magnet/chaosrack/assets/sceneplayer"
	"github.com/0magnet/chaosrack/pkg/sceneplayer"
)

// exportArgs runs scene export with args, as the command line would.
func exportArgs(t *testing.T, args ...string) error {
	t.Helper()
	cmd := newSceneExportCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	oldOut, oldErr := stdout, stderr
	stdout, stderr = &out, &out
	t.Cleanup(func() { stdout, stderr = oldOut, oldErr })
	cmd.SetArgs(args)
	return cmd.Execute()
}

// exportPlayerFake gives the binary Go's player for the test and no
// TinyGo one, whether or not it was built with them.
func exportPlayerFake(t *testing.T) {
	t.Helper()
	wasm, exec := playerassets.Wasm, playerassets.WasmExec
	tiny, tinyExec := playerassets.TinyWasm, playerassets.TinyWasmExec
	playerassets.Wasm, playerassets.WasmExec = []byte("\x00asm player"), []byte("// wasm_exec")
	playerassets.TinyWasm, playerassets.TinyWasmExec = nil, nil
	t.Cleanup(func() {
		playerassets.Wasm, playerassets.WasmExec = wasm, exec
		playerassets.TinyWasm, playerassets.TinyWasmExec = tiny, tinyExec
	})
}

var (
	exportScenesOnce sync.Once
	exportScenes     map[string]string
	errExportScenes  error
)

// exportScenesBuilt builds two scenes for the tests once: transitions,
// a loop with a control, and pkg/scene's track test, which is not a loop.
func exportScenesBuilt(t *testing.T) map[string]string {
	t.Helper()
	if testing.Short() {
		t.Skip("builds wasm scenes")
	}
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go to build the scenes with")
	}
	exportScenesOnce.Do(func() {
		dir, err := os.MkdirTemp("", "sceneexport")
		if err != nil {
			errExportScenes = err
			return
		}
		exportScenes = map[string]string{}
		for name, src := range map[string]string{"transitions": "../../scenes/transitions", "track": "../scene/testdata/track"} {
			out := filepath.Join(dir, name+".wasm")
			build := exec.Command(gobin, "build", "-buildmode=c-shared", "-o", out, ".") //nolint:gosec // the go on PATH building a test scene
			build.Dir = src
			build.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")
			if b, err := build.CombinedOutput(); err != nil {
				errExportScenes = &exec.Error{Name: name, Err: err}
				t.Logf("%s", b)
				return
			}
			exportScenes[name] = out
		}
	})
	if errExportScenes != nil {
		t.Fatal(errExportScenes)
	}
	return exportScenes
}

// exportConfig is the config a written page hands the player.
func exportConfig(t *testing.T, dir string) (string, sceneplayer.Config) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "index.html")) //nolint:gosec // the test's own output
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?s)<script id="config" type="application/json">(.*?)</script>`).FindSubmatch(b)
	if m == nil {
		t.Fatalf("no config in the page:\n%s", b)
	}
	var c sceneplayer.Config
	if err := json.Unmarshal(m[1], &c); err != nil {
		t.Fatalf("the config %s: %v", m[1], err)
	}
	return string(b), c
}

func TestSceneExportSaysHowToGetThePlayer(t *testing.T) {
	wasm, tiny := playerassets.Wasm, playerassets.TinyWasm
	playerassets.Wasm, playerassets.TinyWasm = nil, nil
	t.Cleanup(func() { playerassets.Wasm, playerassets.TinyWasm = wasm, tiny })
	err := exportArgs(t, "loop.wasm", "-o", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "make sceneplayer") {
		t.Errorf("no player: %v", err)
	}
}

func TestSceneExportWritesAPage(t *testing.T) {
	exportPlayerFake(t)
	scenes := exportScenesBuilt(t)
	out := filepath.Join(t.TempDir(), "page")
	if err := exportArgs(t, scenes["transitions"], "--control", "slow=1", "-o", out); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"index.html", "player.wasm", "wasm_exec.js", "scene.wasm"} {
		if fi, err := os.Stat(filepath.Join(out, f)); err != nil || fi.Size() == 0 {
			t.Errorf("%s: %v", f, err)
		}
	}
	page, c := exportConfig(t, out)
	if c.Title != "Transitions" || strings.Join(c.Scenes, ",") != "scene.wasm" || strings.Join(c.Controls, ",") != "slow=1" {
		t.Errorf("config %+v", c)
	}
	if !strings.Contains(page, "<title>Transitions</title>") || !strings.Contains(page, "<h1>Transitions</h1>") {
		t.Error("the page does not show the scene's title")
	}
	if c.Each != "" || c.Crossfade != "" || c.Transition != "" {
		t.Errorf("one scene with a playlist's timing: %+v", c)
	}
}

func TestSceneExportChoosesThePlayer(t *testing.T) {
	exportPlayerFake(t)
	if err := exportArgs(t, "loop.wasm", "--tinygo", "-o", t.TempDir()); err == nil || !strings.Contains(err.Error(), "make tinysceneplayer") {
		t.Errorf("--tinygo with no TinyGo player: %v", err)
	}
	if err := exportArgs(t, "loop.wasm", "--tinygo", "--go", "-o", t.TempDir()); err == nil || !strings.Contains(err.Error(), "one player") {
		t.Errorf("--tinygo and --go: %v", err)
	}
	scenes := exportScenesBuilt(t)
	written := func(args ...string) string {
		t.Helper()
		out := filepath.Join(t.TempDir(), "page")
		if err := exportArgs(t, append([]string{scenes["transitions"], "-o", out}, args...)...); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(out, "wasm_exec.js")) //nolint:gosec // the test's own output
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if got := written(); got != "// wasm_exec" {
		t.Errorf("no TinyGo player: wrote %q, want Go's", got)
	}
	playerassets.TinyWasm, playerassets.TinyWasmExec = []byte("\x00asm tiny"), []byte("// tinygo wasm_exec")
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, "// tinygo wasm_exec"},
		{[]string{"--tinygo"}, "// tinygo wasm_exec"},
		{[]string{"--go"}, "// wasm_exec"},
	} {
		if got := written(c.args...); got != c.want {
			t.Errorf("%q: wrote %q, want %q", c.args, got, c.want)
		}
	}
}

func TestSceneExportWritesAPlaylist(t *testing.T) {
	exportPlayerFake(t)
	scenes := exportScenesBuilt(t)
	out := t.TempDir()
	err := exportArgs(t, scenes["transitions"], scenes["track"], "--each", "20", "--crossfade", "3", "--transition", "fade:#ffaa00", "--control", "slow=1", "-o", out)
	if err != nil {
		t.Fatal(err)
	}
	_, c := exportConfig(t, out)
	if strings.Join(c.Scenes, ",") != "scene-1.wasm,scene-2.wasm" || c.Each != "20" || c.Crossfade != "3" || c.Transition != "fade:#ffaa00" {
		t.Errorf("config %+v", c)
	}
	if c.Title != "Transitions · track test" {
		t.Errorf("title %q", c.Title)
	}
	pl, err := c.Playlist()
	if err != nil || len(pl.URLs) != 2 || pl.Crossfade != 3 {
		t.Errorf("playlist %+v %v", pl, err)
	}
	// The crossfade's default is the player's own, not written.
	out = t.TempDir()
	if err := exportArgs(t, scenes["transitions"], scenes["track"], "-o", out); err != nil {
		t.Fatal(err)
	}
	if _, c := exportConfig(t, out); c.Crossfade != "" || c.Each != "" {
		t.Errorf("defaults written: %+v", c)
	}
}

func TestSceneExportRefuses(t *testing.T) {
	exportPlayerFake(t)
	scenes := exportScenesBuilt(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{scenes["transitions"]}, "-o DIR"},
		{[]string{scenes["transitions"], "--each", "10", "-o", t.TempDir()}, "several scenes"},
		{[]string{scenes["transitions"], "--control", "speed=2", "-o", t.TempDir()}, "no scene has it"},
		{[]string{scenes["transitions"], "--control", "slow", "-o", t.TempDir()}, "name=value"},
		{[]string{scenes["transitions"], scenes["track"], "--transition", "spin", "-o", t.TempDir()}, "spin"},
		{[]string{scenes["transitions"], scenes["track"], "--each", "-1", "-o", t.TempDir()}, "negative"},
		{[]string{filepath.Join(t.TempDir(), "none.wasm"), "-o", t.TempDir()}, "none.wasm"},
	} {
		err := exportArgs(t, c.args...)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v, want an error saying %q", c.args, err, c.want)
		}
	}
}

// --bundle compiles the scene's source into the player: one player.wasm
// and no scene beside it, with the scene's own title and controls.
func TestSceneExportBundlesTheSceneIntoThePlayer(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the player")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go to build the player with")
	}
	out := filepath.Join(t.TempDir(), "page")
	if err := exportArgs(t, "--bundle", "../../scenes/transitions", "--control", "slow=1", "-o", out); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"index.html", "player.wasm", "wasm_exec.js"} {
		if fi, err := os.Stat(filepath.Join(out, f)); err != nil || fi.Size() == 0 {
			t.Errorf("%s: %v", f, err)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "scene.wasm")); err == nil {
		t.Error("a bundled page carries a scene.wasm too")
	}
	b, err := os.ReadFile(filepath.Join(out, "player.wasm")) //nolint:gosec // the test's own output
	if err != nil || !bytes.HasPrefix(b, []byte("\x00asm")) {
		t.Errorf("player.wasm is not wasm: %v", err)
	}
	if _, c := exportConfig(t, out); c.Title != "Transitions" || strings.Join(c.Scenes, ",") != "transitions" || strings.Join(c.Controls, ",") != "slow=1" {
		t.Errorf("config %+v", c)
	}
}

func TestSceneExportBundleRefuses(t *testing.T) {
	noSource := t.TempDir()
	for _, c := range []struct {
		args []string
		path string
		want string
	}{
		{[]string{"--bundle", noSource, "-o", t.TempDir()}, os.Getenv("PATH"), "no Go source"},
		{[]string{"--bundle", "../../scenes/transitions", "-o", t.TempDir()}, "", "no go command"},
		{[]string{"--bundle", "../../scenes/transitions", "x.wasm", "-o", t.TempDir()}, os.Getenv("PATH"), "no SCENE.wasm"},
		{[]string{"-o", t.TempDir()}, os.Getenv("PATH"), "which scene"},
		{[]string{"--bundle", "../../scenes/transitions", "--tinygo", "-o", t.TempDir()}, os.Getenv("PATH"), "builds the player with Go"},
	} {
		t.Setenv("PATH", c.path)
		err := exportArgs(t, c.args...)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v, want an error saying %q", c.args, err, c.want)
		}
	}
}
