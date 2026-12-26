//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/flamecard"
	"github.com/0magnet/chaosrack/pkg/glctx"
)

// flameCards makes the page's flames on the graphics card, once one is looked at.
// Where the card cannot count in floats, card stays nil and the page makes them
// itself, as the native rack does (flame.Live).
var flameCards struct {
	card  *flamecard.Card
	tried bool
}

// flameTexture is f's picture from the card, for the view being drawn.
func flameTexture(f *flamePicture) (texture js.Value, ok bool) {
	c := &flameCards
	if !c.tried {
		c.tried, c.card = true, flamecard.New(glctx.GL)
	}
	if c.card == nil {
		f.CellAt(viewPass + 1)
		return js.Undefined(), false
	}
	return c.card.Show(viewPass+1, f.shape, f.lightOf(surfaceGradient()), frameNowMs), true
}

// flameDraw draws f's picture on its sheet, over what is there already.
func flameDraw(f *flamePicture, sheet js.Value, faces int) bool {
	texture, ok := flameTexture(f)
	if !ok {
		return false
	}
	gl, t := glctx.GL, &glctx.Types
	gl.Call("enable", t.Blend)
	gl.Call("blendFunc", t.One, t.OneMinusSrcAlpha)
	texp.drawTexturedMesh(sheet, faces, texture, 0)
	gl.Call("blendFunc", t.SrcAlpha, t.OneMinusSrcAlpha)
	gl.Call("disable", t.Blend)
	return true
}
