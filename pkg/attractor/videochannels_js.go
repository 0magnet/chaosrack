//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/testpattern"
	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Video bay's channels on the page. The bay's knobs, its monitor and the camera are
// of one of them. What the others have on plays on here, unheard.

// videoChannelKept is a channel while another is at the knobs.
type videoChannelKept struct {
	band, kind string
	playing    videoPlaying
	player     videoPlayer
	media      js.Value // the picture, or undefined for none
	stream     js.Value // the camera's
	inside     *insideKept
}

// insideKept is the model inside of such a channel. It is drawn as the one at the knobs.
type insideKept struct {
	scene insideScene
	model string
	frame string
	view  map[string]float32 // the Inside module's knobs
	own   map[string]float32
}

type videoChannelRack struct {
	at      int  // the one at the knobs, from 0
	started bool // they had something put on, or a link said what
	kept    [VideoChannels]*videoChannelKept
	canvas  js.Value // the six side by side, and its context
	ctx     js.Value
	texture js.Value
	unseen  js.Value // has the elements of the kept, which pause outside the page
	madeAt  float64
	// color is the picture that colors the model inside, of the frame colorAt.
	color   js.Value
	colorAt float64
}

var videoChannels videoChannelRack

// videoCubeChannelKnob is the place of VideoCubeChannel among the model's knobs.
const videoCubeChannelKnob = 2

// follow has the bay be of the channel that the Video Cube's knob stands at.
func (r *videoChannelRack) follow() {
	if run.selectedMode != modelVideoCube.Key || !video.face.Truthy() || !rackPowered() {
		return
	}
	if !r.started && videoCubeShows() == VideoCubeChannels {
		r.start()
	}
	r.turnTo(int(panelKnobValues(modelVideoCube.Key)[videoCubeChannelKnob]+0.5) - 1)
}

// turnTo has channel at be the one at the knobs, and reports whether it is.
func (r *videoChannelRack) turnTo(at int) bool {
	if at == r.at || at < 0 || at >= VideoChannels || video.player.coming() {
		return at == r.at // one that is on its way has no picture to keep yet
	}
	r.kept[r.at] = r.leave()
	r.at = at
	if c := r.kept[at]; c != nil {
		r.kept[at] = nil
		r.take(c)
	}
	return true
}

// picture is the picture of channel at, whether or not it is the one at the knobs, or
// undefined for none.
func (r *videoChannelRack) picture(at int) js.Value {
	switch {
	case at == r.at && cam.ready():
		insides.wantedAt = frameNowMs
		return pictures.of(&cam)
	case at != r.at && at >= 0 && at < VideoChannels && r.kept[at] != nil:
		return r.kept[at].media
	}
	return js.Undefined()
}

// leave takes what is on away from the knobs, and is it, or nil with nothing on.
func (r *videoChannelRack) leave() *videoChannelKept {
	b := &video
	if b.playing.band == "" {
		return nil
	}
	c := &videoChannelKept{band: b.band, kind: b.kind.Get("value").String(), playing: b.playing}
	b.player.soundLeave()
	switch {
	case insides.on:
		c.inside = insides.leave()
		c.media = c.inside.scene.canvas
	case videoTests.on:
		c.media = dom.Doc.Call("createElement", "canvas") // as it stands
		w, h := videoTests.canvas.Get("width"), videoTests.canvas.Get("height")
		c.media.Set("width", w)
		c.media.Set("height", h)
		c.media.Call("getContext", "2d").Call("drawImage", videoTests.canvas, 0, 0)
	case b.playing.band == videodeck.BandCamera:
		c.media, c.stream = cam.media, cam.stream
		r.hold(c.media)
		cam.stream, cam.given = js.Undefined(), true // or it would be stopped
	default:
		c.player, c.media = b.player, b.player.el
		if c.media.Truthy() && !c.player.still {
			r.hold(c.media)
			c.media.Set("muted", true)
			c.media.Set("loop", b.playing.clip.about == "")
		}
		if !b.player.readable {
			c.media = js.Undefined()
		}
		b.player = videoPlayer{opened: b.player.opened + 1, heard: b.player.heard}
	}
	b.dialed++
	pictures.leave()
	b.player.shut(b)
	setSwitch(camSwitch, false)
	b.offShow()
	return c
}

