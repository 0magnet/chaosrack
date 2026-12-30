//go:build !js

package subcmds

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/cmdfs"
	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// Video: render writes .mp4, .webm, .mkv and .mov through ffmpeg, which it
// hands raw frames on a pipe; and a video is drawn by the rack itself
// (rackhost.Offline) rather than the figure renderer, so every control the
// panel has can be set from here by the id the panel gives it — Persist, the
// phosphor, the palette, the zoom, the Mixer — and what runs in time runs at
// the video's pace however long a frame takes to draw.

var (
	renderAudioFile  string
	renderAudioStart float64
	renderEngine     string
	renderCRF        int
	renderDuration   float64
	renderAlpha      bool
)

// videoFlags adds what writing a video and reading a recording take.
func videoFlags(renderCmd *cobra.Command) {
	renderCmd.Flags().StringVar(&renderAudioFile, "audio-file", "", "for an audio model, draw this recording (any format ffmpeg reads) instead of recording; --audio limits it to that many seconds")
	renderCmd.Flags().Float64Var(&renderAudioStart, "audio-start", 0, "with --audio-file, start this many seconds into it")
	renderCmd.Flags().StringVar(&renderEngine, "engine", "auto", "what draws: rack (the panel's own scene, every control settable with --set), figure (the gallery's renderer, with --turn, --colors and the rest), or auto (rack for a video, figure otherwise)")
	renderCmd.Flags().IntVar(&renderCRF, "crf", 0, "a video's quality: lower is better and larger (0 = 18 for H.264, 30 for VP9)")
	renderCmd.Flags().Float64Var(&renderDuration, "duration", 0, "with the rack, how many seconds of video to draw (instead of --frames; a signal sets it otherwise)")
	renderCmd.Flags().BoolVar(&renderAlpha, "alpha", false, "with a .mov or .mkv video, write ProRes 4444 with the black background as transparency, for layering in VJ software")
	renderCmd.Flags().StringVar(&renderVideoOut, "video-out", "", "also write the frames as live video: - for standard output or a file, as YUV4MPEG2 (.rgb or .raw for raw RGB), a V4L2 loopback device such as /dev/video10 on Linux, pipewire[:NAME] for a PipeWire video source, or omt[:NAME] for an Open Media Transport source (docs/omt.md); without -o it runs until Ctrl+C at the video's pace (docs/video-out.md)")
	renderCmd.Flags().StringVar(&renderShader, "shader", "", "draw this shader file (.fs, .glsl, .frag, Shadertoy .json) or Synesthesia scene (folder or .zip) with the Shader model, on the GPU with no window; with --model, the model is drawn over it where --set bg-visual=shader (docs/shaders.md)")
}

// videoExts are the containers render writes through ffmpeg.
var videoExts = map[string]bool{".mp4": true, ".webm": true, ".mkv": true, ".mov": true}

// rackStillSeconds is how long the rack runs before a still is taken, when no
// --duration or --frames says.
const rackStillSeconds = 3

// isVideo reports whether name is a video by its extension.
func isVideo(name string) bool { return videoExts[strings.ToLower(filepath.Ext(name))] }

// useRack reports whether the rack draws this render.
func useRack() (bool, error) {
	if renderShader != "" && renderModel == "" {
		renderModel = "shader"
	}
	if renderVideoOut != "" {
		return true, nil // only the rack writes live video
	}
	switch renderEngine {
	case "rack":
		return true, nil
	case "figure":
		return false, nil
	case "auto", "":
		// A model only the rack draws goes to the rack for a still as well.
		rackOnly := renderModel != "" && !figureDraws(renderModel) && !isAudioInput(renderModel)
		return isVideo(renderOut) || rackOnly, nil
	}
	return false, fmt.Errorf("--engine %q: use rack, figure or auto", renderEngine)
}

// rackModels lists the models the rack draws.
func rackModels() ([]string, error) {
	o, err := rackhost.NewOffline(renderFPS)
	if err != nil {
		return nil, err
	}
	return o.Models(), nil
}

