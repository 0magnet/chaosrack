//go:build !js || canvasonly

package videoin

import "sync"

// latest keeps a source's newest frame and its error, for any goroutine.
type latest struct {
	mu    sync.Mutex
	frame *Frame
	err   error
	seq   uint64
}

func (l *latest) Frame() *Frame {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.frame
}

func (l *latest) Err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}

// put makes f the newest frame, numbering it.
func (l *latest) put(f *Frame) {
	l.mu.Lock()
	l.seq++
	f.Seq = l.seq
	l.frame = f
	l.mu.Unlock()
}

func (l *latest) fail(err error) {
	l.mu.Lock()
	if l.err == nil {
		l.err = err
	}
	l.mu.Unlock()
}
