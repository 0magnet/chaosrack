package subcmds

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/cmdfs"
	"github.com/0magnet/chaosrack/pkg/gifenc"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// `chaosrack render` for the models the page draws from live audio.
//
// The page gets its audio from this binary: --audio on the server records
// the machine's sound through pkg/audiocap and streams it to the tab. render
// records through the same package and draws the recording itself, so an
// embedding of whatever is playing needs no browser either. A built-in test
// signal stands in for the recording when there is nothing to record, or when
// the picture has to come out the same every time.

var (
	renderAudioSecs float64
	renderSignal    string
	renderTau       float64
	renderWindow    float64
	renderImpulse   bool
)

// renderSampleRate is what render records and generates at: the rate the τ
// knob is counted in, so the delay means the same number of samples here as
// its label says.
const renderSampleRate = 48000

func audioFlags(renderCmd *cobra.Command) {
	renderCmd.Flags().Float64Var(&renderAudioSecs, "audio", 0, audioUsage)
	renderCmd.Flags().StringVar(&renderSignal, "signal", "", "for an audio model, draw a built-in test signal instead of recording: "+strings.Join(signalNames(), ", "))
	renderCmd.Flags().Float64Var(&renderTau, "tau", 0, "embedding delay in samples at 48 kHz (0 = measured from the signal for takens and polar, as the page does; 72 otherwise)")
	renderCmd.Flags().BoolVar(&renderImpulse, "impulse", false, "waterfall: draw the cumulative spectral decay of the impulse response from the left channel (reference) to the right (measurement), as the page does after a sweep")
	renderCmd.Flags().Float64Var(&renderWindow, "window", 0, "milliseconds of signal in each picture (0 = the page's default: 85, or 43 for xy)")
}

// signalNames are the short names --signal takes, the stimulus library's
// own (audiosrc.TestSignalShort).
func signalNames() []string {
	return audiosrc.TestSignalShort[1:]
}

func testSignal(name string) (audiosrc.TestSignal, error) {
	for i, n := range audiosrc.TestSignalShort {
		if i > 0 && (strings.EqualFold(n, name) || strings.EqualFold(audiosrc.TestSignalNames[i], name)) {
			return audiosrc.TestSignal(i), nil
		}
	}
	return 0, fmt.Errorf("--signal %q: not a test signal; use one of %s", name, strings.Join(signalNames(), ", "))
}

func audioOptions() attractor.AudioOptions {
	return attractor.AudioOptions{
		SampleRate: renderSampleRate,
		Tau:        float32(renderTau),
		WindowMS:   float32(renderWindow),
		Budget:     renderPts,
	}
}

// audioSignal records or generates the stereo signal an audio model draws.
func audioSignal() (l, r []float32, err error) {
	if renderAudioFile != "" {
		if renderSignal != "" {
			return nil, nil, fmt.Errorf("--audio-file or --signal, not both")
		}
		return decodeAudio(renderAudioFile)
	}
	secs := renderAudioSecs
	if renderSignal != "" {
		sig, err := testSignal(renderSignal)
		if err != nil {
			return nil, nil, err
		}
		if secs <= 0 {
			secs = 2
		}
		n := int(secs * renderSampleRate)
		l, r = make([]float32, n), make([]float32, n)
		audiosrc.NewTestSource(sig, renderSampleRate).Fill(l, r)
		return l, r, nil
	}
	if secs <= 0 && attractor.SilentFigure(renderModel) {
		secs = 4
		if renderFrames > 0 {
			secs = float64(renderFrames) / float64(max(renderFPS, 1))
		}
		n := int(secs * renderSampleRate)
		return make([]float32, n), make([]float32, n), nil
	}
	if secs <= 0 {
		return nil, nil, fmt.Errorf("%s is drawn from audio: %s", renderModel, audioHint)
	}
	return record(secs)
}

// isAudioInput reports whether a model is drawn from a signal: an embedding,
// an analyzer plot, or the waterfall.
func isAudioInput(key string) bool {
	return attractor.IsAudioModel(key) || isPlotModel(key) || soundFigureModel(key) || key == "waterfall" || key == "pitchspiral"
}

// audioInputModels lists them in the order models prints them.
func audioInputModels() []string {
	return slices.Concat(attractor.AudioModels, attractor.SoundFigures, plotModels, []string{"waterfall", "pitchspiral"})
}