// ffmpegDecode reads audio through ffmpeg as stereo at the rate render draws
// at: the file name, or stdin when it is given, from start seconds for secs
// seconds or to its end.
func ffmpegDecode(name string, stdin io.Reader, start, secs float64) (l, r []float32, err error) {
	args := []string{"-hide_banner", "-loglevel", "error"}
	if stdin == nil {
		args = append(args, "-nostdin")
	}
	if start > 0 {
		args = append(args, "-ss", strconv.FormatFloat(start, 'f', -1, 64))
	}
	in := name
	if stdin != nil {
		in = "pipe:0"
	}
	args = append(args, "-i", in)
	if secs > 0 {
		args = append(args, "-t", strconv.FormatFloat(secs, 'f', -1, 64))
	}
	args = append(args, "-vn", "-f", "f32le", "-ac", "2", "-ar", strconv.Itoa(renderSampleRate), "-")
	cmd := exec.CommandContext(runCtx, ffmpegPath(), args...) //nolint:gosec // the user's own file, to the user's own ffmpeg
	var out, msg bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, &out, &msg
	if err := cmd.Run(); err != nil {
		return nil, nil, fmt.Errorf("ffmpeg could not read %s: %w %s", name, err, strings.TrimSpace(msg.String()))
	}
	n := out.Len() / 8
	l, r = make([]float32, n), make([]float32, n)
	b := out.Bytes()
	for i := range n {
		l[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[8*i:]))
		r[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[8*i+4:]))
	}
	return l, r, nil
}

// decodeAudio reads a recording through ffmpeg as stereo at the rate render
// draws at: from --audio-start, for --audio seconds or to its end.
func decodeAudio(name string) (l, r []float32, err error) {
	if _, err := os.Stat(name); err != nil {
		return nil, nil, err
	}
	l, r, err = ffmpegDecode(name, nil, renderAudioStart, renderAudioSecs)
	if err != nil {
		return nil, nil, err
	}
	n := len(l)
	if n == 0 {
		return nil, nil, fmt.Errorf("%s: no audio", name)
	}
	errf("chaosrack: read %.1fs of %s\n", float64(n)/renderSampleRate, filepath.Base(name))
	return l, r, nil
}

// ffmpegPath is ffmpeg on PATH, or its bare name for the error to name.
func ffmpegPath() string {
	if p, err := exec.LookPath("ffmpeg"); err == nil {
		return p
	}
	return "ffmpeg"
}

// ── the encoder ─────────────────────────────────────────────────────────

// videoOut is a video being written: frames go to ffmpeg as they are drawn,
// into a file beside the output, and the sound to a file of its own, which
// a second pass puts beside the picture, since the rack's speakers are heard
// only as its frames are drawn.
type videoOut struct {
	ctx        context.Context // what its ffmpeg runs under
	name, part string
	w, h, bpp  int
	cmd        *exec.Cmd
	in         io.WriteCloser
	msg        bytes.Buffer
	frames     int
	snd        *os.File
	sndw       *bufio.Writer
	loud       bool
	// keyed is, with --alpha, each frame as RGBA keyed from black (keyFromBlack),
	// which ffmpeg is sent in place of the frame drawn.
	keyed []byte
}

// keyFromBlack writes src, pixels of bpp bytes drawn on black, to dst as
// straight-alpha RGBA. A pixel's alpha is its brightest channel and its color
// is divided by it, so laid over black it is the picture drawn.
func keyFromBlack(dst, src []byte, bpp int) {
	for i, j := 0, 0; i+2 < len(src); i, j = i+bpp, j+4 {
		r, g, b := int(src[i]), int(src[i+1]), int(src[i+2])
		a := max(r, g, b)
		if a == 0 {
			dst[j], dst[j+1], dst[j+2], dst[j+3] = 0, 0, 0, 0
			continue
		}
		// Each channel is at most a, so each quotient is at most 255.
		dst[j] = byte((r*255 + a/2) / a)   //nolint:gosec // 0..255 by construction
		dst[j+1] = byte((g*255 + a/2) / a) //nolint:gosec // 0..255 by construction
		dst[j+2] = byte((b*255 + a/2) / a) //nolint:gosec // 0..255 by construction
		dst[j+3] = byte(a)                 //nolint:gosec // the largest of three bytes
	}
}

