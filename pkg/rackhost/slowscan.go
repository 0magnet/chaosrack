package rackhost

import (
	"image"
	"image/draw"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/sstv"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Slow scan on this rack (attractor's moduleslowscan.go): its sound on the Mixer's
// SOUNDS column, and the picture that pkg/sstv draws from the rack's signal.

// slowScanTakeEvery is how old the picture to be sent next may be, in seconds.
const slowScanTakeEvery = 0.5

// slowScanVoice is the sender. The sound's lock guards it.
type slowScanVoice struct {
	sender      sstv.Sender
	mode        *sstv.Mode // what SEND stands at, nil at off
	level, gain float64    // as LEVEL is, and as it glides there
	pic         *image.RGBA
	taken       float64
	buf         []float32
}

// sounding reports whether there is any of it to hear.
func (v *slowScanVoice) sounding() bool { return v.mode != nil || v.gain > 1e-4 }

// render adds the next len(out) samples.
func (v *slowScanVoice) render(out []float32) {
	if !v.sounding() {
		return
	}
	v.buf = grown(v.buf, len(out))
	v.sender.Next(v.buf, 1./sampleRate)
	level := v.level
	if v.mode == nil {
		level = 0
	}
	for i, x := range v.buf {
		v.gain += (level - v.gain) * levelShare
		out[i] += x * float32(v.gain)
	}
}

// slowScanSet has the sender be as SEND and LEVEL are. Called with r.mu and the
// sound's lock held.
func (r *Rack) slowScanSet(string) [][2]string {
	v := &r.sound.slow
	v.level = r.number(attractor.SlowScanLevel) / 100
	m := attractor.SlowScanSending(r.value(attractor.SlowScanSend))
	if m == v.mode {
		return nil
	}
	if v.mode = m; m == nil {
		return nil
	}
	v.sender.Take = func(int, int) *image.RGBA { return v.pic }
	r.slowScanTake()
	v.sender.Start(m)
	return nil
}

// slowScanTake has the picture on now be the next one sent. Called with r.mu and the
// sound's lock held.
func (r *Rack) slowScanTake() {
	v := &r.sound.slow
	v.taken = float64(r.sound.now().UnixNano()) / 1e9
	v.pic = videoin.Cover(r.camPicture(), v.mode.Wide, v.mode.High)
}

// slowScanReceiver is the receiver, and the picture as it last was.
type slowScanReceiver struct {
	sstv.Receiver
	listening bool
	read      int // the samples of the rack's signal read up to
	change    int
	pic       *image.RGBA // a copy, which nothing draws in any more
}

// slowScanSync has the sender's next picture be a new one, and the receiver hear what
// has sounded. Called with r.mu held, once a frame.
func (r *Rack) slowScanSync() {
	if _, ok := r.byID[attractor.SlowScanSend]; !ok && !r.modelsAny(slowScanShown) {
		return
	}
	s, v := r.sound, &r.slow
	s.mu.Lock()
	if s.slow.mode != nil && float64(s.now().UnixNano())/1e9-s.slow.taken > slowScanTakeEvery {
		r.slowScanTake()
	}
	s.mu.Unlock()
	was, receive := v.listening, r.value(attractor.SlowScanReceive)
	v.listening = attractor.SlowScanListens(r.value(attractor.SlowScanSend), receive, r.modelsAny(slowScanShown))
	if !v.listening {
		return
	}
	attractor.SlowScanReceiverSet(&v.Receiver, receive, r.number(attractor.SlowScanTune))
	left, right, next := s.since(v.read)
	v.read = next
	if was {
		v.Hear(attractor.FoldChan(0, left, right), sampleRate)
	}
}

func slowScanShown(model string) bool { return model == attractor.SlowScanModel }

// slowScanPicture is the picture received so far, or a blank one. Called with r.mu held.
func (r *Rack) slowScanPicture() *image.RGBA {
	v := &r.slow
	pic, change := v.Picture()
	switch {
	case pic == nil && (v.pic == nil || change != v.change):
		pix, w, h := attractor.SlowScanBlank()
		v.pic = &image.RGBA{Pix: pix, Stride: 4 * w, Rect: image.Rect(0, 0, w, h)}
	case pic != nil && change != v.change:
		v.pic = &image.RGBA{Pix: append([]byte(nil), pic.Pix...), Stride: pic.Stride, Rect: pic.Rect}
	}
	v.change = change
	return v.pic
}

// slowScanFrame is the module's screen.
func (r *Rack) slowScanFrame(w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRGBA(m, attractor.VideoScopeGlass, 1)
	pic := r.slowScanPicture()
	x, y, dw, dh := attractor.VideoScopeFit(pic.Rect.Dx(), pic.Rect.Dy(), float64(w), float64(h))
	at := image.Rect(int(x), int(y), int(x+dw), int(y+dh))
	if !at.Empty() {
		f := &videoin.Frame{W: pic.Rect.Dx(), H: pic.Rect.Dy(), Pix: pic.Pix}
		draw.Draw(m, at, videoin.Cover(f, at.Dx(), at.Dy()), image.Point{}, draw.Src)
	}
	monitorCaption(m, attractor.SlowScanCaption(&r.slow.Receiver, r.slow.listening))
	return m
}

// slowScanHear puts the model's plane in h. Called with r.mu held.
func (r *Rack) slowScanHear(h *heard) {
	pic := r.slowScanPicture()
	halfW, halfH := attractor.VideoPlaneHalves(pic.Rect.Dx(), pic.Rect.Dy())
	h.quad, h.boxed = planeQuad(pic, halfW, halfH, false), true
}
