//go:build js && wasm && !canvasonly

package attractor

import (
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/songdeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The camera on the page (docs/camera.md): CAM asks the browser for the
// camera, or plays a video or picture dropped on the page or named with
// ?camera=, and the rack reads it as a texture (BEHIND, SKIN, the trace's
// cam source, a shader's image inputs) and as pixels (the Rutt-Etra
// model, the camera's modulation sources). Off as the page opens, so
// nothing watches the room until asked.

// camSwitch is CAM's id.
const camSwitch = "cam-sw"

// camUnit is the texture unit the camera is bound to for the trace.
const camUnit = 3

// The size the camera's pixels are read at, for the scan and the measures.
const (
	camReadW = 256
	camReadH = 192
)

// webcam is CAM's state.
type webcam struct {
	on      bool
	failed  bool     // CAM went off as the camera could not be read, and the page said why
	media   js.Value // the <video> or <img> the picture comes from
	stream  js.Value // the camera's MediaStream, while it is the source
	fileURL string   // a dropped or linked file's URL, while it is the source
	still   bool     // media is a picture, not a video

	tex   js.Value
	texAt float64 // the frame the texture was last filled in

	read     js.Value // a 2D canvas the pixels are read from
	readCtx  js.Value
	readAt   float64
	frame    *videoin.Frame
	frameSeq uint64

	meter  videoin.Meter
	meas   videoin.Measures
	measAt float64

	test   *videoin.Frame // the test picture, with no camera
	testAt float64

	bg webcamBackdrop
}

var cam webcam

// camBoot wires CAM, the drop of a video or a picture, ?camera= and the
// console's rackcamera(url).
func camBoot() {
	wireSwitch(camSwitch, func(on bool) { cam.set(on) })
	files := func(e js.Value) (js.Value, bool) {
		dt := e.Get("dataTransfer")
		if !dt.Truthy() || !dt.Get("types").Call("includes", "Files").Bool() {
			return js.Value{}, false
		}
		f := dt.Get("files").Index(0)
		if !f.Truthy() {
			return js.Value{}, false
		}
		t := f.Get("type").String()
		if songdeck.Song(f.Get("name").String(), t) {
			return f, false // the Radio's, though a browser may call an ogg a video
		}
		return f, strings.HasPrefix(t, "video/") || strings.HasPrefix(t, "image/")
	}
	dom.Doc.Call("addEventListener", "drop", js.FuncOf(func(_ js.Value, a []js.Value) any {
		f, ok := files(a[0])
		if !ok {
			return nil
		}
		a[0].Call("preventDefault")
		cam.fileSet(js.Global().Get("URL").Call("createObjectURL", f).String(), strings.HasPrefix(f.Get("type").String(), "image/"))
		return nil
	}))
	js.Global().Set("rackcamera", js.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) > 0 && a[0].Type() == js.TypeString {
			if u := a[0].String(); u != "" {
				cam.fileSet(u, camStillName(u))
			} else {
				setSwitch(camSwitch, false)
			}
		}
		return cam.on
	}))
	if u := queryParam("camera"); u != "" {
		cam.fileSet(u, camStillName(u))
	}
}

// camStillName reports whether a URL names a picture rather than a video.
func camStillName(u string) bool {
	u = strings.ToLower(u)
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".gif", ".webp"} {
		if strings.HasSuffix(u, ext) {
			return true
		}
	}
	return false
}

// set is CAM: on, the camera, or the file given last; off, nothing.
func (c *webcam) set(on bool) {
	if on == c.on {
		return
	}
	c.on = on
	c.failed = false
	if !on {
		c.fileURL = ""
		c.release()
		return
	}
	if c.fileURL != "" {
		c.mediaStart()
		return
	}
	nav := js.Global().Get("navigator").Get("mediaDevices")
	if !nav.Truthy() || !nav.Get("getUserMedia").Truthy() {
		c.fail("this browser gives the page no camera")
		return
	}
	want := js.ValueOf(map[string]any{
		"audio": false,
		"video": map[string]any{
			"width":     map[string]any{"ideal": videoin.WidthMax},
			"height":    map[string]any{"ideal": videoin.HeightMax},
			"frameRate": map[string]any{"ideal": videoin.FPS},
		},
	})
	var then, catch js.Func
	then = js.FuncOf(func(_ js.Value, a []js.Value) any {
		then.Release()
		catch.Release()
		if !c.on {
			camStreamStop(a[0])
			return nil
		}
		c.stream = a[0]
		c.mediaStart()
		return nil
	})
	catch = js.FuncOf(func(_ js.Value, a []js.Value) any {
		then.Release()
		catch.Release()
		reason := "refused"
		if len(a) > 0 && a[0].Truthy() {
			if m := a[0].Get("message"); m.Truthy() && m.String() != "" {
				reason = m.String()
			} else if n := a[0].Get("name"); n.Truthy() {
				reason = n.String()
			}
		}
		c.fail(reason)
		return nil
	})
	nav.Call("getUserMedia", want).Call("then", then).Call("catch", catch)
}

