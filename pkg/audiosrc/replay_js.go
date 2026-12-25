//go:build js && wasm && !canvasonly

package audiosrc

import "syscall/js"

// Replayer is a feed whose samples can be read a second time, to be heard,
// without taking any from the reader that drains it.
type Replayer interface {
	// Replay copies what came after *cursor into l and r and moves it on. A
	// cursor below 0 starts at the newest.
	Replay(cursor *int, l, r []float32) int
}

// follow copies what came after *cursor into dst, and moves it on.
func (r *ring) follow(cursor *int, dst []float32) int {
	if *cursor < 0 || *cursor > r.writeTotal {
		*cursor = r.writeTotal
	}
	*cursor = max(*cursor, r.writeTotal-len(r.buf))
	n := min(r.writeTotal-*cursor, len(dst))
	for i := range n {
		dst[i] = r.buf[(*cursor+i)%len(r.buf)]
	}
	*cursor += n
	return n
}

func (s *stereoRings) replay(cursor *int, l, r []float32) int {
	if s.l == nil {
		n := s.fold.follow(cursor, l)
		copy(r[:n], l[:n])
		return n
	}
	at := *cursor
	n := s.l.follow(cursor, l)
	s.r.follow(&at, r[:n])
	return n
}

// Replay implements Replayer.
func (w *wsSource) Replay(cursor *int, l, r []float32) int {
	w.pump()
	return w.rings.replay(cursor, l, r)
}

// Replay implements Replayer.
func (w *wtSource) Replay(cursor *int, l, r []float32) int {
	if f, ok := w.fallback.(Replayer); ok {
		return f.Replay(cursor, l, r)
	}
	w.pump()
	return w.rings.replay(cursor, l, r)
}

// Replay implements Replayer, with the feed alone.
func (d *direct) Replay(cursor *int, l, r []float32) int {
	if f, ok := d.Source.(Replayer); ok {
		return f.Replay(cursor, l, r)
	}
	return 0
}

// MicNode is the microphone s captures, in its context, or undefined.
func MicNode(s Source) js.Value {
	if m, ok := s.(*micSource); ok && m.Ready() && m.stream.Truthy() {
		return m.src
	}
	return js.Undefined()
}
