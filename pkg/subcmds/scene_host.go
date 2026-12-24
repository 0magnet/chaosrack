//go:build !js

package subcmds

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// renderControls are --control's name=value pairs.
var renderControls []string

// renderCrossfade and renderEach are --crossfade and --each, for a set of
// scenes, in seconds.
var renderCrossfade, renderEach float64

// renderTransition is --transition: how a set's scenes give way to each
// other, as scene.TransitionParse reads it.
var renderTransition string

// renderKeys is --keys: a sheet of keys for the scene's controls.
var renderKeys string

// sceneFlags adds --scene, --control, --crossfade, --each, --transition
// and --keys.
func sceneFlags(renderCmd *cobra.Command) {
	renderCmd.Flags().StringArrayVar(&renderScenes, "scene", nil, "draw a scene, a Go program compiled to wasm with pkg/scenekit, that directs one rack per layer (docs/scenes.md); several play one after another, each fading into the next")
	renderCmd.Flags().StringArrayVar(&renderControls, "control", nil, "with --scene, turn one of the scene's controls, as name=value: a number, or a choice's name (repeatable; chaosrack scene info lists them). In a set, every scene with the control takes it")
	renderCmd.Flags().Float64Var(&renderCrossfade, "crossfade", 2, "with several --scene, the seconds each fades into the next over")
	renderCmd.Flags().Float64Var(&renderEach, "each", 0, "with several --scene, the seconds each plays, fades included (default: its loop, its own length, or its track)")
	renderCmd.Flags().StringVar(&renderTransition, "transition", "dissolve", "with several --scene, how each gives way to the next over --crossfade: dissolve, fade (fade:#rrggbb for a color other than black), zoom (zoom:GROWTH), wipe (wipe:DEGREES, 0 from the left), mask (mask:SHAPE or mask:SHAPE:COUNT, as mask:hex:12), pixelate, ripple, glitch, slitscan, or cut (docs/scenes.md)")
	renderCmd.Flags().StringVar(&renderKeys, "keys", "", "with --scene, move the scene's controls by the keys in this sheet, JSON as the page's key editor saves it (docs/scenes.md), in place of any the scene carries")
}

// loadScene reads and starts the scene in file.
func loadScene(ctx context.Context, file string) (*scene.Module, error) {
	wasm, err := os.ReadFile(file) //nolint:gosec // the user's own scene
	if err != nil {
		return nil, err
	}
	return scene.Load(ctx, filepath.Base(file), wasm)
}

// decodeTrack decodes a scene's track through ffmpeg.
func decodeTrack(b []byte) (l, r []float32, err error) {
	return ffmpegDecode("the track", bytes.NewReader(b), 0, 0)
}

// renderSceneFile draws the scene --scene names.
func renderSceneFile(cmd *cobra.Command) error {
	for _, f := range []string{"model", "mod", "angle", "engine"} {
		if cmd.Flags().Changed(f) {
			return fmt.Errorf("--%s is the scene's to say, not a flag's, with --scene", f)
		}
	}
	// As for the rack, a video of what is playing is drawn as it records.
	live := cmd.Flags().Changed("audio") && renderAudioFile == "" && renderSignal == ""
	if live && !isVideo(renderOut) && renderVideoOut == "" {
		return errors.New("--scene records what is playing only into a video: -o a .mp4, .webm, .mkv or .mov, or --video-out")
	}
	var l, r []float32
	var err error
	if renderAudioFile != "" || renderSignal != "" {
		if l, r, err = audioSignal(); err != nil {
			return err
		}
	}
	frames := rackLength(cmd, live, len(l))
	sets, err := sceneRackSets()
	if err != nil {
		return err
	}
	ctx := context.Background()
	if len(renderScenes) > 1 {
		return renderSceneSet(ctx, live, frames, l, r)
	}
	mod, err := loadScene(ctx, renderScenes[0])
	if err != nil {
		return err
	}
	defer mod.Close(ctx) //nolint:errcheck // the render's own error is the one reported
	p, err := scene.NewPlayer(ctx, mod, scene.Options{
		FPS: renderFPS, Width: renderW, Height: renderH,
		Seconds: float64(frames) / float64(renderFPS), Live: live, DecodeTrack: decodeTrack, ShaderPaint: renderShaderPaint, RackSet: sets,
	})
	if err != nil {
		return err
	}
	p.PanelPaintSet(scenePanel)
	for _, s := range renderControls {
		if err := setSceneControl(p, s); err != nil {
			return err
		}
	}
	if renderKeys != "" {
		if err := setSceneKeys(p, renderKeys); err != nil {
			return err
		}
	}
	plan := p.Plan()
	if renderAlpha && plan.Background != "" && !strings.EqualFold(plan.Background, "#000000") {
		return fmt.Errorf("--alpha keys out a black background, and the scene's is %s", plan.Background)
	}
	// A live render's length is its --audio, 0 being until Ctrl+C. A loop
	// is still drawn once first, before the recording starts.
	if frames <= 0 || live {
		if loop := p.LoopFrames(); loop > 0 {
			if err := p.Preroll(ctx); err != nil {
				return err
			}
			if !live {
				frames = loop
			}
		} else if n := p.Frames(); n > 0 && !live {
			frames = n
		} else if tl, _ := p.Track(); len(tl) > 0 && !live {
			frames = rackLength(cmd, false, len(tl))
		}
	}
	if frames <= 0 && !live {
		return errors.New("how long? the scene is not a loop, does not say how long it is and carries no track: --duration SECONDS, --frames N or a signal to run the length of")
	}
	next, lc, err := sceneFeed(live, frames, l, r)
	if err != nil {
		return err
	}
	if lc != nil {
		defer lc.end()
	}
	return drawScene(ctx, p, frames, next, lc)
}

