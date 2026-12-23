package scene

import (
	"fmt"
	"unicode/utf8"

	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// CaptionOf is a scene's caption as the racks draw one, and how far it is
// faded out, 0 to 1. A nil one has no text.
func CaptionOf(c *scenekit.Caption) (shown racklink.Caption, fade float64, err error) {
	if c == nil {
		return shown, 1, nil
	}
	if n := utf8.RuneCountInString(c.Text); n > scenekit.CaptionMost {
		return shown, 1, fmt.Errorf("%d characters, more than %d", n, scenekit.CaptionMost)
	}
	switch c.Position {
	case "", scenekit.CaptionBottom, scenekit.CaptionTop, scenekit.CaptionMiddle:
	default:
		return shown, 1, fmt.Errorf("position %q is not bottom, top or middle", c.Position)
	}
	size := c.Size
	if size <= 0 {
		size = 1
	}
	return racklink.Caption{Text: c.Text, Position: c.Position, Size: size}, min(max(c.Fade, 0), 1), nil
}
