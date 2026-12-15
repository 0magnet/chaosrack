package rackhost

import (
	"image"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The scene as live video (pkg/videoout), for chaosrack gio start
// --video-out: the scene's last frame, taken at the video's rate, and
// written at a steady rate by a goroutine of its own, so a slow frame
// repeats the last rather than slowing the video.
type videoLive struct {
	w, h  int
	every time.Duration
	mu    sync.Mutex
	last  time.Time // a frame was last taken
	frame *rackpic.Image
	err   error
}

// VideoOutStart writes the scene to write, w by h at fps, until write
// fails or stop is closed. write takes three bytes a pixel, w by h.
func (r *Rack) VideoOutStart(w, h, fps int, write func(rgb []byte, w, h int) error, stop <-chan struct{}) {
	v := &videoLive{w: w, h: h, every: time.Second / time.Duration(fps)}
	r.mu.Lock()
	r.video = v
	r.mu.Unlock()
	go func() {
		t := time.NewTicker(v.every)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
			}
			v.mu.Lock()
			m := v.frame
			v.mu.Unlock()
			if m == nil {
				continue
			}
			if err := write(m.Px, m.W, m.H); err != nil {
				v.mu.Lock()
				v.err = err
				v.mu.Unlock()
				return
			}
		}
	}()
}

// due reports whether the video wants a frame at now.
func (v *videoLive) due(now time.Time) bool {
	if v == nil {
		return false
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.err == nil && now.Sub(v.last) >= v.every
}

// keep takes m as the video's next frame.
func (v *videoLive) keep(m *rackpic.Image, now time.Time) {
	m = letterbox(m, v.w, v.h) // a copy: the scene draws its next frame into m
	v.mu.Lock()
	v.frame, v.last = m, now
	v.mu.Unlock()
}

// keepRGBA takes the GPU's picture m.
func (v *videoLive) keepRGBA(m *image.RGBA, now time.Time) { v.keep(picOfRGBA(m), now) }

// fitSize is sw by sh scaled to fit in w by h, keeping its shape.
func fitSize(sw, sh, w, h int) (int, int) {
	if sw < 1 || sh < 1 {
		return w, h
	}
	if sw*h > sh*w {
		return w, max(1, sh*w/sw)
	}
	return max(1, sw*h/sh), h
}

// letterbox is m fitted into w by h, keeping its shape, centered on black.
func letterbox(m *rackpic.Image, w, h int) *rackpic.Image {
	fw, fh := fitSize(m.W, m.H, w, h)
	if fw == w && fh == h {
		return shrink(m, w, h)
	}
	in := shrink(m, fw, fh)
	out := &rackpic.Image{W: w, H: h, Px: make([]byte, 3*w*h)}
	x0, y0 := (w-fw)/2, (h-fh)/2
	for y := range fh {
		copy(out.Px[3*((y0+y)*w+x0):], in.Px[3*y*fw:3*(y+1)*fw])
	}
	return out
}
