//go:build !js

package subcmds

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/rackmcp"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// --caption writes over the picture as an agent's caption_set does over the
// scene: the same letters on the same band.

var (
	renderCaptionArgs rackmcp.CaptionSetArgs
	renderCaption     racklink.Caption
	captionPainter    rackhost.CaptionPainter
)

func captionFlags(renderCmd *cobra.Command) {
	a := &renderCaptionArgs
	renderCmd.Flags().StringVar(&a.Text, "caption", "", "write this over the picture, in large letters on a dark band, up to 280 characters (not in an .svg)")
	renderCmd.Flags().StringVar(&a.Position, "caption-position", "bottom", "where --caption goes: bottom, top or middle")
	renderCmd.Flags().Float64Var(&a.Size, "caption-size", 1, "the height of --caption's letters as a multiple of the usual, 0.5 to 3")
	renderCmd.Flags().Float64Var(&a.Seconds, "caption-seconds", 0, "in an animation, how long --caption shows before it fades (0 = to the end)")
}

// captionSetUp reads the caption flags.
func captionSetUp() (err error) {
	if renderCaption, err = rackmcp.CaptionOf(renderCaptionArgs); err != nil {
		return fmt.Errorf("--caption: %w", err)
	}
	if renderCaption.Text != "" && strings.EqualFold(filepath.Ext(renderOut), ".svg") {
		return errors.New("--caption is written on pictures, not in an .svg")
	}
	return nil
}

// captionedRGB is frame i, rgb24 pixels, with the caption on it: a copy, since
// the frame may still be read for the next.
func captionedRGB(px []byte, w, h, i int) []byte {
	if renderCaption.Text == "" {
		return px
	}
	m := &rackpic.Image{W: w, H: h, Px: bytes.Clone(px)}
	captionPainter.Paint(m, renderCaption, float64(i)/float64(renderFPS))
	return m.Px
}

// captioned is frame i with the caption on it.
func captioned(img *image.RGBA, i int) *image.RGBA {
	if renderCaption.Text == "" {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	px := make([]byte, 0, 3*w*h)
	for y := range h {
		row := img.Pix[y*img.Stride:]
		for x := range w {
			px = append(px, row[4*x], row[4*x+1], row[4*x+2])
		}
	}
	return rgbaOf(captionedRGB(px, w, h, i), w, h)
}
