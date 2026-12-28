package ntsc

import (
	_ "embed" // the script
	"fmt"
	"strings"
)

//go:embed broadcast.js
var script string

// Script is the broadcast on a graphics card, as the body of a JavaScript function of a
// WebGL 2 context gl. It answers an object: next(texture, w, h, step) is the texture of a
// picture of w by h after a frame, by a Step, and forget() has the next be the first.
var Script = strings.NewReplacer("TAPS", scriptTaps(), "DECODE", scriptDecode(), "TOP", fmt.Sprintf("%.9f", float32(fieldTop))).Replace(script)

// scriptTaps is colorTaps as GLSL has a list.
func scriptTaps() string {
	out := make([]string, len(colorTaps))
	for i, v := range colorTaps {
		out[i] = fmt.Sprintf("%.9f", v)
	}
	return strings.Join(out, ", ")
}

// scriptDecode is the sum over the receiver's color filter with its numbers written out,
// which a card is much quicker at than at finding them in a list.
func scriptDecode() string {
	var out strings.Builder
	for i := range decodeSine {
		fmt.Fprintf(&out, "c += take(n, from + %d) * vec2(%.9f, %.9f);\n", i-decodeReach, decodeSine[i], decodeCosine[i])
	}
	return out.String()
}
