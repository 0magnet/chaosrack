package canvasrack

import (
	"context"
	"time"
)

// The rack's sound out: the canvas rack is the rack's Speaker, and a
// goroutine keeps a little of its sound made ahead, which AudioOut hands to
// whatever plays it. Nothing here waits on the caller of AudioOut, so a
// browser's callback may call it.

// outChunk is how many frames the rack is asked for at a time.
const outChunk = 256

// outAheadDiv sets how much sound is kept made ahead: a SampleRate /
// outAheadDiv frames, 50 ms.
const outAheadDiv = 20

// outEvery is how often the sound kept ahead is topped up.
const outEvery = 10 * time.Millisecond

// speaker is the rack's Speaker (rackhost.Speaker): it only records whether
// there is anything to hear.
type speaker struct{ r *Rack }

func (s speaker) Play() error {
	s.r.outMu.Lock()
	s.r.outPlaying = true
	s.r.outMu.Unlock()
	s.r.outWake()
	return nil
}

func (s speaker) Pause() {
	s.r.outMu.Lock()
	s.r.outPlaying = false
	s.r.outMu.Unlock()
}

// outWake asks outRun to top up the sound kept ahead now.
func (r *Rack) outWake() {
	select {
	case r.outPoke <- struct{}{}:
	default:
	}
}

// AudioOut fills frames, interleaved left and right at SampleRate, with
// the rack's sound, and reports how many frames were sound: the rest are
// silence, as all of them are while nothing plays. It is the canvas rack's
// one way out for sound and does not wait, so it may be called from a
// browser's callback.
func (r *Rack) AudioOut(frames []float32) int {
	r.outMu.Lock()
	n := copy(frames, r.outQueued)
	r.outQueued = r.outQueued[:copy(r.outQueued, r.outQueued[n:])]
	r.outMu.Unlock()
	clear(frames[n:])
	r.outWake()
	return n / 2
}

// outRun keeps the rack's sound made ahead while it plays, until ctx ends.
func (r *Rack) outRun(ctx context.Context) {
	ahead := 2 * max(r.rack.SampleRate()/outAheadDiv, outChunk)
	left, right := make([]float32, outChunk), make([]float32, outChunk)
	t := time.NewTicker(outEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-r.outPoke:
		}
		for {
			r.outMu.Lock()
			playing, queued := r.outPlaying, len(r.outQueued)
			if !playing {
				r.outQueued = r.outQueued[:0]
			}
			r.outMu.Unlock()
			if !playing || queued >= ahead {
				break
			}
			r.rack.Fill(left, right)
			r.outMu.Lock()
			for i := range left {
				r.outQueued = append(r.outQueued, left[i], right[i])
			}
			r.outMu.Unlock()
		}
	}
}