// hold moves a playing element from the monitor to where nobody sees it.
func (r *videoChannelRack) hold(media js.Value) {
	if !r.unseen.Truthy() {
		r.unseen = dom.Doc.Call("createElement", "div")
		r.unseen.Set("hidden", true)
		dom.Doc.Get("body").Call("appendChild", r.unseen)
	}
	r.unseen.Call("appendChild", media)
}

// take puts what c has on at the knobs.
func (r *videoChannelRack) take(c *videoChannelKept) {
	b := &video
	b.bandChoose(c.band)
	if c.band != videodeck.BandTV && c.kind != b.kind.Get("value").String() {
		b.setQuietly(b.kind, c.kind)
	}
	switch {
	case c.inside != nil:
		b.show()
		at := slices.IndexFunc(b.clips(), func(v videoClip) bool { return v.url == c.playing.clip.url })
		b.play(at)
		insides.take(c.inside)
		return
	case c.playing.band == videodeck.BandTest:
		b.show()
		b.play(c.playing.at)
		return
	case c.stream.Truthy():
		cam.on, cam.failed, cam.media, cam.stream = true, false, c.media, c.stream
		setSwitch(camSwitch, true)
		b.cameraShown(c.media, c.playing.clip.name)
		return
	}
	heard := b.player.heard
	b.player, b.playing = c.player, c.playing
	b.player.heard = heard
	b.show()
	b.nameShow(c.playing.clip)
	b.powerShow(true)
	b.shown()
}

// forget lets go of what the others have: a link says what is on.
func (r *videoChannelRack) forget() {
	for i, c := range r.kept {
		if c == nil {
			continue
		}
		if c.stream.Truthy() {
			camStreamStop(c.stream)
			c.media.Call("remove")
		}
		if c.player.el.Truthy() {
			videoDrop(c.player.el)
			c.player.el.Call("remove")
		}
		c.player.streamStop()
		if c.player.object != "" {
			js.Global().Get("URL").Call("revokeObjectURL", c.player.object)
		}
		r.kept[i] = nil
	}
	r.at, r.started = 0, false
}

// start puts something on each channel, with nothing on any.
func (r *videoChannelRack) start() {
	r.started = true
	if video.playing.band == "" && !video.player.coming() {
		_ = inPageRack{}.Set(InsideModel, VideoChannelsStart[r.at]) //nolint:errcheck // one of its positions
	}
	r.fill(VideoChannelsStart)
}

// fill puts on on the channels that have nothing and are not at the knobs.
func (r *videoChannelRack) fill(on VideoChannelSources) {
	for i, source := range on {
		if i != r.at && r.kept[i] == nil && source != "" {
			r.kept[i] = videoChannelOf(source)
		}
	}
}

// videoChannelOf is a channel with source on, as if it had been left with it.
func videoChannelOf(source string) *videoChannelKept {
	if p, test := VideoChannelPattern(source); test {
		w, h := p.Size()
		f := testpattern.Shown(testpattern.Draw(p, 0, w, h, nil), 0, 1, nil)
		c := &videoChannelKept{band: videodeck.BandTest, media: dom.Doc.Call("createElement", "canvas")}
		c.playing = videoPlaying{band: c.band, at: int(p)}
		c.media.Set("width", f.W)
		c.media.Set("height", f.H)
		pix := js.Global().Get("Uint8ClampedArray").New(len(f.Pix))
		js.CopyBytesToJS(pix, f.Pix)
		c.media.Call("getContext", "2d").Call("putImageData", js.Global().Get("ImageData").New(pix, f.W, f.H), 0, 0)
		return c
	}
	k := &insideKept{model: source, frame: insideByRack, view: map[string]float32{}, own: map[string]float32{}}
	for _, d := range moduleInside.Cells {
		if insides.knobs[d.ID] != nil {
			k.view[d.ID] = float32(d.Def)
		}
	}
	for i, deg := range InsideOpening(source, nil) {
		k.view[InsideAngles[i]] = float32(deg)
	}
	for _, own := range InsideKnobs(source) {
		k.own[strings.TrimPrefix(own.ID, InsideKnobPrefix)] = own.Def
	}
	k.scene.canvasMake()
	c := &videoChannelKept{band: videodeck.BandModel, media: k.scene.canvas, inside: k}
	c.playing = videoPlaying{band: c.band, clip: videoClip{url: source, name: modeLabel(source)}}
	return c
}