// renderAudio draws a model from a signal: a still of the whole recording, or
// an animation whose frames step through it.
func renderAudio(cmd *cobra.Command) error {
	l, r, err := audioSignal()
	if err != nil {
		return err
	}
	if rms(l, r) < 1e-4 && !attractor.SilentFigure(renderModel) {
		errln("chaosrack: the signal is silent (is anything playing?)")
	}
	if soundFigureModel(renderModel) {
		return renderSoundFigure(cmd, l, r)
	}
	if renderModel == "waterfall" || renderModel == "pitchspiral" {
		of := waterfallFigure
		if renderModel == "pitchspiral" {
			of = pitchSpiralFigure
		}
		fig, err := of(l, r)
		if err != nil {
			return err
		}
		if renderFrames > 0 {
			if renderOut == "" {
				return fmt.Errorf("--frames needs -o: an animation has nowhere to go")
			}
			return writeFigureAnimation(renderOut, fig)
		}
		if renderOut == "" {
			return fmt.Errorf("%s needs -o", renderModel)
		}
		if strings.EqualFold(filepath.Ext(renderOut), ".gif") {
			return fmt.Errorf("the %s is one figure, so a .gif of it needs --frames, and --turn to rotate it", renderModel)
		}
		return writeFigure(renderOut, fig)
	}
	if isPlotModel(renderModel) {
		return renderPlot(cmd, l, r)
	}
	o := audioOptions()
	if o.Tau <= 0 && (renderModel == "takens" || renderModel == "polar") {
		if tau, ok := attractor.MeasureTau(l, r, renderSampleRate); ok {
			o.Tau = tau
			errf("chaosrack: measured τ = %g samples (%.2f ms)\n", tau, float64(tau)*1000/renderSampleRate)
		}
	}
	need := attractor.AudioWindow(renderModel, o)
	if len(l) < need {
		return fmt.Errorf("%s needs at least %d ms of signal", renderModel, need*1000/renderSampleRate)
	}
	if isVideo(renderOut) {
		return audioVideo(l, r, need, o)
	}

	frames := renderFrames
	if frames == 0 && renderOut != "" && strings.EqualFold(filepath.Ext(renderOut), ".gif") && !cmd.Flags().Changed("frames") {
		// A GIF of a recording plays back in real time unless asked otherwise.
		frames = int(float64(len(l)) / renderSampleRate * float64(renderFPS))
	}
	if frames <= 1 {
		fig, _ := attractor.AudioFigure(renderModel, l, r, len(l), o)
		if renderOut == "" {
			dx, dy, dz := attractor.Extent(fig.Points)
			outf("%s: %d points, extent %.3f x %.3f x %.3f\n", renderModel, len(fig.Points), dx, dy, dz)
			return nil
		}
		return writeFigure(renderOut, fig)
	}
	if renderOut == "" {
		return fmt.Errorf("--frames needs -o: an animation has nowhere to go")
	}

	// Frame i shows the window ending at an even step through the signal.
	figs := make([]attractor.Figure, frames)
	var all [][3]float64
	for i := range figs {
		end := need + (len(l)-need)*i/(frames-1)
		figs[i], _ = attractor.AudioFigure(renderModel, l, r, end, o)
		all = append(all, figs[i].Points...)
	}
	views := frameViews(frames)
	switch strings.ToLower(filepath.Ext(renderOut)) {
	case ".gif":
		imgs := make([]*image.RGBA, frames)
		for i, a := range views {
			d := drawOptions()
			d.View.AngleX, d.View.AngleY, d.View.AngleZ = a[0], a[1], a[2]
			d.Fit = all
			imgs[i] = attractor.DrawFigure(figs[i], 0, len(figs[i].Points), d)
		}
		f, err := cmdfs.Create(runCtx, renderOut)
		if err != nil {
			return err
		}
		defer f.Close() //nolint:errcheck // the encode error below is the one that matters
		delay := max(int(math.Round(100/float64(renderFPS))), 1)
		return gifenc.EncodeRGBA(f, framesOf(imgs), delay)
	case ".svg":
		return cmdfs.WriteFile(runCtx, renderOut, []byte(audioSVG(figs, all, views)), 0o600)
	default:
		return fmt.Errorf("%s: --frames writes .gif, .svg or a video (.mp4, .webm, .mkv, .mov)", filepath.Ext(renderOut))
	}
}

// audioSVG shows a different figure in each frame, all framed alike.
func audioSVG(figs []attractor.Figure, all [][3]float64, views [][3]float64) string {
	mid := attractor.BoundsMid(all)
	shift := func(ps [][3]float64) [][3]float64 {
		out := make([][3]float64, len(ps))
		for i, p := range ps {
			out[i] = [3]float64{p[0] - mid[0], p[1] - mid[1], p[2] - mid[2]}
		}
		return out
	}
	r, mx, my := svgFit(shift(all), views)
	g := gradientFor()
	lo, hi := rasterview.ModelBounds(attractor.Vertices(shift(all)))
	dur := float64(len(views)) / float64(renderFPS)

	var defs, body strings.Builder
	for i, a := range views {
		vals := make([]string, len(views))
		for k := range vals {
			vals[k] = "0"
		}
		vals[i] = "1"
		fmt.Fprintf(&body, `<g opacity="0"><animate attributeName="opacity" calcMode="discrete" dur="%gs" repeatCount="indefinite" values="%s"/>`,
			dur, strings.Join(vals, ";"))
		pts := shift(figs[i].Points)
		writeColoredTrail(&defs, &body, fmt.Sprintf("g%d", i), pts, a, r, mx, my, g, lo, hi, 0, len(pts))
		body.WriteString(`</g>`)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`,
		renderW, renderH, renderW, renderH)
	if defs.Len() > 0 {
		b.WriteString(`<defs>` + defs.String() + `</defs>`)
	}
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="%s"/>`, renderW, renderH, backgroundHex())
	b.WriteString(body.String())
	b.WriteString(`</svg>`)
	return b.String()
}