// sceneFeed is where a scene's capture comes from, frame by frame: l and r,
// or what is playing when live, recorded for frames frames.
func sceneFeed(live bool, frames int, l, r []float32) (next func(n int) (fl, fr []float32, ok bool), lc *liveCapture, err error) {
	at := 0
	next = func(n int) (fl, fr []float32, ok bool) {
		fl, fr = clip(l, at, n), clip(r, at, n)
		at += n
		return fl, fr, true
	}
	if live {
		if lc, err = startRecording(frames); err != nil {
			return nil, nil, err
		}
		next = func(n int) (fl, fr []float32, ok bool) {
			fl, fr = lc.take(n)
			return fl, fr, len(fl) > 0
		}
	}
	return next, lc, nil
}

// sceneFrames draws a scene, or a set of them, frame by frame.
type sceneFrames interface {
	Samples() int
	Frame(ctx context.Context, l, r []float32) (px []byte, sl, sr []float32, err error)
}

// renderSceneSet draws several --scene one after another, each fading into
// the next. Given a length, by --duration, a signal or --audio, the set
// plays round as long as that; otherwise it plays once through.
func renderSceneSet(ctx context.Context, live bool, frames int, l, r []float32) error {
	sets, err := sceneRackSets()
	if err != nil {
		return err
	}
	if renderKeys != "" {
		return errors.New("--keys moves one scene's controls, not a set's")
	}
	if renderCrossfade < 0 {
		return errors.New("--crossfade cannot be negative")
	}
	fps := float64(renderFPS)
	fade := int(math.Round(renderCrossfade * fps))
	players := make([]*scene.Player, 0, len(renderScenes))
	lengths := make([]int, 0, len(renderScenes))
	for _, file := range renderScenes {
		mod, err := loadScene(ctx, file)
		if err != nil {
			return err
		}
		defer mod.Close(ctx) //nolint:errcheck // the render's own error is the one reported
		p, err := scene.NewPlayer(ctx, mod, scene.Options{
			FPS: renderFPS, Width: renderW, Height: renderH,
			Seconds: float64(frames) / fps, Live: live, DecodeTrack: decodeTrack, ShaderPaint: renderShaderPaint, RackSet: sets,
		})
		if err != nil {
			return err
		}
		p.PanelPaintSet(scenePanel)
		if bg := p.Plan().Background; renderAlpha && bg != "" && !strings.EqualFold(bg, "#000000") {
			return fmt.Errorf("--alpha keys out a black background, and %s's is %s", file, bg)
		}
		n := int(math.Round(renderEach * fps))
		if n <= 0 {
			if n = p.Frames(); n <= 0 {
				tl, _ := p.Track()
				n = int(math.Ceil(float64(len(tl)) * fps / renderSampleRate))
			}
		}
		if n <= 0 {
			return fmt.Errorf("how long does %s play? it is not a loop and carries no track: --each SECONDS", file)
		}
		if p.LoopFrames() > 0 {
			if err := p.Preroll(ctx); err != nil {
				return err
			}
		}
		players, lengths = append(players, p), append(lengths, n)
	}
	for _, s := range renderControls {
		name, _, _ := strings.Cut(s, "=")
		took := false
		for _, p := range players {
			if slices.ContainsFunc(p.Plan().Controls, func(c scenekit.Control) bool { return c.Name == strings.TrimSpace(name) }) {
				if err := setSceneControl(p, s); err != nil {
					return err
				}
				took = true
			}
		}
		if !took {
			return fmt.Errorf("--control %s: no scene in the set has it", name)
		}
	}
	tr, err := scene.TransitionParse(renderTransition)
	if err != nil {
		return fmt.Errorf("--transition: %w", err)
	}
	set, err := scene.NewSet(players, lengths, fade, frames > 0 || live)
	if err != nil {
		return err
	}
	if err := set.TransitionSet(tr); err != nil {
		return fmt.Errorf("--transition: %w", err)
	}
	if frames <= 0 && !live {
		frames = set.Frames()
	}
	next, lc, err := sceneFeed(live, frames, l, r)
	if err != nil {
		return err
	}
	if lc != nil {
		defer lc.end()
	}
	return drawScene(ctx, set, frames, next, lc)
}

