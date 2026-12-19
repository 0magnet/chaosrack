package scene

import (
	"encoding/hex"
	"fmt"
	"image/color"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// ShownLayer is the layer a host that draws one model at a time shows, as
// the page does: the least faded, the topmost of those alike, or -1 when
// every layer is faded out.
func ShownLayer(layers []scenekit.Layer) int {
	shown, least := -1, 1.0
	for i, ly := range layers {
		if f := min(max(ly.Fade, 0), 1); f < 1 && f <= least {
			shown, least = i, f
		}
	}
	return shown
}

// ControlValue is a scene's value for a control as --set takes it.
func ControlValue(v any) (string, error) {
	switch x := v.(type) {
	case string:
		return x, nil
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64), nil
	case bool:
		if x {
			return "1", nil
		}
		return "0", nil
	}
	return "", fmt.Errorf("%v is not a number, a name or a switch", v)
}

// parseColor is #rrggbb, black when empty.
func parseColor(s string) (color.RGBA, error) {
	c := color.RGBA{A: 255}
	if s == "" {
		return c, nil
	}
	if len(s) != 7 || s[0] != '#' {
		return c, fmt.Errorf("%q is not #rrggbb", s)
	}
	rgb, err := hex.DecodeString(s[1:])
	if err != nil {
		return c, fmt.Errorf("%q is not #rrggbb", s)
	}
	c.R, c.G, c.B = rgb[0], rgb[1], rgb[2]
	return c, nil
}