// videoCodec is the picture's and the sound's encoder for a container.
func videoCodec(ext string) (v, a []string) {
	if renderAlpha {
		return []string{"-c:v", "prores_ks", "-profile:v", "4444", "-pix_fmt", "yuva444p10le"},
			[]string{"-c:a", "aac", "-b:a", "192k"}
	}
	crf := renderCRF
	if ext == ".webm" {
		if crf <= 0 {
			crf = 30
		}
		return []string{"-c:v", "libvpx-vp9", "-crf", strconv.Itoa(crf), "-b:v", "0", "-row-mt", "1", "-pix_fmt", "yuv420p"},
			[]string{"-c:a", "libopus", "-b:a", "160k"}
	}
	if crf <= 0 {
		crf = 18
	}
	return []string{"-c:v", "libx264", "-preset", "medium", "-crf", strconv.Itoa(crf), "-pix_fmt", "yuv420p"},
		[]string{"-c:a", "aac", "-b:a", "192k"}
}

// startVideo starts ffmpeg on a w by h video at fps, taking frames of pixel
// format pixfmt (rgb24 or rgba), until ctx ends.
func startVideo(ctx context.Context, name string, w, h, fps int, pixfmt string) (*videoOut, error) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return nil, errors.New("writing a video needs ffmpeg on PATH")
	}
	ext := strings.ToLower(filepath.Ext(name))
	v := &videoOut{ctx: ctx, name: name, part: strings.TrimSuffix(name, ext) + ".part" + ext, w: w, h: h, bpp: 3}
	if pixfmt == "rgba" {
		v.bpp = 4
	}
	if renderAlpha {
		if ext != ".mov" && ext != ".mkv" {
			return nil, errors.New("--alpha writes ProRes 4444, which goes in a .mov or .mkv")
		}
		if !strings.EqualFold(renderBG, "#000000") {
			return nil, errors.New("--alpha keys out a black background, so it takes the default --background")
		}
		v.keyed = make([]byte, w*h*4)
		pixfmt = "rgba"
	}
	vc, _ := videoCodec(ext)
	args := []string{
		"-hide_banner", "-loglevel", "error", "-y",
		"-f", "rawvideo", "-pix_fmt", pixfmt, "-s", fmt.Sprintf("%dx%d", w, h), "-framerate", strconv.Itoa(fps), "-i", "-",
		// 4:2:0 needs an even size.
		"-vf", "pad=ceil(iw/2)*2:ceil(ih/2)*2",
	}
	args = append(append(args, vc...), v.part)
	v.cmd = exec.CommandContext(ctx, ffmpegPath(), args...) //nolint:gosec // fixed arguments and the user's own output name
	v.cmd.Stderr = &v.msg
	ownGroup(v.cmd)
	in, err := v.cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	v.in = in
	if err := v.cmd.Start(); err != nil {
		return nil, err
	}
	snd, err := os.CreateTemp("", "chaosrack-*.f32")
	if err != nil {
		v.abort()
		return nil, err
	}
	v.snd, v.sndw = snd, bufio.NewWriterSize(snd, 1<<16)
	return v, nil
}

// frame writes one frame of w*h*bpp bytes.
func (v *videoOut) frame(px []byte) error {
	if len(px) != v.w*v.h*v.bpp {
		return fmt.Errorf("a frame of %d bytes, not %d", len(px), v.w*v.h*v.bpp)
	}
	if v.keyed != nil {
		keyFromBlack(v.keyed, px, v.bpp)
		px = v.keyed
	}
	if _, err := v.in.Write(px); err != nil {
		return v.failed(err)
	}
	v.frames++
	return nil
}

