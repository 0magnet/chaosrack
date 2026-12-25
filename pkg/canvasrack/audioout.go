package canvasrack

// The rack's sound out: the canvas rack is the rack's Speaker, and AudioOut
// makes the sound as whatever plays it asks for it. The canvas page has one
// thread, and sound made ahead by a goroutine of its own came a turn of a busy
// page later than it was asked for, which was heard as holes in a note.

// outChunk is how many frames the rack is asked for at a time.
const outChunk = 256

// speaker is the rack's Speaker (rackhost.Speaker): it only records whether
// there is anything to hear.
type speaker struct{ r *Rack }

func (s speaker) Play() error {
	s.r.outPlaying.Store(true)
	return nil
}

func (s speaker) Pause() { s.r.outPlaying.Store(false) }

// AudioPlaying reports whether the rack has anything to be heard, so that a
// player that runs dry can tell a late rack from a silent one.
func (r *Rack) AudioPlaying() bool { return r.outPlaying.Load() }

// AudioOut fills frames, interleaved left and right at SampleRate, with
// the rack's sound, and reports how many frames were sound: all of them while
// it plays, and none, all silence, while it does not. It is the canvas rack's
// one way out for sound and waits for nothing but the rack's own locks, so it
// may be called from a browser's callback.
func (r *Rack) AudioOut(frames []float32) int {
	r.outMu.Lock()
	defer r.outMu.Unlock()
	clear(frames)
	if !r.outPlaying.Load() {
		return 0
	}
	for rest := frames; len(rest) > 1; {
		left, right := r.outLeft[:min(len(rest)/2, outChunk)], r.outRight[:min(len(rest)/2, outChunk)]
		r.rack.Fill(left, right)
		for i := range left {
			rest[2*i], rest[2*i+1] = left[i], right[i]
		}
		rest = rest[2*len(left):]
	}
	return len(frames) / 2
}
