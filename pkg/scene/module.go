//go:build !js

package scene

import (
	"bytes"
	"context"
	"encoding/binary"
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
	audio  api.Function
	asset  api.Function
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
	m.audio = m.mod.ExportedFunction("scene_audio")
	m.asset = m.mod.ExportedFunction("scene_asset")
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
	if err := m.call(ctx, m.start, "scene_init", setup, &p); err != nil {
		return p, err
	}
	if p.ABI > scenekit.ABI {
		return p, fmt.Errorf("scene %s is built for scene ABI %d, and this chaosrack knows up to %d: update chaosrack", m.source, p.ABI, scenekit.ABI)
	}
	return p, nil
}

// Frame is the scene's answer for one frame.
func (m *Module) Frame(ctx context.Context, in scenekit.In) (scenekit.Out, error) {
	var out scenekit.Out
	err := m.call(ctx, m.frame, "scene_frame", in, &out)
	return out, err
}

// Audio is n samples of the scene's own sound from sample at.
func (m *Module) Audio(ctx context.Context, at int64, n int) (l, r []float32, err error) {
	l, r = make([]float32, n), make([]float32, n)
	if m.audio == nil || n == 0 {
		return l, r, nil
	}
	ctx, cancel := context.WithTimeout(ctx, CallTimeout)
	defer cancel()
	b, err := m.answer(ctx, m.audio, "scene_audio", uint64(at), uint64(n)) //nolint:gosec // the guest takes at as the i64 it is
	if err != nil || b == nil {
		return l, r, err
	}
	if len(b) != n*8 {
		return nil, nil, fmt.Errorf("scene %s: scene_audio gave %d bytes for %d samples", m.source, len(b), n)
	}
	for i := range n {
		l[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*8:]))
		r[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*8+4:]))
	}
	return l, r, nil
}

// Asset is the file the scene carries by name.
func (m *Module) Asset(ctx context.Context, name string) ([]byte, error) {
	if m.asset == nil {
		return nil, fmt.Errorf("scene %s carries no assets", m.source)
	}
	ctx, cancel := context.WithTimeout(ctx, CallTimeout)
	defer cancel()
	ptr, err := m.write(ctx, []byte(name))
	if err != nil {
		return nil, err
	}
	b, err := m.answer(ctx, m.asset, "scene_asset", uint64(ptr), uint64(len(name)))
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, fmt.Errorf("scene %s carries no asset %q", m.source, name)
	}
	return bytes.Clone(b), nil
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
	ptr, err := m.write(ctx, b)
	if err != nil {
		return err
	}
	ans, err := m.answer(ctx, fn, name, uint64(ptr), uint64(len(b)))
	if err != nil {
		return err
	}
	if ans == nil {
		return fmt.Errorf("scene %s: %s could not read what it was given", m.source, name)
	}
	if err := json.Unmarshal(ans, out); err != nil {
		return fmt.Errorf("scene %s: %s answered %w", m.source, name, err)
	}
	return nil
}

// write puts b in the module's memory, where alloc makes room.
func (m *Module) write(ctx context.Context, b []byte) (uint32, error) {
	r, err := m.alloc.Call(ctx, uint64(len(b)))
	if err != nil {
		return 0, fmt.Errorf("scene %s: alloc: %w", m.source, err)
	}
	ptr, ok := wasmPointer(r[0])
	if !ok || !m.mod.Memory().Write(ptr, b) {
		return 0, fmt.Errorf("scene %s: alloc gave %#x, outside its memory", m.source, r[0])
	}
	return ptr, nil
}

// answer calls fn and reads the bytes its packed ptr | len<<32 points at:
// nil for an answer of 0. They are the module's memory, good until the
// next call.
func (m *Module) answer(ctx context.Context, fn api.Function, name string, args ...uint64) ([]byte, error) {
	r, err := fn.Call(ctx, args...)
	if err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("scene %s: %s ran longer than %v", m.source, name, CallTimeout)
		}
		return nil, fmt.Errorf("scene %s: %s: %w", m.source, name, err)
	}
	if r[0] == 0 {
		return nil, nil
	}
	at, size := r[0]&math.MaxUint32, r[0]>>32
	ans, ok := m.mod.Memory().Read(uint32(at), uint32(size)) //nolint:gosec // each half of the packed answer is 32 bits wide
	if !ok {
		return nil, fmt.Errorf("scene %s: %s answered outside its memory", m.source, name)
	}
	return ans, nil
}

// wasmPointer is an exported function's result as the 32-bit address it is.
func wasmPointer(v uint64) (uint32, bool) {
	if v > math.MaxUint32 {
		return 0, false
	}
	return uint32(v), true
}

// Source names the scene in errors.
func (m *Module) Source() string { return m.source }
