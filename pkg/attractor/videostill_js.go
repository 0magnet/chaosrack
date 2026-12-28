//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// A still picture on the Video bay: a canvas in the place of a clip's element,
// painted once, so that the picture is scaled once and turned as its EXIF says.

// The ways that videoStillRead reads an address.
const (
	stillPlain = ""     // as an element does, readable
	stillAsked = "ask"  // only if its server says that it is a picture
	stillBare  = "bare" // to be seen alone
)

// videoStillRead answers an image element of what is at address once it is decoded.
// An answer that names no kind is left to the browser, which finds no SVG in one.
var videoStillRead = videoJS("address, way", `
var img = new Image(), show = function (src) { img.src = src; return img.decode().then(function () { return img; }); };
img.referrerPolicy = "no-referrer";
if (way !== "bare") img.crossOrigin = "anonymous";
if (way !== "ask") return show(address);
return fetch(address, {credentials: "omit", referrerPolicy: "no-referrer"}).then(function (r) {
  var kind = (r.headers.get("Content-Type") || "").split(";")[0].trim();
  if (!r.ok || !/^$|octet-stream$|^image\/(avif|gif|jpe?g|png|webp)$/i.test(kind)) throw new Error("no picture");
  return r.blob();
}).then(function (b) {
  var at = URL.createObjectURL(b);
  return show(at).finally(function () { URL.revokeObjectURL(at); });
});`)

// videoStillPaint has canvas be img at w by h, over black. The first frame of an
// animated one is what a canvas is given (HTML, 4.12.5.1.14).
var videoStillPaint = videoJS("canvas, img, w, h", `
canvas.width = w; canvas.height = h;
var g = canvas.getContext("2d", {alpha: false});
g.imageSmoothingQuality = "high";
g.drawImage(img, 0, 0, w, h);`)

// stillLoad reads the picture at addr, to go on the monitor in place of what is on.
func (p *videoPlayer) stillLoad(b *videoBay, addr string) {
	p.reading = true
	opened, way := p.opened, stillPlain
	switch {
	case p.bare:
		way = stillBare
	case b.playing.clip.address:
		way = stillAsked
	}
	go func() {
		img, err := scene.Await(videoStillRead(addr, way))
		if opened != p.opened {
			return
		}
		switch {
		case err == nil && img.Get("naturalWidth").Int() > 0:
			p.reading = false
			canvas := dom.Doc.Call("createElement", "canvas")
			canvas.Set("className", "video-pattern")
			b.still.wide, b.still.high = img.Get("naturalWidth").Int(), img.Get("naturalHeight").Int()
			w, h := videodeck.PictureSize(b.still.wide, b.still.high)
			videoStillPaint(canvas, img, w, h)
			p.next = canvas
			b.arrived()
		case b.playing.clip.address:
			b.addressFallsBack()
		default:
			b.failed("it does not show here")
		}
	}()
}

// stillSay says what picture is on, with what is made of a large one as the tooltip.
func (b *videoBay) stillSay() {
	size := func(w, h int) string { return strconv.Itoa(w) + "x" + strconv.Itoa(h) }
	msg := "picture " + size(b.still.wide, b.still.high)
	tip := "a still picture, on until TUNE turns"
	if w, h := videodeck.PictureSize(b.still.wide, b.still.high); w != b.still.wide {
		tip += ", worked on at " + size(w, h)
	}
	b.tellSay(msg, tip, "on")
}

// positionStart puts POS back to the start, where a picture always is.
func (b *videoBay) positionStart() {
	b.playing.from = 0
	b.position.Set("value", "0")
	knobRefresh["video-pos"]()
	b.clockShow(0)
}