// sound adds a stretch of the soundtrack.
func (v *videoOut) sound(l, r []float32) error {
	var b [8]byte
	for i := range l {
		if l[i] != 0 || r[i] != 0 {
			v.loud = true
		}
		binary.LittleEndian.PutUint32(b[:4], math.Float32bits(l[i]))
		binary.LittleEndian.PutUint32(b[4:], math.Float32bits(r[i]))
		if _, err := v.sndw.Write(b[:]); err != nil {
			return err
		}
	}
	return nil
}

// failed is err with what ffmpeg said about it.
func (v *videoOut) failed(err error) error {
	if s := strings.TrimSpace(v.msg.String()); s != "" {
		return fmt.Errorf("ffmpeg: %s", s)
	}
	return fmt.Errorf("ffmpeg: %w", err)
}

// abort stops ffmpeg and removes what it had written.
func (v *videoOut) abort() {
	if v.in != nil {
		v.in.Close() //nolint:errcheck,gosec // abandoning it
	}
	if v.cmd != nil && v.cmd.Process != nil {
		v.cmd.Wait() //nolint:errcheck,gosec // abandoning it
	}
	os.Remove(v.part) //nolint:errcheck,gosec // may never have been made
	if v.snd != nil {
		v.snd.Close()           //nolint:errcheck,gosec // abandoning it
		os.Remove(v.snd.Name()) //nolint:errcheck,gosec // abandoning it
	}
}

// finish ends the picture and puts the sound beside it, if there was any.
func (v *videoOut) finish(fps int) error {
	defer func() {
		v.snd.Close()           //nolint:errcheck,gosec // read by ffmpeg already
		os.Remove(v.snd.Name()) //nolint:errcheck,gosec // a temporary file
	}()
	if err := v.in.Close(); err != nil {
		v.abort()
		return v.failed(err)
	}
	if err := v.cmd.Wait(); err != nil {
		os.Remove(v.part) //nolint:errcheck,gosec // a broken part
		return v.failed(err)
	}
	if err := v.sndw.Flush(); err != nil {
		return err
	}
	ext := strings.ToLower(filepath.Ext(v.name))
	if !v.loud {
		if err := os.Rename(v.part, v.name); err != nil {
			return err
		}
		errf("chaosrack: wrote %s: %d frames, %.1fs at %d fps, no sound\n", v.name, v.frames, float64(v.frames)/float64(fps), fps)
		return nil
	}
	_, ac := videoCodec(ext)
	args := []string{
		"-hide_banner", "-loglevel", "error", "-y",
		"-i", v.part,
		"-f", "f32le", "-ar", strconv.Itoa(renderSampleRate), "-ac", "2", "-i", v.snd.Name(),
		"-map", "0:v", "-map", "1:a", "-c:v", "copy",
	}
	args = append(args, ac...)
	if ext == ".mp4" || ext == ".mov" {
		args = append(args, "-movflags", "+faststart")
	}
	args = append(args, v.name)
	mux := exec.CommandContext(v.ctx, ffmpegPath(), args...) //nolint:gosec // fixed arguments and the user's own output name
	var msg bytes.Buffer
	mux.Stderr = &msg
	ownGroup(mux)
	err := mux.Run()
	os.Remove(v.part) //nolint:errcheck,gosec // muxed, or failed either way
	if err != nil {
		return fmt.Errorf("ffmpeg, adding the sound: %w %s", err, strings.TrimSpace(msg.String()))
	}
	errf("chaosrack: wrote %s: %d frames, %.1fs at %d fps, with sound\n", v.name, v.frames, float64(v.frames)/float64(fps), fps)
	return nil
}

