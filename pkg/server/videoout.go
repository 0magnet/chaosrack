//go:build !js

package server

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/videoout"
)

// videoOutStopWait is how long stop waits for a write a reader holds up.
const videoOutStopWait = time.Second

var errVideoOutStopped = errors.New("the video out was stopped")

// rackVideoOut is --video-out, and rackVideoSize and rackVideoFPS its
// frames: the rack's scene as live video (pkg/videoout).
var (
	rackVideoOut  string
	rackVideoSize string
	rackVideoFPS  int
)

// rackVideoSound is set when --video-out carries the rack's sound too.
var rackVideoSound bool

// videoOutStart writes r's scene to --video-out until stop, which ends the
// output and closes it.
func videoOutStart(r *rackhost.Rack) (stop func(), err error) {
	if rackVideoOut == "" {
		return func() {}, nil
	}
	var w, h int
	if _, err := fmt.Sscanf(rackVideoSize, "%dx%d", &w, &h); err != nil {
		return nil, fmt.Errorf("--video-size %q is not WIDTHxHEIGHT", rackVideoSize)
	}
	v, err := videoout.Open(rackVideoOut, w, h, rackVideoFPS)
	if err != nil {
		return nil, fmt.Errorf("--video-out: %w", err)
	}
	w, h = v.Size()
	if v.Sound() {
		rackVideoSound = true
		rate := r.SampleRate()
		r.AudioTapSet(func(left, right []float32) {
			_ = v.Audio(left, right, rate) //nolint:errcheck // a closed output drops the sound with the picture
		})
	}
	stopped := make(chan struct{})
	var mu sync.Mutex // held for each write, and for the close after the last
	closed := false
	r.VideoOutStart(w, h, rackVideoFPS, func(rgb []byte, fw, fh int) error {
		mu.Lock()
		defer mu.Unlock()
		if closed {
			return errVideoOutStopped
		}
		if err := v.Frame(rgb, fw, fh); err != nil {
			fmt.Fprintf(os.Stderr, "chaosrack: --video-out stopped: %v\n", err) //nolint:errcheck // stderr
			closed = true
			v.Close() //nolint:errcheck,gosec // the write's error is the one said
			return err
		}
		return nil
	}, stopped)
	return sync.OnceFunc(func() {
		close(stopped)
		if rackVideoSound {
			rackVideoSound = false
			r.AudioTapSet(nil)
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			mu.Lock()
			defer mu.Unlock()
			if !closed {
				closed = true
				v.Close() //nolint:errcheck,gosec // stopping; a failed write said so as it failed
			}
		}()
		select {
		case <-done:
		case <-time.After(videoOutStopWait):
		}
	}), nil
}

// speakerFor is sp, or, where --video-out carries the sound, sp with a
// clock behind it that makes the sound at its rate when sp cannot play.
func speakerFor(r *rackhost.Rack, sp rackhost.Speaker) rackhost.Speaker {
	if !rackVideoSound {
		return sp
	}
	return &speakerPaced{host: sp, fill: r.Fill, rate: r.SampleRate()}
}

// speakerPaced plays on the host's speaker, or with none fills the rack's
// sound at real time for the video out's tap alone.
type speakerPaced struct {
	host rackhost.Speaker
	fill func(left, right []float32)
	rate int

	mu   sync.Mutex
	stop chan struct{}
	done chan struct{}
}

// speakerPacedEvery is how often the clock makes sound.
const speakerPacedEvery = 10 * time.Millisecond

func (p *speakerPaced) Play() error {
	if p.host.Play() == nil {
		p.clockStop()
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stop != nil {
		return nil
	}
	stop, done := make(chan struct{}), make(chan struct{})
	p.stop, p.done = stop, done
	go func() {
		defer close(done)
		n := int(int64(p.rate) * int64(speakerPacedEvery) / int64(time.Second))
		left, right := make([]float32, n), make([]float32, n)
		start, made := time.Now(), 0
		t := time.NewTicker(speakerPacedEvery)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
			}
			due := int(time.Since(start).Seconds() * float64(p.rate))
			for made+n <= due {
				p.fill(left, right)
				made += n
			}
		}
	}()
	return nil
}

func (p *speakerPaced) Pause() {
	p.host.Pause()
	p.clockStop()
}

func (p *speakerPaced) clockStop() {
	p.mu.Lock()
	stop, done := p.stop, p.done
	p.stop, p.done = nil, nil
	p.mu.Unlock()
	if stop != nil {
		close(stop)
		<-done
	}
}