// linkText is what a link says of them, or "" where that is what they start with.
func (r *videoChannelRack) linkText() string {
	if videoCubeShows() != VideoCubeChannels && !(r.colors() != nil && r.colored()) && !reveals.on() {
		return ""
	}
	on := VideoChannelSources{}
	for i, c := range r.kept {
		switch {
		case i == r.at && insides.on:
			on[i] = insides.model
		case i == r.at && videoTests.on:
			on[i] = VideoChannelPatternText(testpattern.Pattern(video.playing.at)) //nolint:gosec // one of a few
		case c == nil:
		case c.inside != nil:
			on[i] = c.inside.model
		case c.playing.band == videodeck.BandTest:
			on[i] = VideoChannelPatternText(testpattern.Pattern(c.playing.at)) //nolint:gosec // one of a few
		}
	}
	if r.at == 0 && on == VideoChannelsStart {
		return ""
	}
	return VideoChannelsText(r.at, on)
}

// linked puts on what a link says.
func (r *videoChannelRack) linked(text string) {
	at, on, ok := VideoChannelsRead(text)
	if !ok {
		return
	}
	r.at, r.started = at, true
	setParamSlider(VideoCubeChannel, float64(at+1))
	if p, test := VideoChannelPattern(on[at]); test {
		video.bandChoose(videodeck.BandTest)
		video.play(int(p))
	}
	r.fill(on)
}

// colored reports whether a channel's picture is on the model inside: by SRC, or by the
// Reveal module, which says itself of which.
func (r *videoChannelRack) colored() bool {
	return SourcePictured(style.gradientSource) == gradientSourceCamera || reveals.on()
}

// coloring is the place of the channel whose picture colors the model inside now, or -1.
func (r *videoChannelRack) coloring() int {
	if c := r.colors(); c != nil && insideColored() && r.colored() {
		return slices.Index(r.kept[:], c)
	}
	return -1
}

// colors is the channel whose picture colors the model inside where SRC is on VIDEO, or nil.
func (r *videoChannelRack) colors() *videoChannelKept {
	at := VideoChannelNext(r.at, func(i int) bool { return r.kept[i] != nil && r.kept[i].media.Truthy() })
	if reveals.ofInside() {
		at = reveals.first
	}
	if at < 0 || !insides.on {
		return nil
	}
	return r.kept[at]
}

// traceFit gives the trace that picture: over the model, or behind it as the eye has it.
func (r *videoChannelRack) traceFit() {
	wide, high := r.colorBind()
	if wide == 0 || high == 0 {
		gpu.u.gradientSource.set1i(2)
		return
	}
	tracePicture(wide, high, SourceWraps(style.gradientSource))
}

// colorBind binds that picture to camUnit and is its size, or 0 by 0 for none.
func (r *videoChannelRack) colorBind() (wide, high int) {
	c, gl := r.colors(), glctx.GL
	if c == nil {
		return 0, 0
	}
	size := videoChannelSize(c.media)
	if wide, high = size.Index(0).Int(), size.Index(1).Int(); wide == 0 || high == 0 {
		return 0, 0
	}
	gl.Call("activeTexture", glctx.Types.Texture0.Int()+camUnit)
	canvasTextureBind(&r.color)
	if r.colorAt != frameNowMs {
		r.colorAt = frameNowMs
		webcamUpload(gl, c.media, true)
	}
	gl.Call("activeTexture", glctx.Types.Texture0)
	return wide, high
}

