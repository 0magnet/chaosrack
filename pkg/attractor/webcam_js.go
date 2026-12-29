//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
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
	given   bool     // media is the Video bay's (video_js.go), to stop and let go of there
	pattern bool     // media is a canvas of its: a test pattern, or a still picture

	tex   js.Value
	texOf webcamShown // what it was last filled with
	texAt float64     // the frame the texture was last filled in

	read     js.Value // a 2D canvas the pixels are read from
	readCtx  js.Value
	readAt   float64
	readOf   webcamShown // what was read then
	frame    *videoin.Frame
	frameSeq uint64

	meter  videoin.Meter
	meas   videoin.Measures
	measAt float64

	test   *videoin.Frame // the test picture, with no camera
	testAt float64

	testTex, testPix js.Value           // it as a texture, and its pixels on the way there
	offAsked         map[string]float64 // what asked for a picture while there was none, and when
	testTexAt        float64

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
		return f, strings.HasPrefix(t, "image/")
	}
	dom.Doc.Call("addEventListener", "drop", js.FuncOf(func(_ js.Value, a []js.Value) any {
		if dt := a[0].Get("dataTransfer"); dt.Truthy() && len(droppedFolders(dt)) == 0 {
			clips := videosAmong(dt.Get("files"), false)
			if slices.ContainsFunc(clips, func(c videoClip) bool { return !c.picture }) && len(songsAmong(dt.Get("files"), false)) > 0 {
				setSwitch(videoSound, false) // the songs are what is heard
			}
			if video.load(clips) {
				a[0].Call("preventDefault")
				return nil
			}
		}
		f, ok := files(a[0])
		if !ok {
			return nil
		}
		a[0].Call("preventDefault")
		if f.Get("type").String() == "image/svg+xml" { // it can hold script and name other files
			video.say("no SVG pictures here", "fail")
			return nil
		}
		cam.fileSet(js.Global().Get("URL").Call("createObjectURL", f).String(), true)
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
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif"} {
		if strings.HasSuffix(u, ext) {
			return true
		}
	}
	return false
}

// set is CAM: on, the camera, or the file given last; off, nothing.
func (c *webcam) set(on bool) {
	if on == c.on || on && !rackPowered() {
		return
	}
	c.on = on
	c.failed = false
	if !on {
		given := c.given
		c.fileURL = ""
		c.release()
		if given {
			video.stop()
		}
		return
	}
	video.clear()
	if c.fileURL != "" {
		c.mediaStart()
		return
	}
	c.still = false // the picture given before is gone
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
	if c.given {
		video.clear()
	}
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
		video.cameraShown(img, "Picture")
		return
	}
	v := dom.Doc.Call("createElement", "video")
	v.Set("muted", true)
	v.Set("playsInline", true)
	v.Set("crossOrigin", "anonymous")
	if c.stream.Truthy() {
		v.Set("srcObject", c.stream)
	} else {
		v.Set("loop", true)
		v.Set("src", c.fileURL)
	}
	c.media = v
	if c.stream.Truthy() {
		video.cameraShown(v, "Camera")
	} else {
		video.cameraShown(v, "Video by its address")
	}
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
	video.cameraFailed(why)
}

// release stops the camera and lets the file go.
func (c *webcam) release() {
	if c.stream.Truthy() {
		camStreamStop(c.stream)
	}
	if c.media.Truthy() && !c.given {
		if !c.still {
			c.media.Call("pause")
			c.media.Set("srcObject", js.Null())
		}
		c.media.Call("removeAttribute", "src")
		video.cameraGone()
	}
	c.stream, c.media, c.given, c.pattern = js.Undefined(), js.Undefined(), false, false
	c.frame, c.texAt, c.readAt = nil, 0, 0
}

// give makes media, which the Video bay plays, the camera, and CAM on.
func (c *webcam) give(media js.Value) {
	c.release()
	c.media, c.given, c.still, c.fileURL = media, true, false, ""
	c.on, c.failed = true, false
	setSwitch(camSwitch, true)
}

// givePattern is give for a test pattern's canvas.
func (c *webcam) givePattern(canvas js.Value) {
	c.give(canvas)
	c.pattern = true
}

// giveStill is give for a still picture's canvas, which never changes.
func (c *webcam) giveStill(canvas js.Value) {
	c.givePattern(canvas)
	c.still = true
}

// take is the Video bay taking back what it gave, and CAM off.
func (c *webcam) take() {
	if !c.given {
		return
	}
	c.release()
	c.on = false
	setSwitch(camSwitch, false)
}

// webcamUpload fills the texture bound on gl with media, its colors premultiplied
// as a canvas of WebGL has them or as they are, and webcamPixels answers
// the pixels of media drawn w by h on ctx, null where the browser will not have
// them read. In JS, as it throws.
var (
	webcamUpload = videoJS("gl, media, premultiplied", `
gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, true);
gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, premultiplied);
try { gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, media); return true; } catch (e) { return false; }
finally { gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, false); gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, false); }`)
	webcamPixels = videoJS("ctx, media, w, h", `
try { ctx.fillRect(0, 0, w, h); ctx.drawImage(media, 0, 0, w, h); return new Uint8Array(ctx.getImageData(0, 0, w, h).data.buffer); } catch (e) { return null; }`)
)

// barred is the browser no longer letting the page read what it did.
func (c *webcam) barred() {
	c.read = js.Undefined() // it may not be read again either
	c.bar()
	video.barred()
}

// bar is the Video bay having a picture on that the page may not read: there is
// none for what reads the camera, which it has said already.
func (c *webcam) bar() {
	c.release()
	c.on = false
	setSwitch(camSwitch, false)
	c.failed = true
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
	if c.pattern {
		return true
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
	if c.pattern {
		return c.media.Get("width").Int(), c.media.Get("height").Int()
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
	insides.wantedAt = frameNowMs
	if c.texAt != frameNowMs || !c.tex.Truthy() {
		picture := pictures.of(c)
		if !picture.Truthy() {
			return js.Undefined(), false
		}
		filled := c.tex.Truthy()
		canvasTextureBind(&c.tex)
		shown := c.shown()
		if !filled || !c.pattern || !shown.same(&c.texOf) { // else it holds that already
			if !webcamUpload(glctx.GL, picture, !picture.Equal(c.media)).Bool() {
				c.barred()
				return js.Undefined(), false
			}
			c.texOf = shown
		}
		c.texAt = frameNowMs
	}
	return c.tex, true
}

// offSay tells what wants the camera, while there is none, how to get it. Each frame
// may ask, for more than one, so each is told once, until it has not asked for a while.
func (c *webcam) offSay(what string) {
	if c.on || c.failed {
		return
	}
	asked, before := c.offAsked[what]
	if c.offAsked == nil {
		c.offAsked = map[string]float64{}
	}
	c.offAsked[what] = frameNowMs
	if before && frameNowMs-asked < offAskedLong {
		return
	}
	aud.showAudioStatus(what + " shows the Video bay's picture: put a video, a picture or a station on there, or turn CAM on (Console, Video).")
}

// offAskedLong is how long, in milliseconds, one must not ask to be told again.
const offAskedLong = 1000
