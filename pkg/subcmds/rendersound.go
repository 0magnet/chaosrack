package subcmds

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/cmdfs"
	"github.com/0magnet/chaosrack/pkg/gifenc"
)

// `chaosrack render` for the models that remember what they have heard
// (attractor.SoundFigure): the signal is played to one frame after frame, and
// a still is its last moment.

// soundStep is the longest stretch of signal a figure hears at once.
const soundStep = renderSampleRate / 60

// soundFigurePlay plays l and r to a figure as `end` samples have gone by,
// from the sample from.
func soundFigurePlay(f attractor.SoundFigure, l, r []float32, from, end int) attractor.Figure {
	var fig attractor.Figure
	for from < end {
		to := min(from+soundStep, end)
		f.Hear([4][]float32{l[from:to], r[from:to]}, renderSampleRate)
		fig = f.FigureNext(float64(to-from) / renderSampleRate)
		from = to
	}
	return fig
}

// soundFigureFrames are n figures over the first keep samples of l and r.
func soundFigureFrames(f attractor.SoundFigure, l, r []float32, n, keep int) []attractor.Figure {
	figs := make([]attractor.Figure, n)
	at := 0
	for i := range figs {
		end := max(keep*(i+1)/n, at+1)
		figs[i] = soundFigurePlay(f, l, r, at, min(end, keep))
		if s := figs[i].Surface; s != nil {
			figs[i].Surface = s.Copy() // the model draws the next frame on this one
		}
		if figs[i].Lights != nil { // and the beam's path likewise
			figs[i].Points, figs[i].Ages, figs[i].Lights = slices.Clone(figs[i].Points), slices.Clone(figs[i].Ages), slices.Clone(figs[i].Lights)
		}
		at = min(end, keep-1)
	}
	return figs
}

// axesOf is the sphere of radius reach, as points to frame a figure to.
func axesOf(reach float64) [][3]float64 {
	return [][3]float64{{reach, 0, 0}, {-reach, 0, 0}, {0, reach, 0}, {0, -reach, 0}, {0, 0, reach}, {0, 0, -reach}}
}

// renderSoundFigure writes renderModel, one of attractor.SoundFigures.
func renderSoundFigure(cmd *cobra.Command, l, r []float32) error {
	f := attractor.NewSoundFigure(renderModel)
	attractor.FigureSettle(f)
	if len(l) == 0 {
		return fmt.Errorf("%s needs a signal", renderModel)
	}
	if renderOut == "" {
		return fmt.Errorf("%s needs -o", renderModel)
	}
	if m := attractor.ModelOf(renderModel); (m.FaceOn || m.Opens.Links) && !cmd.Flags().Changed("angle") {
		pose, _ := attractor.OpeningPose(m.Key, attractor.OpeningFlat(m.Key, attractor.KnobDefault))
		renderSpin = pose[:]
	}
	attractor.FigureSeenFrom(f, drawOptions().View.Rows(), [3]float64{})
	ext := strings.ToLower(filepath.Ext(renderOut))
	if ext != ".gif" && !isVideo(renderOut) {
		if renderFrames > 1 {
			return fmt.Errorf("%s: %s is animated as a .gif or a video (.mp4, .webm, .mkv, .mov)", ext, renderModel)
		}
		return writeSoundFigure(renderOut, soundFigurePlay(f, l, r, 0, len(l)), f.Reach())
	}
	n, keep := videoFrames(len(l))
	if ext == ".gif" && cmd.Flags().Changed("frames") {
		n, keep = max(renderFrames, 1), len(l)
	}
	figs := soundFigureFrames(f, l, r, n, keep)
	views := frameViews(n)
	draw := func(i int) *image.RGBA {
		d := drawOptions()
		a := views[i]
		d.View.AngleX, d.View.AngleY, d.View.AngleZ = a[0], a[1], a[2]
		d.Fit = axesOf(f.Reach())
		return attractor.DrawFigure(figs[i], 0, len(figs[i].Points), d)
	}
	if ext != ".gif" {
		if renderCrop {
			return fmt.Errorf("--crop frames a GIF from all its frames at once; a video is written as it is drawn")
		}
		return rgbaVideo(renderOut, n, draw, l[:keep], r[:keep])
	}
	imgs := make([]*image.RGBA, n)
	for i := range imgs {
		imgs[i] = draw(i)
	}
	file, err := cmdfs.Create(runCtx, renderOut)
	if err != nil {
		return err
	}
	defer file.Close() //nolint:errcheck // the encode error below is the one that matters
	return gifenc.EncodeRGBA(file, framesOf(imgs), max(int(math.Round(100/float64(renderFPS))), 1))
}

// soundFigureModel reports whether key is one of attractor.SoundFigures.
func soundFigureModel(key string) bool { return slices.Contains(attractor.SoundFigures, key) }

// writeSoundFigure writes a still of fig, framed to the reach of its model.
func writeSoundFigure(name string, fig attractor.Figure, reach float64) error {
	d := drawOptions()
	d.Fit = axesOf(reach)
	picture := func() *image.RGBA { return stillOf(attractor.DrawFigure(fig, 0, len(fig.Points), d)) }
	ext := strings.ToLower(filepath.Ext(name))
	var encode func(io.Writer) error
	switch ext {
	case ".svg":
		if fig.Kind != attractor.FigurePath {
			return fmt.Errorf(".svg: %s is a surface; use .png or .jpg", renderModel)
		}
		if fig.Lights != nil {
			return fmt.Errorf(".svg: %s is a beam that is dimmed on its way, and a polyline is not; use .png or .jpg", renderModel)
		}
		return cmdfs.WriteFile(runCtx, name, []byte(svgOf(fig.Points)), 0o600)
	case ".jpg", ".jpeg":
		encode = func(w io.Writer) error { return jpeg.Encode(w, picture(), &jpeg.Options{Quality: 90}) }
	case ".png", "":
		encode = func(w io.Writer) error { return png.Encode(w, picture()) }
	default:
		return fmt.Errorf("%s: unknown format — use .png, .jpg or .svg", ext)
	}
	f, err := cmdfs.Create(runCtx, name)
	if err != nil {
		return err
	}
	defer f.Close() //nolint:errcheck // the encode error below is the one that matters
	return encode(f)
}

// renderSilentHelp is the help's line on the models that notes light, but for
// the Played String, which it has another for.
func renderSilentHelp() string {
	var keys []string
	for _, key := range attractor.SoundFigures {
		if m := attractor.ModelOf(key); m.Silent && m.Sound && key != "string" {
			keys = append(keys, key)
		}
	}
	last := len(keys) - 1
	line, out := "-", ""
	for _, w := range strings.Fields(strings.Join(keys[:last], ", ") + " and " + keys[last] + " are drawn with no signal at all, and with one its notes light them.") {
		if len(line)+1+len(w) > 78 {
			out, line = out+line+"\n", " "
		}
		line += " " + w
	}
	return out + line
}
