package sceneplayer

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The standalone scene player's boundary (docs/scenes.md "Standalone
// pages"): what the canvasonly js build of cmd/chaosrack-player may link
// and call. It is the canvas-only rack's (pkg/canvasrack's boundary_test.go)
// without the panel.

const playerCommand = "./cmd/chaosrack-player"

// playerDenied are packages that must not be linked: the DOM page's, the
// canvas-only rack's panel, which the player has none of, and the terminal
// models' shells and the shader scripts' JavaScript engine, which the
// sceneplayer tag leaves out (pkg/rackhost/terminal_sceneplayer.go).
var playerDenied = []string{
	"github.com/0magnet/chaosrack/pkg/dom",
	"github.com/0magnet/chaosrack/pkg/glctx",
	"github.com/0magnet/chaosrack/pkg/wtaudio",
	"github.com/0magnet/chaosrack/pkg/audioroute",
	"github.com/0magnet/chaosrack/pkg/wasmfetch",
	"github.com/0magnet/chaosrack/pkg/canvasrack",
	"github.com/0magnet/chaosrack/pkg/canvasweb",
	"github.com/0magnet/chaosrack/pkg/rackcanvas",
	"github.com/0magnet/chaosrack/pkg/controlsurface",
	"github.com/0magnet/chaosrack/pkg/panelatlas",
	"github.com/0magnet/desk",
	"github.com/0magnet/winbox-go",
	"github.com/0magnet/rack-go",
	"github.com/0magnet/websh/web",
	"github.com/0magnet/websh/shell",
	"github.com/0magnet/tuiwasm/demos",
	"mvdan.cc/sh/v3/interp",
	"github.com/dop251/goja",
}

// playerJSImporters are the packages outside the standard library allowed
// to import syscall/js in the player's build, and why. Only shrinks.
var playerJSImporters = map[string]string{
	// The binding: the canvas, WebGL 2, rAF, the config, fetch and the
	// functions the page calls.
	"github.com/0magnet/chaosrack/pkg/sceneplayerweb": "the browser binding",
	// The scene module in the browser's own WebAssembly (BrowserModule).
	"github.com/0magnet/chaosrack/pkg/scene": "scene.BrowserModule",
	// WebGL 2 calls only.
	"github.com/0magnet/chaosrack/pkg/linedraw":   "linedraw.WebGL",
	"github.com/0magnet/chaosrack/pkg/shaderdraw": "shaderdraw's WebGL 2, linked through rackhost, not called",
	// Linked through racktui; not called by the player.
	"github.com/gdamore/tcell/v3": "through racktui",
}

// playerBrowserNames are the browser APIs outside the player's subset: the
// document, the URL, Web Audio, the camera and microphone, and reading
// pixels back. None may be named in a chaosrack file of the build.
var playerBrowserNames = regexp.MustCompile(`"(document|window|location|hash|AudioContext|OfflineAudioContext|AudioWorkletNode|webkitAudioContext|getUserMedia|mediaDevices|readPixels|createElement|getElementById|querySelector|querySelectorAll|innerHTML|style)"`)

// playerPackage is one package of the build as go list gives it.
type playerPackage struct {
	path, dir string
	standard  bool
	imports   []string
	files     []string
}

// playerPackages lists the player's build's packages.
func playerPackages(t *testing.T) []playerPackage {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command")
	}
	cmd := exec.Command("go", "list", "-tags", "canvasonly,sceneplayer", "-deps",
		"-f", `{{.ImportPath}}|{{.Dir}}|{{.Standard}}|{{join .Imports ","}}|{{join .GoFiles ","}}`, playerCommand)
	cmd.Dir = filepath.Join("..", "..")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, stderr.String())
	}
	var pkgs []playerPackage
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		f := strings.Split(sc.Text(), "|")
		if len(f) != 5 {
			continue
		}
		p := playerPackage{path: f[0], dir: f[1], standard: f[2] == "true"}
		if f[3] != "" {
			p.imports = strings.Split(f[3], ",")
		}
		if f[4] != "" {
			p.files = strings.Split(f[4], ",")
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

func TestPlayerLinksNoPageAndNoPanel(t *testing.T) {
	for _, p := range playerPackages(t) {
		for _, d := range playerDenied {
			if p.path == d {
				t.Errorf("the scene player links %s", d)
			}
		}
	}
}

func TestPlayerCallsTheBrowserOnlyWhereAllowed(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range playerPackages(t) {
		if p.standard {
			continue
		}
		for _, imp := range p.imports {
			if imp != "syscall/js" {
				continue
			}
			seen[p.path] = true
			if _, ok := playerJSImporters[p.path]; !ok {
				t.Errorf("%s imports syscall/js in the scene player; only pkg/sceneplayerweb may call the browser", p.path)
			}
		}
	}
	var stale []string
	for path := range playerJSImporters {
		if !seen[path] {
			stale = append(stale, path)
		}
	}
	sort.Strings(stale)
	for _, path := range stale {
		t.Errorf("%s no longer imports syscall/js here: take it off playerJSImporters", path)
	}
}

func TestPlayerNamesNoOtherBrowserAPI(t *testing.T) {
	for _, p := range playerPackages(t) {
		if !strings.HasPrefix(p.path, "github.com/0magnet/chaosrack/") {
			continue
		}
		for _, name := range p.files {
			b, err := os.ReadFile(filepath.Join(p.dir, name)) //nolint:gosec // a file of this module, from go list
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(b, []byte(`"syscall/js"`)) {
				continue
			}
			for _, m := range playerBrowserNames.FindAll(b, -1) {
				t.Errorf("%s/%s names %s, outside the scene player's browser subset", p.path, name, m)
			}
		}
	}
}
