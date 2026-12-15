package videoout

import "strings"

// pipewireNodeDefault is the PipeWire node's name when --video-out is a bare
// "pipewire".
const pipewireNodeDefault = "chaosrack"

// pipewireTarget reports whether target asks for a PipeWire stream, pipewire
// or pipewire:NAME, and the node's name.
func pipewireTarget(target string) (string, bool) {
	if target == "pipewire" {
		return pipewireNodeDefault, true
	}
	name, ok := strings.CutPrefix(target, "pipewire:")
	if !ok {
		return "", false
	}
	if name == "" {
		name = pipewireNodeDefault
	}
	return name, true
}

// pipewireLayout is a pixel layout a PipeWire consumer may ask for.
type pipewireLayout int

// The layouts offered, the first preferred.
const (
	pipewireLayoutNone pipewireLayout = iota
	pipewireLayoutBGRx                // SPA_VIDEO_FORMAT_BGRx, four bytes a pixel
	pipewireLayoutRGBx                // SPA_VIDEO_FORMAT_RGBx
	pipewireLayoutRGB                 // SPA_VIDEO_FORMAT_RGB, three bytes a pixel
	pipewireLayoutYUY2                // SPA_VIDEO_FORMAT_YUY2, packed 4:2:2
)

// pipewirePack is rgb, w by h at three bytes a pixel, in layout l, rows
// stride bytes apart: nothing before a consumer has chosen a layout.
func pipewirePack(dst, rgb []byte, w, h, stride int, l pipewireLayout) []byte {
	if l == pipewireLayoutNone || stride <= 0 {
		return dst[:0]
	}
	dst = grow(dst, stride*h)
	if l == pipewireLayoutYUY2 {
		packed := yuyv(nil, rgb, w, h)
		for y := range h {
			copy(dst[stride*y:], packed[2*w*y:2*w*(y+1)])
		}
		return dst
	}
	for y := range h {
		src, out := rgb[3*w*y:3*w*(y+1)], dst[stride*y:]
		for x := range w {
			r, g, b := src[3*x], src[3*x+1], src[3*x+2]
			switch l {
			case pipewireLayoutRGB:
				out[3*x], out[3*x+1], out[3*x+2] = r, g, b
			case pipewireLayoutRGBx:
				out[4*x], out[4*x+1], out[4*x+2], out[4*x+3] = r, g, b, 255
			default:
				out[4*x], out[4*x+1], out[4*x+2], out[4*x+3] = b, g, r, 255
			}
		}
	}
	return dst
}