// setSceneControl turns a scene control from --control's name=value.
func setSceneControl(p *scene.Player, s string) error {
	name, v, err := scene.ControlParse(p.Plan().Controls, s)
	if err != nil {
		return fmt.Errorf("--%w", err)
	}
	return p.SetControl(name, v)
}

// drawScene writes frames frames of the scene, or, for 0, until next has no
// more, each fed next's stretch of the capture, to --out.
func drawScene(ctx context.Context, p sceneFrames, frames int, next func(n int) (l, r []float32, ok bool), lc *liveCapture) error {
	run := runCtx // kept, since a command in another tab sets runCtx anew
	ext := strings.ToLower(filepath.Ext(renderOut))
	w, h := renderW, renderH
	var v *videoOut
	if isVideo(renderOut) {
		var err error
		if v, err = startVideo(videoContext(lc), renderOut, w, h, renderFPS, "rgb24"); err != nil {
			return err
		}
	}
	fail := func(err error) error {
		if v != nil {
			v.abort()
		}
		return err
	}
	vo, err := liveVideoOpen(w, h, lc != nil)
	if err != nil {
		return fail(err)
	}
	defer vo.close()
	var gifFrames []*image.RGBA
	var last []byte
	for i := 0; frames <= 0 || i < frames; i++ {
		if renderCanceled(run, lc) {
			if renderOut == "" {
				return nil // --video-out ends when it is stopped
			}
			return fail(run.Err())
		}
		fl, fr, ok := next(p.Samples())
		if !ok {
			break
		}
		px, sl, sr, err := p.Frame(ctx, fl, fr)
		if err != nil {
			return fail(err)
		}
		px = captionedRGB(px, w, h, i)
		if err := vo.frame(i, px, w, h); err != nil {
			return fail(err)
		}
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
		if lc != nil {
			lc.progress(i + 1)
		} else {
			progress(i+1, frames)
		}
	}
	if lc != nil {
		errf("\n")
	}
	switch {
	case v != nil:
		return v.finish(renderFPS)
	case ext == ".gif":
		return writeGIFFrames(renderOut, gifFrames)
	}
	if renderOut == "" {
		return nil // only --video-out
	}
	return writePNG(renderOut, rgbaOf(last, w, h))
}

