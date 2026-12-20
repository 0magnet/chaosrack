//go:build !js

package subcmds

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	playerassets "github.com/0magnet/chaosrack/assets/sceneplayer"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/sceneplayer"
)

// sceneExportIndex is what the page's template is given.
type sceneExportIndex struct {
	Title  string
	Config sceneplayer.Config
}

// sceneExportPlayerMissing says how to get a binary that carries the
// player.
const sceneExportPlayerMissing = "this chaosrack binary carries no scene player: run `make sceneplayer` and build chaosrack again (go build .), or use a release binary, which carries one"

// sceneExportTinyMissing is what scene export --tinygo says in a binary
// built without the TinyGo build of the player.
const sceneExportTinyMissing = "this chaosrack binary carries no TinyGo scene player: run `make tinysceneplayer` (needs TinyGo) and build chaosrack again, use a release binary, or leave --tinygo off"

// sceneExportPlayerChosen is the player scene export writes, and with
// --bundle the build that holds the scene.
type sceneExportPlayerChosen struct {
	player, wasmExec []byte
	bundled          *sceneBundle
}

// sceneExportPlayer is the player f asks for: TinyGo's where this binary
// carries it, as it is smaller and faster, else Go's; Go's with --go,
// TinyGo's or nothing with --tinygo, or one built with the scene in it with
// --bundle.
func sceneExportPlayer(ctx context.Context, files []string, f sceneExportFlags) (sceneExportPlayerChosen, error) {
	tiny := sceneExportPlayerChosen{player: playerassets.TinyWasm, wasmExec: playerassets.TinyWasmExec}
	switch {
	case f.goPlayer && f.tinygo:
		return sceneExportPlayerChosen{}, errors.New("--go or --tinygo: the page has one player")
	case f.bundle != "" && f.tinygo:
		return sceneExportPlayerChosen{}, errors.New("--bundle builds the player with Go: leave --tinygo off, or export the scene's .wasm with --tinygo")
	case f.bundle != "":
		if len(files) > 0 {
			return sceneExportPlayerChosen{}, errors.New("--bundle plays the one scene it compiles in: give it no SCENE.wasm")
		}
		b, err := sceneBundleBuild(ctx, f.bundle)
		if err != nil {
			return sceneExportPlayerChosen{}, err
		}
		return sceneExportPlayerChosen{b.player, b.wasmExec, &b}, nil
	case len(files) == 0:
		return sceneExportPlayerChosen{}, errors.New("which scene? SCENE.wasm, or --bundle DIR with its source")
	case f.tinygo && !playerassets.TinyHas():
		return sceneExportPlayerChosen{}, errors.New(sceneExportTinyMissing)
	case f.tinygo || !f.goPlayer && playerassets.TinyHas():
		return tiny, nil
	case !playerassets.Has():
		return sceneExportPlayerChosen{}, errors.New(sceneExportPlayerMissing)
	}
	return sceneExportPlayerChosen{player: playerassets.Wasm, wasmExec: playerassets.WasmExec}, nil
}

