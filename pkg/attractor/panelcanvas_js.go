//go:build js && wasm && hybrid

package attractor

import (
	_ "embed" // the page's half
	"image"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The panel drawn on canvases, for /hybrid/ (docs/hybrid.md): painted by the
// canvas-only rack's painter from a picture of the panel's own elements, which
// stay where they are at opacity 0. The browser then paints none of them, and
// every hand, list, field and shortcut of the page is as it is on /.

//go:embed panelcanvas.js
var panelCanvasSource string

//go:embed panelcaret.js
var panelCaretSource string

//go:embed panelcanvas.css
var panelCanvasCSS string

// panelSheet paints the panel. It is nil until the panel was read once.
var panelSheet *rackcanvas.Sheet

// panelRead reads what changed in the panel, and answers the rectangles to
// paint again as x, y, w, h after one another, true for all of it, or null.
func panelRead() any {
	collector := js.Global().Get("__rackpaint")
	if panelSheet == nil {
		pic, err := rackpic.ParsePicture(collector.Call("picture").String())
		if err != nil {
			return panelCanvasProblem(err)
		}
		if panelSheet, err = rackcanvas.SheetNew(pic); err != nil {
			return panelCanvasProblem(err)
		}
		return true
	}
	patch, err := rackpic.ParsePatch(collector.Call("changes", collector.Get("gen")).String())
	if err != nil {
		return panelCanvasProblem(err)
	}
	rects, whole := panelSheet.PatchTake(patch)
	if whole {
		return true
	}
	out := make([]any, 0, 4*len(rects))
	for _, r := range rects {
		out = append(out, r.Min.X, r.Min.Y, r.Dx(), r.Dy())
	}
	return out
}

// panelUnseen is what the panel looks like now that the sheet does not have,
// each as an item and how the two differ.
func panelUnseen() any {
	fresh, err := rackpic.ParsePatch(js.Global().Get("__rackpaint").Call("fresh").String())
	if err != nil {
		return panelCanvasProblem(err)
	}
	unlike := panelSheet.Unlike(fresh)
	out := make([]any, 0, len(unlike))
	for _, u := range unlike {
		out = append(out, []any{u.Item, u.Says})
	}
	return out
}

// panelCanvasProblem says once why the panel could not be read.
func panelCanvasProblem(err error) any {
	js.Global().Get("console").Call("warn", "panelcanvas: "+err.Error())
	return nil
}

// panelCanvasStart draws the panel on canvases, and reports that it does.
func panelCanvasStart() bool {
	css := dom.Doc.Call("createElement", "style")
	css.Set("textContent", panelCanvasCSS)
	dom.Doc.Get("head").Call("appendChild", css)
	js.Global().Call("eval", rackpic.PaintScript())
	sheet := js.Global().Get("Object").New()
	sheet.Set("read", js.FuncOf(func(js.Value, []js.Value) any { return panelRead() }))
	sheet.Set("scaleSet", js.FuncOf(func(_ js.Value, a []js.Value) any {
		panelSheet.ScaleSet(a[0].Float())
		size := panelSheet.Size()
		return []any{size.X, size.Y}
	}))
	sheet.Set("unseen", js.FuncOf(func(js.Value, []js.Value) any { return panelUnseen() }))
	sheet.Set("holes", js.FuncOf(func(js.Value, []js.Value) any {
		holes := panelSheet.Holes()
		out := make([]any, 0, len(holes))
		for _, h := range holes {
			out = append(out, []any{h.Item, h.Rect.Min.X, h.Rect.Min.Y, h.Rect.Dx(), h.Rect.Dy()})
		}
		return out
	}))
	sheet.Set("paintBehind", js.FuncOf(func(_ js.Value, a []js.Value) any {
		x, y := a[1].Int(), a[2].Int()
		img := panelSheet.PaintBehind(rackcanvas.SheetHole{Item: a[0].Int(), Rect: image.Rect(x, y, x+a[3].Int(), y+a[4].Int())})
		return imageDataOf(img.Pix, img.Rect.Dx())
	}))
	sheet.Set("paint", js.FuncOf(func(_ js.Value, a []js.Value) any {
		x, y := a[0].Int(), a[1].Int()
		img := panelSheet.Paint(image.Rect(x, y, x+a[2].Int(), y+a[3].Int()))
		return imageDataOf(img.Pix, img.Rect.Dx())
	}))
	js.Global().Call("eval", panelCanvasSource).Invoke(sheet, js.Global().Call("eval", panelCaretSource))
	wirePanelLists()
	return true
}

// imageDataOf is pix, rows of width pixels, as the page's ImageData.
func imageDataOf(pix []byte, width int) js.Value {
	bytes := js.Global().Get("Uint8ClampedArray").New(len(pix))
	js.CopyBytesToJS(bytes, pix)
	return js.Global().Get("ImageData").New(bytes, width)
}