// rgbaVideo writes n frames, each drawn by draw(i) — a pure function of i, so
// they are drawn on every core at once and written in order — with l and r
// as the soundtrack, if there is one.
func rgbaVideo(name string, n int, draw func(i int) *image.RGBA, l, r []float32) error {
	if n <= 0 {
		return errors.New("a video of no frames")
	}
	first := captioned(draw(0), 0)
	b := first.Bounds()
	v, err := startVideo(runCtx, name, b.Dx(), b.Dy(), renderFPS, "rgba")
	if err != nil {
		return err
	}
	if err := v.sound(l, r); err != nil {
		v.abort()
		return err
	}
	batch := max(runtime.GOMAXPROCS(0), 1) * 2
	imgs := make([]*image.RGBA, batch)
	for at := 0; at < n; at += batch {
		k := min(batch, n-at)
		var wg sync.WaitGroup
		for j := range k {
			if at+j == 0 {
				imgs[0] = first
				continue
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				imgs[j] = captioned(draw(at+j), at+j)
			}()
		}
		wg.Wait()
		for j := range k {
			if err := v.frame(imgs[j].Pix); err != nil {
				v.abort()
				return err
			}
		}
		progress(at+k, n)
	}
	return v.finish(renderFPS)
}

// progress says how far a long render has got, on one line of the terminal.
func progress(done, of int) {
	if of < 2*renderFPS || done%renderFPS != 0 && done < of {
		return
	}
	errf("\rchaosrack: frame %d of %d", done, of)
	if done >= of {
		errf("\n")
	}
}

// ── the rack ────────────────────────────────────────────────────────────

// figureOnly are render's flags that the figure renderer reads and the rack
// does not, with the panel's control that does the same, where there is one.
var figureOnly = map[string]string{
	"turn":      "rotation-controls-x/y/z",
	"rock":      "",
	"tumble":    "",
	"walk":      "",
	"colors":    "gradient-colors",
	"gradient":  "gradient-source",
	"crop":      "camera-zoom, pan-x, pan-y",
	"line":      "line-width",
	"fit-trim":  "camera-zoom",
	"sweep":     "",
	"live":      "",
	"fill":      "",
	"points":    "trail-slider",
	"trail":     "trail-slider",
	"seconds":   "",
	"transient": "",
	"tau":       "takens-tau",
	"window":    "takens-win (and the other models' -win)",
	"impulse":   "",
	"check":     "",
}

// renderRack draws the render with the rack: a video, a GIF, or the last
// frame of a run as a PNG.
func renderRack(cmd *cobra.Command) error {
	if err := rackFlagsOK(cmd); err != nil {
		return err
	}
	o, err := setUpRack()
	if err != nil {
		return err
	}
	if cmd.Flags().Changed("angle") {
		if len(renderSpin) != 3 {
			return errors.New("--angle takes x,y,z in radians")
		}
		o.SetPose([3]float64{renderSpin[0], renderSpin[1], renderSpin[2]})
	}
	// The page's canvas is black; the panel's own near-black is the panel's.
	o.SetBackground(background())
	for _, s := range renderMod {
		id, spec, ok := strings.Cut(s, "=")
		if !ok {
			return fmt.Errorf("--mod %q is not id=route", s)
		}
		if err := o.Route(strings.TrimSpace(id), spec); err != nil {
			return fmt.Errorf("--mod: %w", err)
		}
	}
	// The capture, if one is given: an audio model on the rack draws the rack's
	// signal, which its own generators and Model Out can make with no capture
	// at all, as on the page.
	//
	// A video of what is playing is drawn as it is recorded (live), rather
	// than recorded first and drawn after.
	live := (isVideo(renderOut) || renderVideoOut != "") && renderAudioFile == "" && renderSignal == "" && cmd.Flags().Changed("audio")
	var l, r []float32
	if !live && (renderAudioFile != "" || renderSignal != "" || renderAudioSecs > 0) {
		if l, r, err = audioSignal(); err != nil {
			return err
		}
	}
	frames := rackLength(cmd, live, len(l))
	if frames <= 0 && !live && !isVideo(renderOut) && strings.EqualFold(filepath.Ext(renderOut), ".png") {
		frames = rackStillSeconds * renderFPS // a still is the scene once it has filled in
	}
	if frames <= 0 && !live && renderVideoOut != "" && renderOut == "" {
		frames = -1 // streamed until Ctrl+C
	}
	if frames == 0 && !live {
		if isAudioInput(renderModel) {
			return fmt.Errorf("%s is drawn from the rack's signal: %s, or --duration SECONDS draws what the rack's generators make", renderModel, audioHint)
		}
		return errors.New("how long? --duration SECONDS or --frames N (or a signal to run the length of)")
	}
	// Each frame's stretch of the capture: of the recording given, or of the
	// one being made, waiting for it.
	at := 0
	next := func(n int) (fl, fr []float32, ok bool) {
		fl, fr = clip(l, at, n), clip(r, at, n)
		at += n
		return fl, fr, true
	}
	var lc *liveCapture
	if live {
		if lc, err = startRecording(frames); err != nil {
			return err
		}
		defer lc.end()
		next = func(n int) (fl, fr []float32, ok bool) {
			fl, fr = lc.take(n)
			return fl, fr, len(fl) > 0 // empty once the recording has ended and every frame of it is drawn
		}
	}
	return drawRack(o, frames, next, lc)
}