// sceneInfo prints what the scene in file is.
func sceneInfo(file string) error {
	ctx := context.Background()
	mod, err := loadScene(ctx, file)
	if err != nil {
		return err
	}
	defer mod.Close(ctx) //nolint:errcheck // nothing is written
	p, err := mod.Init(ctx, scenekit.Setup{ABI: scenekit.ABI, FPS: 30, Width: 1920, Height: 1080, SampleRate: renderSampleRate})
	if err != nil {
		return err
	}
	row := func(k, v string) {
		if v != "" {
			outf("%-12s %s\n", k, v)
		}
	}
	title := p.Title
	if title == "" {
		title = filepath.Base(file)
	}
	row("title", title)
	row("credit", p.Credit)
	row("license", p.License)
	row("categories", strings.Join(p.Categories, ", "))
	row("abi", strconv.Itoa(p.ABI))
	if p.LoopSeconds > 0 {
		row("loop", strconv.FormatFloat(p.LoopSeconds, 'f', -1, 64)+" s")
	}
	if p.Seconds > 0 && p.LoopSeconds <= 0 {
		row("length", strconv.FormatFloat(p.Seconds, 'f', -1, 64)+" s")
	}
	if p.Rack != nil {
		row("rack", "comes up under it, to play")
	}
	if p.BPM > 0 {
		row("tempo", strconv.FormatFloat(p.BPM, 'f', -1, 64)+" BPM")
	}
	row("background", p.Background)
	row("keys", p.Keys)
	if p.Track != nil {
		b, err := mod.Asset(ctx, p.Track.Asset)
		if err != nil {
			return err
		}
		loop := ""
		if p.Track.Loop {
			loop = ", looping"
		}
		row("track", fmt.Sprintf("%s, %d KB%s", p.Track.Asset, (len(b)+1023)/1024, loop))
	}
	if p.Synth {
		row("synth", "makes its own sound")
	}
	if p.Description != "" {
		outf("\n%s\n", p.Description)
	}
	if len(p.Controls) > 0 {
		outln("\ncontrols (render --control name=value):")
		for _, c := range p.Controls {
			var rng string
			switch c.Type {
			case scenekit.ControlChoice:
				rng = strings.Join(c.Options, " | ")
			case scenekit.ControlToggle:
				rng = "0 or 1"
			default:
				rng = fmt.Sprintf("%g to %g", c.Min, c.Max)
			}
			label := c.Label
			if label == "" {
				label = c.Name
			}
			outf("  %-14s %-8s %s, default %g  (%s)\n", c.Name, c.Type, rng, c.Default, label)
		}
	}
	if sceneThumbnailOut != "" {
		if p.Thumbnail == "" {
			return errors.New("the scene has no thumbnail")
		}
		b, err := mod.Asset(ctx, p.Thumbnail)
		if err != nil {
			return err
		}
		return os.WriteFile(sceneThumbnailOut, b, 0o600)
	}
	return nil
}

// scenePack cuts and encodes a recording for a scene to embed.
func scenePack(in string) error {
	ext := strings.ToLower(filepath.Ext(scenePackOut))
	if ext != ".opus" && ext != ".ogg" {
		return errors.New("pack writes Opus: -o NAME.opus or NAME.ogg")
	}
	if _, err := os.Stat(in); err != nil {
		return err
	}
	args := []string{"-hide_banner", "-loglevel", "error", "-nostdin", "-y"}
	if scenePackStart > 0 {
		args = append(args, "-ss", strconv.FormatFloat(scenePackStart, 'f', -1, 64))
	}
	args = append(args, "-i", in)
	if scenePackLength > 0 {
		args = append(args, "-t", strconv.FormatFloat(scenePackLength, 'f', -1, 64))
	}
	args = append(args, "-vn", "-map_metadata", "-1", "-ac", "2", "-ar", "48000",
		"-c:a", "libopus", "-b:a", scenePackBitrate, scenePackOut)
	cmd := exec.CommandContext(runCtx, ffmpegPath(), args...) //nolint:gosec // the user's own files, to the user's own ffmpeg
	var msg bytes.Buffer
	cmd.Stderr = &msg
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg: %w %s", err, strings.TrimSpace(msg.String()))
	}
	st, err := os.Stat(scenePackOut)
	if err != nil {
		return err
	}
	l, _, err := ffmpegDecode(scenePackOut, nil, 0, 0)
	if err != nil {
		return err
	}
	errf("chaosrack: wrote %s: %.2f s, %d KB\n", scenePackOut, float64(len(l))/renderSampleRate, (st.Size()+1023)/1024)
	return nil
}

// setSceneKeys has p's controls follow the sheet in file.
func setSceneKeys(p *scene.Player, file string) error {
	b, err := os.ReadFile(file) //nolint:gosec // the user's own sheet
	if err != nil {
		return err
	}
	var sh scenekit.Sheet
	if err := json.Unmarshal(b, &sh); err != nil {
		return fmt.Errorf("--keys %s: %w", file, err)
	}
	return p.SetSheet(&sh)
}

// sceneRackSets are --set's id=value pairs, which turn every layer's rack
// before the scene turns anything.
func sceneRackSets() ([][2]string, error) {
	out := make([][2]string, 0, len(renderSet))
	for _, s := range renderSet {
		id, val, ok := strings.Cut(s, "=")
		if !ok {
			return nil, fmt.Errorf("--set %q is not id=value", s)
		}
		out = append(out, [2]string{strings.TrimSpace(id), val})
	}
	return out, nil
}
