//go:build !js

package subcmds

import (
	"context"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/scene"
)

// sceneFlags adds --scene.
func sceneFlags(renderCmd *cobra.Command) {
	renderCmd.Flags().StringVar(&renderScene, "scene", "", "draw a scene, a Go program compiled to wasm with pkg/scenekit, that directs one rack per layer (docs/scenes.md)")
}

// renderSceneFile draws the scene --scene names.
func renderSceneFile(cmd *cobra.Command) error {
	for _, f := range []string{"model", "set", "mod", "angle", "engine"} {
		if cmd.Flags().Changed(f) {
			return fmt.Errorf("--%s is the scene's to say, not a flag's, with --scene", f)
		}
	}
	wasm, err := os.ReadFile(renderScene)
	if err != nil {
		return err
	}
	var l, r []float32
	if renderAudioFile != "" || renderSignal != "" {
		if l, r, err = audioSignal(); err != nil {
			return err
		}
	}
	frames := rackLength(cmd, false, len(l))
	ctx := context.Background()
	mod, err := scene.Load(ctx, filepath.Base(renderScene), wasm)
	if err != nil {
		return err
	}
	defer mod.Close(ctx) //nolint:errcheck // the render's own error is the one reported
	p, err := scene.NewPlayer(ctx, mod, renderFPS, renderW, renderH, float64(frames)/float64(renderFPS))
	if err != nil {
		return err
	}
	if frames <= 0 {
		frames = p.LoopFrames()
		// A loop is drawn once unrecorded first, so its trails and afterglow
		// are as full where it starts as where it ends, and it has no seam.
		for range frames {
			n := p.Samples()
			if _, _, _, err := p.Frame(ctx, make([]float32, n), make([]float32, n)); err != nil {
				return err
			}
		}
	}
	if frames <= 0 {
		return errors.New("how long? the scene is not a loop: --duration SECONDS, --frames N or a signal to run the length of")
	}
	if renderAlpha && p.Plan().Background != "" && !strings.EqualFold(p.Plan().Background, "#000000") {
		return fmt.Errorf("--alpha keys out a black background, and the scene's is %s", p.Plan().Background)
	}
	return drawScene(ctx, p, frames, l, r)
}

// drawScene writes frames of the scene, fed l and r, to --out.
func drawScene(ctx context.Context, p *scene.Player, frames int, l, r []float32) error {
	ext := strings.ToLower(filepath.Ext(renderOut))
	w, h := renderW, renderH
	var v *videoOut
	if isVideo(renderOut) {
		var err error
		if v, err = startVideo(renderOut, w, h, renderFPS, "rgb24"); err != nil {
			return err
		}
	}
	fail := func(err error) error {
		if v != nil {
			v.abort()
		}
		return err
	}
	var gifFrames []*image.RGBA
	var last []byte
	at := 0
	for i := range frames {
		n := p.Samples()
		px, sl, sr, err := p.Frame(ctx, clip(l, at, n), clip(r, at, n))
		if err != nil {
			return fail(err)
		}
		at += n
		switch {
		case v != nil:
			if err := v.frame(px); err != nil {
				return fail(err)
			}
			if err := v.sound(sl, sr); err != nil {
				return fail(err)
			}
		case ext == ".gif":
			gifFrames = append(gifFrames, rgbaOf(px, w, h))
		}
		last = px
		progress(i+1, frames)
	}
	switch {
	case v != nil:
		return v.finish(renderFPS)
	case ext == ".gif":
		return writeGIFFrames(renderOut, gifFrames)
	}
	return writePNG(renderOut, rgbaOf(last, w, h))
}