// rackFlagsOK refuses what the rack cannot draw.
func rackFlagsOK(cmd *cobra.Command) error {
	ext := strings.ToLower(filepath.Ext(renderOut))
	onlyVideoOut := renderOut == "" && renderVideoOut != ""
	if !onlyVideoOut && (renderOut == "" || !(isVideo(renderOut) || ext == ".gif" || ext == ".png")) {
		return errors.New("the rack draws to -o a .mp4, .webm, .mkv, .mov, .gif or .png, or to --video-out")
	}
	for name, hint := range figureOnly {
		if cmd.Flags().Changed(name) {
			msg := fmt.Sprintf("--%s is the figure renderer's (--engine figure); the rack draws a video", name)
			if hint != "" {
				msg += "; on the rack, --set " + hint
			}
			return errors.New(msg)
		}
	}
	if renderModel == "" {
		return errors.New("--model is required (chaosrack models lists them)")
	}
	return nil
}

// setUpRack is the rack on --model, with --integrator and the --set
// controls turned.
func setUpRack() (*rackhost.Offline, error) {
	o, err := rackhost.NewOffline(renderFPS)
	if err != nil {
		return nil, err
	}
	// Loaded first: loading puts the Shader model up, and --model, if it
	// is another, then draws over the shader as BEHIND's.
	if err := renderShaderSetUp(o); err != nil {
		return nil, err
	}
	if err := o.SelectModel(renderModel); err != nil {
		return nil, err
	}
	if renderIntg != "" && renderIntg != "rk4" {
		// The rack writes its INTG positions into the integrator as it
		// builds a figure, so the switch is turned on the rack.
		if err := setRackIntegrator(o); err != nil {
			return nil, err
		}
	}
	for _, s := range renderSet {
		id, val, ok := strings.Cut(s, "=")
		if !ok {
			return nil, fmt.Errorf("--set %q is not id=value", s)
		}
		if err := o.Set(strings.TrimSpace(id), val); err != nil {
			return nil, fmt.Errorf("--set: %w", err)
		}
	}
	return o, nil
}

// rackLength is how many frames the rack draws: --frames, --duration, a live
// recording's --audio, or a signal's length; 0 for a live recording until
// Ctrl+C, or when nothing says.
func rackLength(cmd *cobra.Command, live bool, samples int) int {
	switch {
	case cmd.Flags().Changed("frames"):
		return renderFrames
	case renderDuration > 0:
		return int(math.Ceil(renderDuration * float64(renderFPS)))
	case live && renderAudioSecs > 0:
		return int(math.Ceil(renderAudioSecs * float64(renderFPS)))
	case samples > 0:
		return int(math.Ceil(float64(samples) * float64(renderFPS) / renderSampleRate))
	}
	return 0
}

