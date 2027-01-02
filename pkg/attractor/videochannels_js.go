//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"strconv"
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
	asked   int  // the one that is to be, which waits for a picture on its way
	knob    int  // where CHAN was last seen, from 1, or 0
	started bool // they had something put on, or a link said what
	kept    [VideoChannels]*videoChannelKept
	faces   VideoFaces // which of them each face has
	canvas  js.Value   // the faces' pictures side by side as sheet has them, and its context
	ctx     js.Value
	sheet   VideoSheet
	texture js.Value
	shots   [VideoChannels]videoChannelShot // what picture gave out
	unseen  js.Value                        // has the elements of the kept, which pause outside the page
	madeAt  float64
}

// videoChannelShot is a channel's picture as a texture, of the frame at, and when it was
// last asked for.
type videoChannelShot struct {
	texture    js.Value
	at, wanted float64
}

var videoChannels videoChannelRack

// videoCubeChannelKnob is the place of VideoCubeChannel among the model's knobs.
const videoCubeChannelKnob = 2

// follow has the bay be of the channel asked for, by the Video Solids' CHAN or anything
// else.
func (r *videoChannelRack) follow() {
	faceStations.rest()
	if !video.face.Truthy() || !rackPowered() {
		return
	}
	if now := r.knobNow(); now != r.knob && now >= 1 && now <= VideoChannels {
		r.knob, r.asked = now, now-1
	}
	inputs.channelAsked(r.asked)
	shows := videoCubeShows()
	if !r.started && VideoChannelled(shows) {
		r.start()
	}
	r.turn()
	if run.selectedMode != modelVideoCube.Key {
		return
	}
	if r.faces.Follow(videoSolidNow(), videoCubeKnob(VideoCubeEndless) >= 0.5, pictures.keyed(), VideoChannelled(shows), viewTurn(), r.on) {
		if next := VideoChannelNext(r.at, r.on); next >= 0 {
			r.choose(next)
		}
	}
}

// on reports whether channel at has something on.
func (r *videoChannelRack) on(at int) bool {
	return r.kept[at] != nil || at == r.at && video.playing.band != ""
}

// videoSolidNow is the solid as the model's knobs have it, routes and all.
func videoSolidNow() VideoSolid { return videoSolidAt(videoSolidRoutes.values()) }

// pressed has the channel that stands free at a page's x, y be the one at the knobs, and
// is where it was pressed, if there is one.
func (r *videoChannelRack) pressed(x, y float64) (press VideoPressed, on bool) {
	if run.selectedMode != modelVideoCube.Key || videoCubeShows() != VideoCubeFree || !rackPowered() {
		return press, false
	}
	cx, cy, w, h, ok := canvasPoint(x, y)
	if !ok {
		return press, false
	}
	press, on = videoSolidNow().Pressed(viewTurn(), measureProject(float64(w), float64(h)), float64(cx), float64(cy))
	if !on || press.Face >= len(r.faces.Channels) {
		return press, false
	}
	r.choose(r.faces.Channels[press.Face])
	return press, true
}

// choose has the bay be of channel at, from 0, with any model on the screen, and CHAN say
// so.
func (r *videoChannelRack) choose(at int) {
	if at < 0 || at >= VideoChannels {
		return
	}
	r.asked = at
	r.knobSet(at)
	r.turn()
}

// knobNow is where CHAN stands, from 1.
func (r *videoChannelRack) knobNow() int {
	return int(panelKnobValues(modelVideoCube.Key)[videoCubeChannelKnob] + 0.5)
}

// knobSet has CHAN stand at channel at, on the panel too if its model is there.
func (r *videoChannelRack) knobSet(at int) {
	*attractorParams[modelVideoCube.Key][videoCubeChannelKnob].Value = float32(at + 1)
	setParamSlider(VideoCubeChannel, float64(at+1))
	r.knob = r.knobNow()
}

// turnTo has channel at be the one at the knobs as soon as it can, and reports whether it
// is.
func (r *videoChannelRack) turnTo(at int) bool {
	if r.asked != at {
		r.choose(at)
	}
	return r.at == at
}

