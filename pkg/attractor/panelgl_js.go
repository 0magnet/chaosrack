//go:build js && wasm && !canvasonly

package attractor

import (
	"image"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/panelatlas"
)

// The bank's knobs drawn by the GPU.
//
// A bank position is a knob cap and a ring of LEDs (panel.css, "THE LED
// RING"), and the panel has a hundred and fifty of them. As elements they are
// a cap with a gradient and three shadows, a fine-trim cap, and 21 or 24 LEDs
// each with a shadow of its own, and the browser paints every one again when
// it changes. audioprism-go measured 300 knobs like these moving every frame
// at under 1 fps as elements and at 60 fps drawn from one texture in one
// draw call (its README, Benchmark).
//
// So they are drawn here, in one WebGL canvas laid over the panel, from a
// sheet of sprites (panelatlas.Sheet) drawn once from the parts' own
// computed styles at the screen's pixel ratio. The elements stay, for
// layout, input, titles, accessibility and the tests. On the knobs this
// layer draws, "[data-gl]" rules in panel.css put the cap at opacity 0 and
// have the dial skip its contents.
// The JavaScript measures and draws, as fastdom_js.go's passes do, and Go
// draws the sprites. Nothing is drawn until something changes.
//
// ?panelgl=off in the page's address leaves the knobs to the browser, and so
// does ?parts, the parts catalog.

// panelGLSheet is the sprites the layer draws from, built as it asks.
var panelGLSheet = panelatlas.SheetNew()

// panelGLRect is r as the four numbers the layer reads a sprite from.
func panelGLRect(out []any, r image.Rectangle) []any {
	return append(out, r.Min.X, r.Min.Y, r.Dx(), r.Dy())
}

// panelGLStart puts the GPU layer over the panel. Where the page has no
// WebGL, or ?panelgl=off asks for none, the knobs stay the browser's.
func panelGLStart() {
	sheet := js.Global().Get("Object").New()
	sheet.Set("round", js.FuncOf(func(_ js.Value, a []js.Value) any {
		img, err := panelatlas.Round{
			Diameter:        a[3].Float(),
			Border:          a[4].Float(),
			BorderColor:     a[5].String(),
			BackgroundColor: a[6].String(),
			BackgroundImage: a[7].String(),
			BoxShadow:       a[8].String(),
		}.Draw(a[0].Float(), a[1].Float(), a[2].Float())
		if err != nil {
			js.Global().Get("console").Call("warn", "panelgl: "+err.Error())
			return nil
		}
		return js.ValueOf(panelGLRect(nil, panelGLSheet.Add(img)))
	}))
	sheet.Set("roundSide", js.FuncOf(func(_ js.Value, a []js.Value) any {
		side, err := panelatlas.Round{Diameter: a[1].Float(), BoxShadow: a[2].String()}.Side(a[0].Float())
		if err != nil {
			js.Global().Get("console").Call("warn", "panelgl: "+err.Error())
		}
		return side
	}))
	sheet.Set("led", js.FuncOf(func(_ js.Value, a []js.Value) any {
		m := panelatlas.LED{Diameter: a[3].Float(), Band: a[4].Float(), GlowBlur: a[5].Float()}.Draw(a[0].Float(), a[1].Float(), a[2].Float())
		var out []any
		for _, img := range []*image.RGBA{m.Dot, m.Band, m.Glow} {
			out = panelGLRect(out, panelGLSheet.Add(img))
		}
		return js.ValueOf(out)
	}))
	sheet.Set("glyph", js.FuncOf(func(_ js.Value, a []js.Value) any {
		r := ' '
		for _, c := range a[3].String() {
			r = c
			break
		}
		m := panelatlas.DotGlyph{Rune: r, Pitch: a[4].Float(), GlowDeviation: a[5].Float()}.Draw(a[0].Float(), a[1].Float(), a[2].Float())
		var out []any
		for _, img := range []*image.RGBA{m.Lit, m.Glow, m.Dark} {
			out = panelGLRect(out, panelGLSheet.Add(img))
		}
		return js.ValueOf(append(out, m.Margin, m.Blank))
	}))
	sheet.Set("dotPaths", js.FuncOf(func(_ js.Value, a []js.Value) any {
		lit, dark := dotPaths(a[0].String(), a[1].Bool(), a[2].Int())
		return js.ValueOf([]any{lit, dark})
	}))
	sheet.Set("pixels", js.FuncOf(func(js.Value, []js.Value) any {
		img := panelGLSheet.Image
		h := max(1, panelGLSheet.Height())
		n := img.Stride * h
		px := js.Global().Get("Uint8Array").New(n)
		js.CopyBytesToJS(px, img.Pix[:n])
		out := js.Global().Get("Object").New()
		out.Set("width", img.Bounds().Dx())
		out.Set("height", h)
		out.Set("pixels", px)
		return out
	}))
	sheet.Set("reset", js.FuncOf(func(js.Value, []js.Value) any {
		panelGLSheet = panelatlas.SheetNew()
		return nil
	}))
	layer := js.Global().Call("eval", panelGLSource).Invoke(sheet)
	js.Global().Set("chaosrackPanelGL", layer)
	if layer.Truthy() {
		panelGLText = layer.Get("text")
	}
}

// panelGLText hands a dot display's words to the layer, which answers
// whether it draws that display. Undefined until the layer starts.
var panelGLText js.Value

// panelGLWrote is whether the layer took text for display win: one call
// across, where writing the paths was eight and a restyle.
func panelGLWrote(win js.Value, text string) bool {
	return panelGLText.Truthy() && panelGLText.Invoke(win, text).Bool()
}