// sceneExportWrite writes the page for files to f.out, or with f.bundle,
// for the scene whose source is there compiled into the player. A crossfade
// below 0 is the default.
func sceneExportWrite(files []string, f sceneExportFlags) error {
	if f.out == "" {
		return errors.New("where to? -o DIR")
	}
	ctx := context.Background()
	pl, err := sceneExportPlayer(ctx, files, f)
	if err != nil {
		return err
	}
	player, wasmExec, bundled := pl.player, pl.wasmExec, pl.bundled
	if bundled != nil {
		files = []string{bundled.name + ".wasm"}
	}
	several := len(files) > 1
	if !several && (f.each != 0 || f.crossfade >= 0 || f.transition != "") {
		return errors.New("--each, --crossfade and --transition time a playlist of several scenes")
	}
	cfg := sceneplayer.Config{Controls: f.controls}
	if several {
		if f.each < 0 {
			return errors.New("--each cannot be negative")
		}
		if f.each > 0 {
			cfg.Each = strconv.FormatFloat(f.each, 'f', -1, 64)
		}
		if f.crossfade >= 0 {
			cfg.Crossfade = strconv.FormatFloat(f.crossfade, 'f', -1, 64)
		}
		cfg.Transition = f.transition
		if _, err := cfg.Playlist(); err != nil {
			return err
		}
	}
	var titles []string
	wasms := make([][]byte, len(files))
	taken := make([]bool, len(f.controls))
	for i, file := range files {
		var wasm []byte
		var err error
		if bundled != nil {
			wasm = bundled.scene
		} else if wasm, err = os.ReadFile(file); err != nil { //nolint:gosec // the user's own scene
			return err
		}
		plan, err := sceneExportPlan(ctx, file, wasm)
		if err != nil {
			return err
		}
		if several {
			if _, err := scene.SetPlaySeconds(plan, filepath.Base(file), 0, f.each); err != nil && plan.Track == nil {
				return fmt.Errorf("%w (--each SECONDS)", err)
			}
		}
		for k, spec := range f.controls {
			name, _, err := scene.ControlParse(plan.Controls, spec)
			if err != nil {
				return fmt.Errorf("--%w", err)
			}
			if slices.ContainsFunc(plan.Controls, func(c scenekit.Control) bool { return c.Name == name }) {
				taken[k] = true
			}
		}
		title := plan.Title
		if title == "" {
			title = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
		}
		titles = append(titles, title)
		if bundled != nil {
			// Compiled into the player: the name is only the scene's.
			cfg.Scenes = append(cfg.Scenes, bundled.name)
			continue
		}
		wasms[i] = wasm
		cfg.Scenes = append(cfg.Scenes, sceneExportName(i, several))
	}
	for k, ok := range taken {
		if !ok {
			return fmt.Errorf("--control %s: no scene has it", f.controls[k])
		}
	}
	cfg.Title = strings.Join(titles, " · ")
	tmpl, err := template.New("index").Parse(playerassets.IndexTemplate)
	if err != nil {
		return err
	}
	var page bytes.Buffer
	if err := tmpl.Execute(&page, sceneExportIndex{Title: cfg.Title, Config: cfg}); err != nil {
		return err
	}
	if err := os.MkdirAll(f.out, 0o750); err != nil {
		return err
	}
	write := map[string][]byte{
		"index.html":   page.Bytes(),
		"player.wasm":  player,
		"wasm_exec.js": wasmExec,
	}
	for i, w := range wasms {
		if w != nil {
			write[cfg.Scenes[i]] = w
		}
	}
	for _, name := range slices.Sorted(func(yield func(string) bool) {
		for k := range write {
			if !yield(k) {
				return
			}
		}
	}) {
		if err := os.WriteFile(filepath.Join(f.out, name), write[name], 0o644); err != nil { //nolint:gosec // a page to serve, read by anyone
			return err
		}
	}
	outf("wrote %s: %s, to serve with any static file server\n", f.out, cfg.Title)
	return nil
}

// sceneExportName is the file scene i of the page is written to.
func sceneExportName(i int, several bool) string {
	if !several {
		return "scene.wasm"
	}
	return fmt.Sprintf("scene-%d.wasm", i+1)
}

// sceneExportPlan starts the scene in wasm, as render does, for its plan.
func sceneExportPlan(ctx context.Context, file string, wasm []byte) (scenekit.Plan, error) {
	mod, err := scene.Load(ctx, filepath.Base(file), wasm)
	if err != nil {
		return scenekit.Plan{}, err
	}
	defer mod.Close(ctx) //nolint:errcheck // nothing is written
	return mod.Init(ctx, scenekit.Setup{ABI: scenekit.ABI, Width: 1920, Height: 1080, SampleRate: renderSampleRate, Live: true})
}