func rms(l, r []float32) float64 {
	if len(l) == 0 {
		return 0
	}
	var s float64
	for i := range l {
		s += float64(l[i])*float64(l[i]) + float64(r[i])*float64(r[i])
	}
	return math.Sqrt(s / float64(2*len(l)))
}

// renderPlot writes an analyzer plot: a PNG of the whole recording, or a GIF
// whose frames show the analysis as the recording is heard.
func renderPlot(cmd *cobra.Command, l, r []float32) error {
	if renderOut == "" {
		return fmt.Errorf("%s needs -o", renderModel)
	}
	ext := strings.ToLower(filepath.Ext(renderOut))
	switch ext {
	case ".gif":
	case ".mp4", ".webm", ".mkv", ".mov":
		return plotVideo(l, r)
	case ".png", "":
		img, err := plotFrame(renderModel, l, r, len(l))
		if err != nil {
			return err
		}
		f, err := cmdfs.Create(runCtx, renderOut)
		if err != nil {
			return err
		}
		defer f.Close() //nolint:errcheck // the encode error below is the one that matters
		return png.Encode(f, captioned(img, 0))
	default:
		return fmt.Errorf("%s: %s is drawn as .png, or .gif or a video for an animation", ext, renderModel)
	}
	frames := renderFrames
	if !cmd.Flags().Changed("frames") {
		frames = int(float64(len(l)) / renderSampleRate * float64(renderFPS))
	}
	start := plotMinSamples(renderModel)
	if len(l) < start {
		_, err := plotFrame(renderModel, l, r, len(l))
		return err
	}
	frames = max(frames, 1)
	imgs := make([]*image.RGBA, 0, frames)
	for i := range frames {
		end := len(l)
		if frames > 1 {
			end = start + (len(l)-start)*i/(frames-1)
		}
		img, err := plotFrame(renderModel, l, r, end)
		if err != nil {
			return err
		}
		imgs = append(imgs, captioned(img, i))
	}
	f, err := cmdfs.Create(runCtx, renderOut)
	if err != nil {
		return err
	}
	defer f.Close() //nolint:errcheck // the encode error below is the one that matters
	return gifenc.EncodeRGBA(f, imgs, max(int(math.Round(100/float64(renderFPS))), 1))
}

// videoFrames is how many frames a video of n samples has at --fps, or
// --frames of them when that is fewer, and the samples those frames stand
// for: the soundtrack is cut where the picture ends.
func videoFrames(n int) (frames, samples int) {
	frames = int(math.Ceil(float64(n) * float64(renderFPS) / renderSampleRate))
	if renderFrames > 0 && renderFrames < frames {
		frames = renderFrames
	}
	return frames, min(n, frames*renderSampleRate/renderFPS)
}

// frameEnd is the sample frame i of a video ends at: the picture shows the
// window of the signal up to the moment it is on screen, so it is the sound
// heard with it.
func frameEnd(i, need, n int) int {
	return min(max(need, (i+1)*renderSampleRate/renderFPS), n)
}

// audioVideo writes an embedding of a signal as a video with the signal as
// its soundtrack, frames drawn on every core.
func audioVideo(l, r []float32, need int, o attractor.AudioOptions) error {
	if renderCrop {
		return fmt.Errorf("--crop frames a GIF from all its frames at once; a video is written as it is drawn (camera-zoom on the rack frames it)")
	}
	n, keep := videoFrames(len(l))
	l, r = l[:keep], r[:keep]
	// Framed alike throughout, by frames sampled through the signal: every
	// frame's points held at once would be the whole recording's worth.
	var fit [][3]float64
	k := min(n, 64)
	for j := range k {
		f, _ := attractor.AudioFigure(renderModel, l, r, frameEnd(j*(n-1)/max(k-1, 1), need, len(l)), o)
		fit = append(fit, f.Points...)
	}
	views := frameViews(n)
	return rgbaVideo(renderOut, n, func(i int) *image.RGBA {
		fig, _ := attractor.AudioFigure(renderModel, l, r, frameEnd(i, need, len(l)), o)
		d := drawOptions()
		a := views[i]
		d.View.AngleX, d.View.AngleY, d.View.AngleZ = a[0], a[1], a[2]
		d.Fit = fit
		return attractor.DrawFigure(fig, 0, len(fig.Points), d)
	}, l, r)
}

// plotVideo writes an analyzer plot as a video of the recording being
// analyzed, with the recording as its soundtrack.
func plotVideo(l, r []float32) error {
	start := plotMinSamples(renderModel)
	if len(l) < start {
		_, err := plotFrame(renderModel, l, r, len(l))
		return err
	}
	n, keep := videoFrames(len(l))
	l, r = l[:keep], r[:keep]
	return rgbaVideo(renderOut, n, func(i int) *image.RGBA {
		img, err := plotFrame(renderModel, l, r, frameEnd(i, start, len(l)))
		if err != nil {
			return image.NewRGBA(image.Rect(0, 0, renderW, renderH))
		}
		return img
	}, l, r)
}