// turn goes on to the channel asked for, if it can yet.
func (r *videoChannelRack) turn() {
	at := r.asked
	if at == r.at || video.player.coming() {
		return // one that is on its way has no picture to keep yet
	}
	r.kept[r.at] = r.leave()
	r.at = at
	if c := r.kept[at]; c != nil {
		r.kept[at] = nil
		r.take(c)
	}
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
	r.at, r.asked, r.knob, r.started, r.faces = 0, 0, 0, false, VideoFaces{}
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

// linkText is what a link says of them, or "" where that is what they start with or only
// the one at the knobs has something.
func (r *videoChannelRack) linkText() string {
	shown := VideoChannelled(videoCubeShows())
	if !shown && r.at == 0 && !slices.ContainsFunc(r.kept[:], func(c *videoChannelKept) bool { return c != nil }) {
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
	if shown && r.at == 0 && on == VideoChannelsStart {
		return ""
	}
	return VideoChannelsText(r.at, on)
}

// linkPassed is what a link says of their faces, or "" with each at its own.
func (r *videoChannelRack) linkPassed() string {
	if n := r.faces.Linked(r.on); n > 0 && VideoChannelled(videoCubeShows()) {
		return strconv.Itoa(n)
	}
	return ""
}

// linked puts on what a link says.
func (r *videoChannelRack) linked(text string) {
	at, on, ok := VideoChannelsRead(text)
	if !ok {
		return
	}
	r.at, r.asked, r.started = at, at, true
	r.knobSet(at)
	if p, test := VideoChannelPattern(on[at]); test {
		video.bandChoose(videodeck.BandTest)
		video.play(int(p))
	} else if on[at] != "" && (!insides.on || insides.model != on[at]) {
		_ = inPageRack{}.Set(InsideModel, on[at]) //nolint:errcheck // a link made by hand may name no model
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
	gl.Call("activeTexture", glctx.Types.Texture0.Int()+camUnit)
	_, wide, high = r.picture(slices.Index(r.kept[:], c))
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

// media is the picture of channel at now, whatever is at the knobs, or undefined.
func (r *videoChannelRack) media(at int) js.Value {
	switch {
	case at < 0 || at >= VideoChannels:
	case at == r.at && cam.ready():
		insides.wantedAt = frameNowMs
		return pictures.of(&cam)
	case r.kept[at] != nil:
		return r.kept[at].media
	}
	return js.Undefined()
}

// picture is that as a texture, bound to the active unit, with its size, or 0 by 0 for a
// channel with none yet. What is asked for is drawn on for as long as it is.
func (r *videoChannelRack) picture(at int) (texture js.Value, wide, high int) {
	media := r.media(at)
	if !media.Truthy() {
		return js.Undefined(), 0, 0
	}
	shot := &r.shots[at]
	shot.wanted = frameNowMs
	size := videoChannelSize(media)
	if wide, high = size.Index(0).Int(), size.Index(1).Int(); wide == 0 || high == 0 {
		return js.Undefined(), 0, 0
	}
	canvasTextureBind(&shot.texture)
	if shot.at != frameNowMs {
		shot.at = frameNowMs
		webcamUpload(glctx.GL, media, true)
	}
	return shot.texture, wide, high
}

// drawn is the faces' pictures side by side as a texture, each on its part.
func (r *videoChannelRack) drawn() js.Value {
	if r.madeAt == frameNowMs && r.texture.Truthy() {
		glctx.GL.Call("bindTexture", glctx.Types.Texture2D, r.texture)
		return r.texture
	}
	r.madeAt = frameNowMs
	if !r.canvas.Truthy() {
		r.canvas = dom.Doc.Call("createElement", "canvas")
		r.ctx = r.canvas.Call("getContext", "2d", map[string]any{"alpha": false})
	}
	s := videoSolidNow()
	sheet := s.Sheet()
	wide, high := sheet.Columns*sheet.Wide, sheet.Rows*sheet.High
	if r.sheet != sheet {
		r.sheet = sheet
		r.canvas.Set("width", wide)
		r.canvas.Set("height", high)
	}
	r.ctx.Call("fillRect", 0, 0, wide, high)
	for face := range min(s.Faces(), len(r.faces.Channels)) {
		if media := r.media(r.faces.Channels[face]); media.Truthy() {
			at := sheet.Tile(face, wide, high)
			videoChannelPaint(r.ctx, media, at.Min.X, at.Min.Y, sheet.Wide, sheet.High, s.Free())
		}
	}
	canvasTextureBind(&r.texture)
	webcamUpload(glctx.GL, r.canvas, false)
	return r.texture
}

// videoChannelPaint draws the middle of media over a part of the canvas, or with whole set
// all of it within.
var videoChannelPaint = videoJS("ctx, media, x, y, wide, high, whole", `
const w = media.videoWidth || media.naturalWidth || media.width, h = media.videoHeight || media.naturalHeight || media.height;
if (!w || !h) return;
try {
	if (whole) {
		const k = Math.min(wide / w, high / h);
		ctx.drawImage(media, x + (wide - w * k) / 2, y + (high - h * k) / 2, w * k, h * k);
		return;
	}
	const k = Math.min(w / wide, h / high);
	ctx.drawImage(media, (w - wide * k) / 2, (h - high * k) / 2, wide * k, high * k, x, y, wide, high);
} catch (e) {}`)

// advance draws the models inside of the channels that are not at the knobs, for as long
// as their pictures are on a face or asked for.
func (r *videoChannelRack) advance() {
	if !gpu.ready {
		return
	}
	faces, color := VideoChannelled(videoCubeShows()), (*videoChannelKept)(nil)
	if r.colored() && insideColored() {
		color = r.colors()
	}
	for i, c := range r.kept {
		revealed := reveals.on() && (i == reveals.first || i == reveals.second)
		if c != nil && c.inside != nil && (faces && r.faces.Shown(i) || c == color || revealed || r.shots[i].at > 0 && frameNowMs-r.shots[i].wanted < insideWantedMS) {
			insides.keptDraw(c.inside, GridMax+1+i)
		}
	}
}
