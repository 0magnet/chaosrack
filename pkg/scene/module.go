//go:build !js

// Package scene runs a chaosrack scene, a wasm module written with
// pkg/scenekit, and draws its layers with the rack off the clock.
package scene

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// CallTimeout is how long one call into a scene may run before it is
// stopped, so a scene stuck in a loop ends the render with an error.
var CallTimeout = 10 * time.Second

// Module is a scene loaded and started.
type Module struct {
	rt     wazero.Runtime
	mod    api.Module
	alloc  api.Function
	start  api.Function
	frame  api.Function
	source string
}

// Load compiles and starts the scene in wasm, a WASI reactor, named source
// in errors. What the scene prints goes to this process's stderr.
func Load(ctx context.Context, source string, wasm []byte) (*Module, error) {
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithCloseOnContextDone(true))
	m := &Module{rt: rt, source: source}
	fail := func(err error) (*Module, error) {
		_ = rt.Close(ctx) //nolint:errcheck // the error being returned is the one that matters
		return nil, fmt.Errorf("scene %s: %w", source, err)
	}
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		return fail(err)
	}
	compiled, err := rt.CompileModule(ctx, wasm)
	if err != nil {
		return fail(err)
	}
	// A reactor: no _start, which would run main and exit, but _initialize,
	// which runs the package initializers, scenekit.Use among them.
	cfg := wazero.NewModuleConfig().WithName("scene").WithStartFunctions().
		WithStdout(os.Stderr).WithStderr(os.Stderr).
		WithSysWalltime().WithSysNanotime()
	if m.mod, err = rt.InstantiateModule(ctx, compiled, cfg); err != nil {
		return fail(err)
	}
	if f := m.mod.ExportedFunction("_initialize"); f != nil {
		if _, err := f.Call(ctx); err != nil {
			return fail(fmt.Errorf("_initialize: %w", err))
		}
	}
	m.alloc = m.mod.ExportedFunction("alloc")
	m.start = m.mod.ExportedFunction("scene_init")
	m.frame = m.mod.ExportedFunction("scene_frame")
	if m.alloc == nil || m.frame == nil {
		return fail(errors.New("exports no alloc or scene_frame: is it built with pkg/scenekit, as -buildmode=c-shared?"))
	}
	return m, nil
}

// Close stops the module.
func (m *Module) Close(ctx context.Context) error { return m.rt.Close(ctx) }

// Init is the scene's plan for setup. A scene with no scene_init plans
// nothing.
func (m *Module) Init(ctx context.Context, setup scenekit.Setup) (scenekit.Plan, error) {
	var p scenekit.Plan
	if m.start == nil {
		return p, nil
	}
	err := m.call(ctx, m.start, "scene_init", setup, &p)
	return p, err
}

// Frame is the scene's answer for one frame.
func (m *Module) Frame(ctx context.Context, in scenekit.In) (scenekit.Out, error) {
	var out scenekit.Out
	err := m.call(ctx, m.frame, "scene_frame", in, &out)
	return out, err
}

// call writes in as JSON into the module, calls fn with it and reads its
// JSON answer into out.
func (m *Module) call(ctx context.Context, fn api.Function, name string, in, out any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, CallTimeout)
	defer cancel()
	r, err := m.alloc.Call(ctx, uint64(len(b)))
	if err != nil {
		return fmt.Errorf("scene %s: alloc: %w", m.source, err)
	}
	ptr, ok := wasmPointer(r[0])
	if !ok || !m.mod.Memory().Write(ptr, b) {
		return fmt.Errorf("scene %s: alloc gave %#x, outside its memory", m.source, r[0])
	}
	r, err = fn.Call(ctx, uint64(ptr), uint64(len(b)))
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("scene %s: %s ran longer than %v", m.source, name, CallTimeout)
		}
		return fmt.Errorf("scene %s: %s: %w", m.source, name, err)
	}
	at, size := r[0]&math.MaxUint32, r[0]>>32
	if r[0] == 0 {
		return fmt.Errorf("scene %s: %s could not read what it was given", m.source, name)
	}
	ans, ok := m.mod.Memory().Read(uint32(at), uint32(size)) //nolint:gosec // each half of the packed answer is 32 bits wide
	if !ok {
		return fmt.Errorf("scene %s: %s answered outside its memory", m.source, name)
	}
	if err := json.Unmarshal(ans, out); err != nil {
		return fmt.Errorf("scene %s: %s answered %w", m.source, name, err)
	}
	return nil
}

// wasmPointer is an exported function's result as the 32-bit address it is.
func wasmPointer(v uint64) (uint32, bool) {
	if v > math.MaxUint32 {
		return 0, false
	}
	return uint32(v), true
}
