package canvasrack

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

// The canvas-only build's boundary (docs/canvas-only.md): what the
// canvasonly js build of cmd/chaosrack-canvas may link and call.

const canvasCommand = "./cmd/chaosrack-canvas"

// canvasDenied are packages of the DOM page that must not be linked at all.
var canvasDenied = []string{
	"github.com/0magnet/chaosrack/pkg/dom",
	"github.com/0magnet/chaosrack/pkg/glctx",
	"github.com/0magnet/chaosrack/pkg/wtaudio",
	"github.com/0magnet/chaosrack/pkg/audioroute",
	"github.com/0magnet/chaosrack/pkg/wasmfetch",
	"github.com/0magnet/desk",
	"github.com/0magnet/winbox-go",
	"github.com/0magnet/rack-go",
	"github.com/0magnet/websh/web",
}

// canvasJSImporters are the packages outside the standard library allowed to
// import syscall/js in the canvas-only build, and why. Only shrinks.
var canvasJSImporters = map[string]string{
	// The binding: the canvas, WebGL 2, input, rAF, localStorage and the
	// audio functions in and out.
	"github.com/0magnet/chaosrack/pkg/canvasweb": "the browser binding",
	// WebGL 2 calls only, behind interfaces a port gives its own.
	"github.com/0magnet/chaosrack/pkg/linedraw":   "linedraw.GL on WebGL 2",
	"github.com/0magnet/chaosrack/pkg/shaderdraw": "shaderdraw's WebGL 2, linked through rackhost, not called",
	// The Go runtime's turn to the browser: setTimeout.
	"github.com/0magnet/chaosrack/pkg/eventloop": "eventloop.Yield",
	// Linked through rackhost's terminal models and racktui, and
	// progterm's event types; none is called by the canvas page.
	"github.com/0magnet/bottle/proc":  "through websh",
	"github.com/0magnet/websh/shell":  "through racktui",
	"github.com/0magnet/websh/widget": "through websh/shell",
	"github.com/gdamore/tcell/v2":     "through tuiwasm demos",
	"github.com/gdamore/tcell/v3":     "through racktui and termanim",
	"github.com/0magnet/xterm-go":     "through progterm/glterm",
}

// canvasBrowserNames are the browser APIs outside the canvas-only subset: the
// document, the URL, Web Audio, the camera and microphone, and reading
// pixels back. None may be named in a chaosrack file of the build.
var canvasBrowserNames = regexp.MustCompile(`"(document|window|location|hash|AudioContext|AudioWorkletNode|webkitAudioContext|getUserMedia|mediaDevices|readPixels|createElement|getElementById|querySelector|querySelectorAll|innerHTML|style)"`)

// canvasPackage is one package of the build as go list gives it.
type canvasPackage struct {
	path, dir string
	standard  bool
	imports   []string
	files     []string
}

// canvasPackages lists the canvas-only build's packages.
func canvasPackages(t *testing.T) []canvasPackage {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command")
	}
	cmd := exec.Command("go", "list", "-tags", "canvasonly", "-deps",
		"-f", `{{.ImportPath}}|{{.Dir}}|{{.Standard}}|{{join .Imports ","}}|{{join .GoFiles ","}}`, canvasCommand)
	cmd.Dir = filepath.Join("..", "..")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, stderr.String())
	}
	var pkgs []canvasPackage
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		f := strings.Split(sc.Text(), "|")
		if len(f) != 5 {
			continue
		}
		p := canvasPackage{path: f[0], dir: f[1], standard: f[2] == "true"}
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

func TestCanvasOnlyLinksNoDOMPage(t *testing.T) {
	for _, p := range canvasPackages(t) {
		for _, d := range canvasDenied {
			if p.path == d {
				t.Errorf("the canvas-only build links %s, a package of the DOM page", d)
			}
		}
	}
}

func TestCanvasOnlyCallsTheBrowserOnlyWhereAllowed(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range canvasPackages(t) {
		if p.standard {
			continue
		}
		for _, imp := range p.imports {
			if imp != "syscall/js" {
				continue
			}
			seen[p.path] = true
			if _, ok := canvasJSImporters[p.path]; !ok {
				t.Errorf("%s imports syscall/js in the canvas-only build; only pkg/canvasweb may call the browser", p.path)
			}
		}
	}
	var stale []string
	for path := range canvasJSImporters {
		if !seen[path] {
			stale = append(stale, path)
		}
	}
	sort.Strings(stale)
	for _, path := range stale {
		t.Errorf("%s no longer imports syscall/js here: take it off canvasJSImporters", path)
	}
}

func TestCanvasOnlyNamesNoOtherBrowserAPI(t *testing.T) {
	for _, p := range canvasPackages(t) {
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
			for _, m := range canvasBrowserNames.FindAll(b, -1) {
				t.Errorf("%s/%s names %s, outside the canvas-only browser subset", p.path, name, m)
			}
		}
	}
}