// fileSet makes a video or picture at url the camera, and CAM on.
func (c *webcam) fileSet(url string, still bool) {
	if c.on {
		c.release()
		c.on = false
	}
	c.fileURL, c.still = url, still
	setSwitch(camSwitch, true)
	if !c.on { // the switch was on already, so its change did not fire
		c.set(true)
	}
}

// mediaStart plays the stream or the file into a media element of its own.
func (c *webcam) mediaStart() {
	if c.still {
		img := dom.Doc.Call("createElement", "img")
		img.Set("crossOrigin", "anonymous")
		img.Set("src", c.fileURL)
		c.media = img
		return
	}
	v := dom.Doc.Call("createElement", "video")
	v.Set("muted", true)
	v.Set("playsInline", true)
	v.Set("autoplay", true)
	v.Set("crossOrigin", "anonymous")
	if c.stream.Truthy() {
		v.Set("srcObject", c.stream)
	} else {
		v.Set("loop", true)
		v.Set("src", c.fileURL)
	}
	c.media = v
	if p := v.Call("play"); p.Truthy() && p.Get("catch").Truthy() {
		var catch js.Func
		catch = js.FuncOf(func(_ js.Value, a []js.Value) any {
			catch.Release()
			if c.media.Equal(v) && c.stream.IsUndefined() {
				c.fail("the video does not play")
			}
			return nil
		})
		p.Call("catch", catch)
	}
}

// fail says why the camera is not there and puts CAM back off.
func (c *webcam) fail(why string) {
	aud.showAudioStatus("Camera unavailable: " + why + ". CAM is off again.")
	c.failed = true
	c.fileURL = ""
	setSwitch(camSwitch, false)
	c.on = false
	c.release()
}

// release stops the camera and lets the file go.
func (c *webcam) release() {
	if c.stream.Truthy() {
		camStreamStop(c.stream)
	}
	if c.media.Truthy() {
		if !c.still {
			c.media.Call("pause")
			c.media.Set("srcObject", js.Null())
		}
		c.media.Call("removeAttribute", "src")
	}
	c.stream, c.media = js.Undefined(), js.Undefined()
	c.frame, c.texAt, c.readAt = nil, 0, 0
}

func camStreamStop(s js.Value) {
	tracks := s.Call("getTracks")
	for i := range tracks.Length() {
		tracks.Index(i).Call("stop")
	}
}

// ready reports whether the camera has a picture to give.
func (c *webcam) ready() bool {
	if !c.on || !c.media.Truthy() {
		return false
	}
	if c.still {
		return c.media.Get("complete").Bool() && c.media.Get("naturalWidth").Int() > 0
	}
	return c.media.Get("readyState").Int() >= 2 && c.media.Get("videoWidth").Int() > 0
}

// size is the picture's size, 0 before there is one.
func (c *webcam) size() (int, int) {
	if !c.ready() {
		return 0, 0
	}
	if c.still {
		return c.media.Get("naturalWidth").Int(), c.media.Get("naturalHeight").Int()
	}
	return c.media.Get("videoWidth").Int(), c.media.Get("videoHeight").Int()
}

// texture is the camera as a texture, its row 0 the picture's bottom,
// filled once a frame; false while there is no picture.
func (c *webcam) texture() (js.Value, bool) {
	if !c.ready() {
		return js.Undefined(), false
	}
	if c.texAt != frameNowMs || !c.tex.Truthy() {
		uploadCanvasTexture(&c.tex, c.media)
		c.texAt = frameNowMs
	}
	return c.tex, true
}

// offSay tells what wants the camera, while there is none, how to get it.
func (c *webcam) offSay(what string) {
	if c.on || c.failed {
		return
	}
	aud.showAudioStatus(what + " shows the camera: turn CAM on (Console, Video).")
}
