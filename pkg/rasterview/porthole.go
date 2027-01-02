package rasterview

import (
	"image"

	"github.com/0magnet/chaosrack/pkg/linedraw"
)

// SourceMask is the source that colors a figure red where its front half is and, with
// BackNegative, green where the other is, with how near it is in blue: what a picture is to
// show through.
const SourceMask = linedraw.MaskSource

// PortholeDraw has dst show the camera's picture where mask, drawn with SourceMask, is lit:
// as it is through the red, and its negative through the green. at is the frame that the
// picture is behind. The rest of dst is left alone.
func (g *Gradient) PortholeDraw(dst, mask *image.RGBA, at image.Rectangle) {
	w, h := at.Dx(), at.Dy()
	if g.Camera == nil || g.Camera.Rect.Empty() || w <= 0 || h <= 0 {
		return
	}
	columns, rows := make([]int, w), make([]int, h)
	for x := range columns {
		columns[x] = g.cameraBehind(float64(x)+0.5, 0, w, h).X
	}
	for y := range rows {
		rows[y] = g.cameraBehind(0, float64(y)+0.5, w, h).Y
	}
	for y, row := range rows {
		lit := mask.Pix[mask.PixOffset(at.Min.X, at.Min.Y+y):]
		out := dst.Pix[dst.PixOffset(at.Min.X, at.Min.Y+y):]
		for x, column := range columns {
			front, back := uint32(lit[4*x]), uint32(lit[4*x+1])
			if front|back == 0 {
				continue
			}
			back = back * (255 - front) / 255
			dark := 255 - min(front+back, 255)
			from := g.Camera.Pix[g.Camera.PixOffset(column, row):][:3]
			for k, v := range from {
				c := uint32(v)
				out[4*x+k] = uint8((c*front + (255-c)*back + uint32(out[4*x+k])*dark) / 255) //nolint:gosec // a mean of bytes
			}
			out[4*x+3] = 255
		}
	}
}

// cameraBehind is the place in the camera's picture behind x, y of a frame w by h.
func (g *Gradient) cameraBehind(x, y float64, w, h int) image.Point {
	if f := g.CameraFit; f != nil && f.Screen {
		x, y = f.screenAt(x, y, w, h)
	}
	return cameraPlace(g.Camera, x, y, w, h)
}
