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

// panelCanvasCSS hides what the canvases show. Nothing eases to a new look,
// as its picture is read once, when it changes.
const panelCanvasCSS = `
.panel-canvas{position:absolute;left:0;top:0;width:0;height:0;pointer-events:none;}
.panel-canvas canvas{position:absolute;left:0;top:0;transform-origin:0 0;display:block;pointer-events:none;will-change:transform;}
.panel-drawn .rack-frame{opacity:0;}
.panel-caret{position:fixed;z-index:2147483000;pointer-events:none;}
.panel-selection{opacity:.4;}
.panel-list{position:fixed;inset:0;z-index:2147483001;touch-action:none;}
.panel-list>canvas{position:absolute;box-shadow:0 4px 24px #000;}
.rack-frame *,.rack-frame *::before,.rack-frame *::after{transition:none!important;animation:none!important;}
`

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
