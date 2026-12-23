//go:build js

package subcmds

import (
	"image"

	"github.com/spf13/cobra"
)

// In the page the caption's font would only weigh the module down: render
// writes none there.

func captionFlags(*cobra.Command) {}

func captionSetUp() error { return nil }

func captioned(img *image.RGBA, _ int) *image.RGBA { return img }