// pictureMap is where the trace reads a picture wide by high, period of it going by: over
// the model, or with it as a window on the picture, which fills the viewport at 1.
func pictureMap(wide, high int, wraps bool, period, move float32) (at, shift [3]float32) {
	scale, middle := InsideVideo(wide, high, period, move)
	if wraps {
		return [3]float32{scale[0], scale[1], 2}, [3]float32{middle[0], middle[1]}
	}
	w, h := float32(max(gpu.vpW, 1)), float32(max(gpu.vpH, 1))
	sx, sy := videoin.CoverScale(float32(wide)/float32(high), w/h)
	ax, ay := sx*period/w, sy*period/h
	return [3]float32{ax, ay, 3}, [3]float32{middle[0] - (float32(gpu.vpX)+w/2)*ax, middle[1] - (float32(gpu.vpY)+h/2)*ay}
}

func tracePicture(wide, high int, wraps bool) {
	at, shift := pictureMap(wide, high, wraps, style.gradientFreq, gradientShift)
	glctx.GL.Call("uniform3f", gpu.u.cameraMap, at[0], at[1], at[2])
	glctx.GL.Call("uniform3f", gpu.u.cameraShift, shift[0], shift[1], shift[2])
}

// videoChannelSize is how large a picture is now, 0 by 0 until it has come.
var videoChannelSize = videoJS("media", "return [media.videoWidth || media.naturalWidth || (media.tagName === 'VIDEO' ? 0 : media.width) || 0, media.videoHeight || media.naturalHeight || (media.tagName === 'VIDEO' ? 0 : media.height) || 0]")

// drawn is the six pictures side by side as a texture, each on its face's part.
func (r *videoChannelRack) drawn() js.Value {
	if r.madeAt == frameNowMs && r.texture.Truthy() {
		glctx.GL.Call("bindTexture", glctx.Types.Texture2D, r.texture)
		return r.texture
	}
	r.madeAt = frameNowMs
	if !r.canvas.Truthy() {
		r.canvas = dom.Doc.Call("createElement", "canvas")
		r.canvas.Set("width", videoChannelSide*3)
		r.canvas.Set("height", videoChannelSide*2)
		r.ctx = r.canvas.Call("getContext", "2d", map[string]any{"alpha": false})
	}
	r.ctx.Call("fillRect", 0, 0, videoChannelSide*3, videoChannelSide*2)
	for i, c := range r.kept {
		media := js.Undefined()
		switch {
		case i == r.at && cam.ready():
			media = pictures.of(&cam)
			insides.wantedAt = frameNowMs
		case c != nil:
			media = c.media
		}
		if media.Truthy() {
			column, row := VideoCubeTile(i)
			videoChannelPaint(r.ctx, media, column*videoChannelSide, row*videoChannelSide, videoChannelSide)
		}
	}
	canvasTextureBind(&r.texture)
	webcamUpload(glctx.GL, r.canvas, false)
	return r.texture
}

// videoChannelSide is how many pixels across a face's part is.
const videoChannelSide = 512

// videoChannelPaint draws the middle of media in a square of the canvas: a face is one.
var videoChannelPaint = videoJS("ctx, media, x, y, side", `
const w = media.videoWidth || media.naturalWidth || media.width, h = media.videoHeight || media.naturalHeight || media.height;
if (!w || !h) return;
const s = Math.min(w, h);
try { ctx.drawImage(media, (w - s) / 2, (h - s) / 2, s, s, x, y, side, side); } catch (e) {}`)

// advance draws the models inside of the channels that are not at the knobs, for as long
// as their pictures are on the faces.
func (r *videoChannelRack) advance() {
	if !gpu.ready {
		return
	}
	faces, color := videoCubeShows() == VideoCubeChannels, (*videoChannelKept)(nil)
	if r.colored() && insideColored() {
		color = r.colors()
	}
	for i, c := range r.kept {
		if c != nil && c.inside != nil && (faces || c == color || reveals.on() && (i == reveals.first || i == reveals.second)) {
			insides.keptDraw(c.inside, GridMax+1+i)
		}
	}
}