// drawRack draws frames frames, or, for 0, until next has no more, each fed
// next's stretch of the capture, into --out.
func drawRack(o *rackhost.Offline, frames int, next func(n int) (l, r []float32, ok bool), lc *liveCapture) error {
	run := runCtx // kept, since a command in another tab sets runCtx anew
	ext := strings.ToLower(filepath.Ext(renderOut))
	w, h := renderW, renderH
	var v *videoOut
	var gifFrames []*image.RGBA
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
	var last []byte
	for i := 0; frames <= 0 || i < frames; i++ {
		if renderCanceled(run, lc) {
			if renderOut == "" {
				return nil // --video-out ends when it is stopped
			}
			return fail(run.Err())
		}
		fl, fr, ok := next(o.Samples(i))
		if !ok {
			break
		}
		img, sl, sr, err := o.Frame(w, h, fl, fr)
		if err != nil && img == nil {
			return fail(err)
		}
		px := captionedRGB(img.Px, w, h, i)
		if err := vo.frame(i, px, w, h); err != nil {
			return fail(err)
		}
		switch {
		case v != nil:
			if err := v.frame(px); err != nil {
				return fail(err)
			}
			if err := v.sound(mixed(fl, sl), mixed(fr, sr)); err != nil {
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

// setRackIntegrator turns the rack's INTG switch to --integrator: any one of
// them, since the rack keeps them all in step.
func setRackIntegrator(o *rackhost.Offline) error {
	for _, c := range o.Controls() {
		if strings.HasSuffix(c.ID, "-intg") {
			return o.Set(c.ID, "1")
		}
	}
	return errors.New("the rack has no INTG switch")
}

// clip is n samples of s from at, or what there is of them.
func clip(s []float32, at, n int) []float32 {
	if at >= len(s) {
		return nil
	}
	return s[at:min(at+n, len(s))]
}

// mixed is what is heard: the signal, as it played, and the rack's speakers
// over it, held inside full scale.
func mixed(sig, spk []float32) []float32 {
	out := make([]float32, len(spk))
	for i := range out {
		x := spk[i]
		if i < len(sig) {
			x += sig[i]
		}
		out[i] = max(-1, min(1, x))
	}
	return out
}

// writePNG writes one picture as a PNG.
func writePNG(name string, m image.Image) error {
	f, err := cmdfs.Create(runCtx, name)
	if err != nil {
		return err
	}
	defer f.Close() //nolint:errcheck // the encode error below is the one that matters
	return png.Encode(f, m)
}

// rgbaOf is rgb24 pixels as an image.
func rgbaOf(px []byte, w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range w * h {
		copy(m.Pix[4*i:4*i+3], px[3*i:3*i+3])
		m.Pix[4*i+3] = 255
	}
	return m
}

// listRackParams prints the rack's controls, which a render with the rack
// can turn with --set: the panel's own ids, as `chaosrack ctl` names them.
func listRackParams() error {
	o, err := rackhost.NewOffline(renderFPS)
	if err != nil {
		return err
	}
	var b strings.Builder
	w := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "\nPANEL CONTROL (--engine rack, and any video)\tMODULE\tVALUE\tRANGE OR CHOICES") //nolint:errcheck // a strings.Builder
	for _, c := range o.Controls() {
		var rng string
		switch {
		case c.IsSwitch:
			rng = "on off"
		case c.IsSelect:
			opts := c.Options
			if len(c.Labels) == len(c.Options) && len(c.Options) <= 16 {
				opts = make([]string, len(c.Options))
				for i, op := range c.Options {
					opts[i] = op
					if lb := strings.TrimSpace(c.Labels[i]); lb != "" && lb != op {
						opts[i] = op + "=" + strings.Join(strings.Fields(lb), " ")
					}
				}
			}
			if len(opts) > 16 {
				opts = append(opts[:16:16], fmt.Sprintf("… %d in all", len(c.Options)))
			}
			rng = strings.Join(opts, " ")
		case c.IsText:
			rng = "text"
		case c.Max > c.Min:
			rng = fmt.Sprintf("%g .. %g", c.Min, c.Max)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", c.ID, c.Module, c.Value, rng) //nolint:errcheck // a strings.Builder
	}
	if err := w.Flush(); err != nil {
		return err
	}
	_, err = io.WriteString(stdout, b.String())
	return err
}
