//go:build !js

package server

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/rackmcp"
	"github.com/0magnet/chaosrack/pkg/rackmodel"

	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// rackScenes is --scenes, where scene_write keeps scenes: the scenes
// directory inside --recordings unless given.
var rackScenes string

// The scenes run for the MCP tools.
const (
	sceneRate     = 48000
	sceneFPS      = 30
	scenePlayFor  = sceneFPS // frames a written scene is played for, to check what it names
	sceneLiveEach = time.Second / sceneFPS
)

// scenesStart gives the MCP tools a scene host and a place to keep scenes.
func scenesStart() error {
	rackmcp.Scenes = &sceneHosting{}
	dir := rackScenes
	if dir == "" && rackRecordings != "" {
		dir = filepath.Join(rackRecordings, "scenes")
	}
	if dir == "" {
		return nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("--scenes: %w", err)
	}
	if err := os.MkdirAll(abs, 0o755); err != nil { //nolint:gosec // the user's scenes
		return fmt.Errorf("--scenes: %w", err)
	}
	rackmcp.ScenesDir = abs
	if rackRecordings != "" {
		if rec, err := filepath.Abs(rackRecordings); err == nil {
			rackmcp.CapturesDir = rec
		}
	}
	return nil
}

// sceneHosting runs scenes under wazero: to read a written one, and to play
// one on a native rack.
type sceneHosting struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
}

// silentTrack stands in for a scene's recording when only its plan is read.
func silentTrack([]byte) (l, r []float32, err error) { return nil, nil, nil }

// Plan starts the scene and answers its plan; with models given it plays
// scenePlayFor frames and says what they name that the rack lacks.
func (h *sceneHosting) Plan(ctx context.Context, name string, wasm []byte, models []string) (scenekit.Plan, []string, error) {
	mod, err := scene.Load(ctx, name, wasm)
	if err != nil {
		return scenekit.Plan{}, nil, err
	}
	defer mod.Close(ctx) //nolint:errcheck // read and done
	c, err := scene.NewConductor(ctx, mod, scene.Options{FPS: sceneFPS, Width: 640, Height: 360, DecodeTrack: silentTrack}, sceneRate, models)
	if err != nil {
		return scenekit.Plan{}, nil, err
	}
	if models == nil {
		return c.Plan(), nil, nil
	}
	cat, err := rackcatalog.Load()
	if err != nil {
		return c.Plan(), nil, err
	}
	ids := map[string]bool{}
	for _, ctl := range cat.Controls {
		ids[ctl.ID] = true
	}
	warned := map[string]bool{}
	for range scenePlayFor {
		m, err := c.Step(ctx, nil, nil, sceneRate/sceneFPS)
		if err != nil {
			return c.Plan(), nil, err
		}
		for _, ly := range m.Out.Layers {
			if ly.Model != "" && !slices.Contains(models, ly.Model) {
				warned["the rack has no model "+ly.Model] = true
			}
			for id, v := range ly.Set {
				if !ids[id] {
					warned["the rack has no control "+id] = true
				}
				if _, err := scene.ControlValue(v); err != nil {
					warned[id+": "+err.Error()] = true
				}
			}
		}
	}
	var out []string
	for w := range warned {
		out = append(out, w)
	}
	sort.Strings(out)
	return c.Plan(), out, nil
}

// Run plays the scene on r, in place of any playing: each frame, its most
// visible layer's model and controls are set on the rack where they
// changed.
func (h *sceneHosting) Run(r rackmcp.Rack, name string, wasm []byte) error {
	if err := h.Stop(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	mod, err := scene.Load(ctx, name, wasm)
	if err != nil {
		cancel()
		return err
	}
	c, err := scene.NewConductor(ctx, mod, scene.Options{Width: 640, Height: 360, Live: true, DecodeTrack: silentTrack}, sceneRate, nil)
	if err != nil {
		cancel()
		_ = mod.Close(ctx) //nolint:errcheck // it did not start
		return err
	}
	done := make(chan struct{})
	h.mu.Lock()
	h.cancel, h.done = cancel, done
	h.mu.Unlock()
	go func() {
		defer close(done)
		defer mod.Close(context.WithoutCancel(ctx)) //nolint:errcheck // stopped
		t := time.NewTicker(sceneLiveEach)
		defer t.Stop()
		set := map[string]string{}
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
			m, err := c.Step(ctx, nil, nil, sceneRate/sceneFPS)
			if err != nil {
				return
			}
			if i := scene.ShownLayer(m.Out.Layers); i >= 0 {
				sceneLayerSet(r, m.Out.Layers[i], set)
			}
		}
	}()
	return nil
}

// sceneLayerSet sets layer ly's model and controls on r where they differ
// from set, what was set before.
func sceneLayerSet(r rackmcp.Rack, ly scenekit.Layer, set map[string]string) {
	if ly.Model != "" && ly.Model != set[" model"] {
		if _, on := attractor.ModelNow(set[" model"]); on != "" {
			_ = r.Set(on, "0") //nolint:errcheck // as below
		}
		if ctls, err := r.Controls(); err == nil {
			if sets, err := rackmodel.Choice(ctls, r.ModelControl(), ly.Model); err == nil {
				for _, s := range sets {
					_ = r.Set(s.ID, s.Value) //nolint:errcheck // a scene's frame is not stopped by one control
				}
			}
		}
		set[" model"] = ly.Model
	}
	for id, v := range ly.Set {
		s, err := scene.ControlValue(v)
		if err != nil || set[id] == s || controlspec.HandOnly(id) {
			continue
		}
		if r.Set(controlspec.SceneID(id), s) == nil {
			set[id] = s
		}
	}
}

// Stop stops the scene playing, if one is.
func (h *sceneHosting) Stop() error {
	h.mu.Lock()
	cancel, done := h.cancel, h.done
	h.cancel, h.done = nil, nil
	h.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
	return nil
}
