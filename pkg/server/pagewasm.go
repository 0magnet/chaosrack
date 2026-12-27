//go:build !js

package server

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/0magnet/chaosrack/assets/canvaswasm"
	"github.com/0magnet/chaosrack/assets/gowasm"
	"github.com/0magnet/chaosrack/assets/metersworker"
	"github.com/0magnet/chaosrack/assets/tinywasm"
	"github.com/0magnet/chaosrack/pkg/wasmfetch"
	"github.com/0magnet/chaosrack/pkg/wasmfile"
)

// wasmFiles are --wasm's: wasm the user compiled, to serve in place of what
// this program holds or downloads.
var wasmFiles []string

// The programs --wasm takes, by the main package a file records.
const (
	programPage   = "github.com/0magnet/chaosrack"
	programMeters = programPage + "/cmd/wasmmeters"
	programCanvas = programPage + "/cmd/chaosrack-canvas"
	programHybrid = programPage + "/cmd/chaosrack-hybrid"
)

// wasmBuild is one wasm file with the wasm_exec.js that starts it and the
// stamp a page asks for it by.
type wasmBuild struct{ wasm, exec, stamp []byte }

func (b wasmBuild) present() bool { return len(b.wasm) > 0 && len(b.exec) > 0 }

// pageBuilds is the wasm one serve hands out.
type pageBuilds struct {
	page, tiny wasmBuild
	// meters is the analyzers' worker; its exec is the script that loads it.
	meters wasmBuild
	canvas wasmBuild
	hybrid wasmBuild
	// offline is set by --wasm: what is not here is not downloaded.
	offline bool
	// from says which page this is, in one line.
	from string
}

// pageBuildsLoad is what this serve hands out: the files given with --wasm,
// or this program's own builds and the published ones.
func pageBuildsLoad(files []string) (pageBuilds, error) {
	if len(files) > 0 {
		return pageBuildsOf(files, wasmfile.ToolchainsFind(), wasmfetch.Commit())
	}
	from, err := wasmfetch.Ensure(log.Printf)
	if err != nil {
		return pageBuilds{}, err
	}
	if w, err := wasmfile.Read(gowasm.Wasm); err == nil {
		from += " (" + w.String() + ")"
	}
	return pageBuilds{
		page:   wasmBuild{gowasm.Wasm, gowasm.WasmExec, gowasm.BuiltFrom},
		tiny:   wasmBuild{tinywasm.Wasm, tinywasm.WasmExec, tinywasm.BuiltFrom},
		meters: wasmBuild{wasm: metersworker.Wasm, exec: metersworker.WorkerJS},
		from:   from,
	}, nil
}

// pageBuildsOf is the builds in files, told apart by the program each records.
// here is the commit of this program, "" where it is not known.
func pageBuildsOf(files []string, t wasmfile.Toolchains, here string) (pageBuilds, error) {
	b := pageBuilds{offline: true, canvas: wasmBuild{wasm: canvaswasm.Wasm, exec: canvaswasm.WasmExec},
		hybrid: hybridOwn()}
	var pageGo, metersGo string
	var meters wasmfile.Build
	for _, name := range files {
		wasm, err := os.ReadFile(name) //nolint:gosec // the file the user named
		if err != nil {
			return b, fmt.Errorf("--wasm: %w", err)
		}
		w, err := wasmfile.Read(wasm)
		if err != nil {
			return b, fmt.Errorf("--wasm %s: %w", name, err)
		}
		if w.Program == programMeters {
			b.meters = wasmBuild{wasm: wasm, exec: metersworker.WorkerJS}
			meters, metersGo = w, w.Go
			continue
		}
		if w.Program != programPage && w.Program != programCanvas && w.Program != programHybrid {
			return b, fmt.Errorf("--wasm %s: it is the program %q, and serve takes %s, %s, %s and %s",
				name, w.Program, programPage, programMeters, programCanvas, programHybrid)
		}
		exec, execFrom, warning, err := w.Shim(t, gowasm.WasmExec)
		if err != nil {
			return b, fmt.Errorf("--wasm %s: %w", name, err)
		}
		if warning != "" {
			log.Printf("warning: --wasm %s: %s", name, warning)
		}
		if wasmfile.CommitsDiffer(w.Commit, here) {
			log.Printf("warning: --wasm %s is of commit %.12s and this program of %.12s, so the page may not match its server; install both again from the same version", name, w.Commit, here)
		}

		build := wasmBuild{wasm: wasm, exec: exec, stamp: wasmStamp(wasm)}
		if w.Program == programHybrid {
			b.hybrid = build
			continue
		}
		if w.Program == programCanvas {
			b.canvas = build
			continue
		}
		b.page, pageGo = build, w.Go
		b.from = fmt.Sprintf("%s (%s), wasm_exec.js from %s", pathShown(name), w, execFrom)
	}
	if !b.page.present() {
		if !gowasm.Has() {
			return b, fmt.Errorf("--wasm: none of the files is the page, and this program holds none: "+
				"give the one built from %s too", programPage)
		}
		b.page = wasmBuild{gowasm.Wasm, gowasm.WasmExec, gowasm.BuiltFrom}
		b.from = "built in"
		if w, err := wasmfile.Read(gowasm.Wasm); err == nil {
			b.from, pageGo = b.from+" ("+w.String()+")", w.Go
		}
	}
	// The worker starts with the page's wasm_exec.js (metersworker/worker.js).
	if m := meters.Missing(b.page.exec); len(m) > 0 {
		return b, fmt.Errorf("--wasm: %s was compiled with %s and the page with %s, whose wasm_exec.js lacks %s; compile both with one Go",
			programMeters, metersGo, pageGo, strings.Join(m, ", "))
	}
	return b, nil
}

// absent says what a --wasm serve is without, or "" for nothing.
func (b pageBuilds) absent() string {
	if !b.offline {
		return ""
	}
	out := []string{"the TinyGo build"}
	if !b.meters.present() {
		out = append(out, "the meters worker (the page runs its analyzers itself)")
	}
	if !b.canvas.present() {
		out = append(out, canvasURL)
	}
	if !b.hybrid.present() {
		out = append(out, hybridURL)
	}
	return strings.Join(out, ", ")
}

// pathShown is name in full, so the line says which file however it was given.
func pathShown(name string) string {
	if abs, err := filepath.Abs(name); err == nil {
		return abs
	}
	return name
}

// wasmStamp is what a page asks for the build wasm by, where nothing beside it
// says: its hash.
func wasmStamp(wasm []byte) []byte {
	sum := sha256.Sum256(wasm)
	return []byte(hex.EncodeToString(sum[:8]))
}
