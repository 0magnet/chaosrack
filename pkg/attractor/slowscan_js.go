//go:build js && wasm && !canvasonly

package attractor

import (
	"image"
	"image/color"
	"syscall/js"
	"unsafe"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/sstv"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Slow scan on the page (moduleslowscan.go): its sound queued on the Mixer's SOUNDS
// column, and the picture that pkg/sstv draws from the rack's signal, on a canvas that
// the module's screen and the model both show.

const (
	// slowScanBlock is how many samples are queued at once, and slowScanAhead how much
	// is kept queued, in seconds: as long as a busy page may be late.
	slowScanBlock = 4096
	slowScanAhead = 1.5
	// slowScanTick is how often more is queued, in ms.
	slowScanTick = 100
)

// slowScanRack is the module.
type slowScanRack struct {
	send, receive string
	level, tune   float64

	sender     sstv.Sender
	timer, ctx js.Value
	tick       js.Func
	out        js.Value // its level, on the column
	next       float64  // when what is queued ends, by ctx's clock
	made       []float32
	take, pen  js.Value // the canvas that a picture is read from

	receiver    sstv.Receiver
	cursor      int
	left, right []float32

	canvas, painter js.Value // what has been received
	pixels          js.Value
	wide, high      int
	change          int // the receiver's, as it was painted

	texture  js.Value
	uploaded int
	plane    videoPlaneModel

	face, facePen js.Value
	sized         float64
	shown         slowScanShown
}

// slowScanShown is all that the screen is painted by, to paint it once.
type slowScanShown struct {
	change, wide, high int
	caption            string
}

var slowScan = slowScanRack{send: slowScanOff, receive: slowScanAuto, cursor: tapUnjoined, change: -1, uploaded: -1}

// page is what the module does.
func (s *slowScanRack) page() modulePage {
	return modulePage{
		picked: map[string]func(string){
			SlowScanSend:    func(to string) { s.send = to; s.sendSync() },
			SlowScanReceive: func(to string) { s.receive = to },
		},
		turned: map[string]func(float64){
			SlowScanLevel: func(to float64) {
				if s.level = to / 100; s.timer.Truthy() {
					gainSet(s.out, s.level)
				}
			},
			SlowScanTune: func(to float64) { s.tune = to },
		},
		frame: s.frame,
	}
}

func slowScanShowing(model string) bool { return model == modelSlowScan.Key }

// listens reports whether the receiver works.
func (s *slowScanRack) listens() bool {
	return SlowScanListens(s.send, s.receive, slowScanShowing(run.selectedMode) || grid.apartNow() && grid.modelsAny(slowScanShowing))
}

// frame has the receiver hear what has sounded, and paints the screen if it is looked at.
func (s *slowScanRack) frame() {
	s.sendSync()
	if listens := s.listens(); listens {
		s.hear()
	} else {
		s.cursor = tapUnjoined
	}
	if onScreen.moduleOnScreen(moduleSlowScan.ID) {
		s.screenPaint()
	}
}

func (s *slowScanRack) hear() {
	SlowScanReceiverSet(&s.receiver, s.receive, s.tune)
	if s.left == nil {
		s.left, s.right = make([]float32, 4096), make([]float32, 4096)
	}
	for {
		n := tap.readStereo(&s.cursor, s.left, s.right)
		if n == 0 {
			return
		}
		s.receiver.Hear(FoldChan(0, s.left[:n], s.right[:n]), takensSourceRate())
		if n < len(s.left) {
			return
		}
	}
}

// sendSync has the sender run or not as SEND is.
func (s *slowScanRack) sendSync() {
	m := SlowScanSending(s.send)
	if m == nil {
		if s.timer.Truthy() {
			js.Global().Call("clearInterval", s.timer)
			s.tick.Release()
			s.timer = js.Undefined()
			gainSet(s.out, 0) // what is queued runs out unheard
			releaseAudioCtx("slowscan")
			s.sender = sstv.Sender{}
		}
		return
	}
	if !s.timer.Truthy() {
		ctx := acquireAudioCtx("slowscan")
		if !ctx.Truthy() {
			return
		}
		mixEnsure(ctx)
		s.ctx = ctx
		s.sender.Take = s.picture
		s.tick = dom.FuncOf(func(js.Value, []js.Value) any { s.queue(); return nil })
		s.timer = js.Global().Call("setInterval", s.tick, slowScanTick)
	}
	if s.sender.Mode() != m {
		s.outAnew()
		s.sender.Start(m)
		s.queue()
	}
}

// outAnew has what is queued run out unheard, and the next sound begin now.
func (s *slowScanRack) outAnew() {
	if s.out.Truthy() {
		gainSet(s.out, 0)
	}
	s.out, s.next = s.ctx.Call("createGain"), 0
	gainSet(s.out, s.level)
	s.out.Call("connect", mixIn("fx"))
}

// queue makes the sound up to slowScanAhead from now.
func (s *slowScanRack) queue() {
	now, rate := s.ctx.Get("currentTime").Float(), s.ctx.Get("sampleRate").Float()
	if s.next < now {
		s.next = now + 0.05
	}
	if s.made == nil {
		s.made = make([]float32, slowScanBlock)
	}
	for s.next < now+slowScanAhead {
		s.sender.Next(s.made, 1/rate)
		buf := s.ctx.Call("createBuffer", 1, slowScanBlock, rate)
		data := buf.Call("getChannelData", 0)
		bytes := unsafe.Slice((*byte)(unsafe.Pointer(&s.made[0])), 4*slowScanBlock) //nolint:gosec // the samples' own bytes, as they cross to the page
		js.CopyBytesToJS(js.Global().Get("Uint8Array").New(data.Get("buffer"), data.Get("byteOffset"), 4*slowScanBlock), bytes)
		src := s.ctx.Call("createBufferSource")
		src.Set("buffer", buf)
		src.Call("connect", s.out)
		src.Call("start", s.next)
		s.next += slowScanBlock / rate
	}
}

// slowScanRead is the pixels of media, srcW by srcH, cut to w by h.
var slowScanRead = videoJS("ctx, media, srcW, srcH, w, h", `
const k = Math.min(srcW / w, srcH / h);
try {
	ctx.fillRect(0, 0, w, h);
	ctx.drawImage(media, (srcW - k * w) / 2, (srcH - k * h) / 2, k * w, k * h, 0, 0, w, h);
	return new Uint8Array(ctx.getImageData(0, 0, w, h).data.buffer);
} catch (e) { return null; }`)

// picture is what the Video bay has on now, wide by high, or the test picture.
func (s *slowScanRack) picture(wide, high int) *image.RGBA {
	if w, h := cam.size(); w > 0 && h > 0 {
		if !s.take.Truthy() {
			s.take = dom.Doc.Call("createElement", "canvas")
			s.pen = s.take.Call("getContext", "2d", map[string]any{"willReadFrequently": true})
		}
		s.take.Set("width", wide)
		s.take.Set("height", high)
		if pix := slowScanRead(s.pen, pictures.of(&cam), w, h, wide, high); pix.Truthy() {
			m := image.NewRGBA(image.Rect(0, 0, wide, high))
			js.CopyBytesToGo(m.Pix, pix)
			return m
		}
		s.take = js.Undefined() // it may not be read again
	}
	return videoin.Cover(cam.testPicture(), wide, high)
}

// paint has the canvas be the picture received so far.
func (s *slowScanRack) paint() {
	pic, change := s.receiver.Picture()
	if s.canvas.Truthy() && change == s.change {
		return
	}
	s.change = change
	var pix []byte
	var w, h int
	if pic == nil {
		pix, w, h = SlowScanBlank()
	} else {
		pix, w, h = pic.Pix, pic.Rect.Dx(), pic.Rect.Dy()
	}
	if !s.canvas.Truthy() {
		s.canvas = dom.Doc.Call("createElement", "canvas")
		s.painter = s.canvas.Call("getContext", "2d", map[string]any{"alpha": false})
	}
	if w != s.wide || h != s.high {
		s.wide, s.high = w, h
		s.canvas.Set("width", w)
		s.canvas.Set("height", h)
		s.pixels = s.painter.Call("createImageData", w, h)
	}
	js.CopyBytesToJS(s.pixels.Get("data"), pix)
	s.painter.Call("putImageData", s.pixels, 0, 0)
}

// screenPaint paints the module's screen, if it is not as it was.
func (s *slowScanRack) screenPaint() {
	if !s.face.Truthy() {
		if s.face = dom.Doc.Call("getElementById", SlowScanScreen); !s.face.Truthy() {
			return
		}
		s.facePen = s.face.Call("getContext", "2d", map[string]any{"alpha": false})
	}
	now := s.shown
	if s.sized == 0 || frameNowMs-s.sized > 250 {
		s.sized = frameNowMs
		now.wide, now.high = s.face.Get("clientWidth").Int(), s.face.Get("clientHeight").Int()
	}
	if now.wide < 8 || now.high < 8 {
		return
	}
	s.paint()
	now.change, now.caption = s.change, SlowScanCaption(&s.receiver, s.listens())
	if now == s.shown {
		return
	}
	if now.wide != s.shown.wide || now.high != s.shown.high {
		s.face.Set("width", now.wide)
		s.face.Set("height", now.high)
	}
	s.shown = now
	pen := s.facePen
	pen.Set("fillStyle", videoScopeCSS(color.NRGBA(VideoScopeGlass)))
	pen.Call("fillRect", 0, 0, now.wide, now.high)
	x, y, w, h := VideoScopeFit(s.wide, s.high, float64(now.wide), float64(now.high))
	pen.Call("drawImage", s.canvas, x, y, w, h)
	pen.Set("font", "9px monospace")
	pen.Set("fillStyle", "rgba(0,0,0,0.55)")
	pen.Call("fillRect", 0, now.high-13, pen.Call("measureText", now.caption).Get("width").Float()+10, 13)
	pen.Set("fillStyle", "#8fe3b0")
	pen.Call("fillText", now.caption, 5, now.high-4)
}

// generate draws the model.
func (s *slowScanRack) generate() {
	s.paint()
	if s.uploaded != s.change || !s.texture.Truthy() {
		s.uploaded = s.change
		uploadCanvasTexture(&s.texture, s.canvas)
	}
	s.plane.shape(VideoPlaneHalves(s.wide, s.high))
	texp.useTexProgram()
	texp.drawTexQuad(s.plane.plane, s.texture, 0)
}
