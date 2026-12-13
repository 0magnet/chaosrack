package tabshell

import (
	"io"
	"sync"
)

// stdinQueue is the running command's stdin: what is typed, in order. Adding
// never waits, as the tab's input must not, and a full queue drops.
type stdinQueue struct {
	mu     sync.Mutex
	more   *sync.Cond
	items  []stdinItem
	size   int // bytes queued
	cmd    int // the line running now
	closed bool
}

type stdinItem struct {
	b    []byte
	cmd  int
	wake bool // makes a waiting Read return with nothing
	// interrupt ends a Read of the line cmd as at the end of its input:
	// Ctrl+C, which cancels the line, cannot reach one blocked in a read
	// otherwise. A later line does not see it.
	interrupt bool
}

// stdinQueueLimit is more than a person types ahead.
const stdinQueueLimit = 1 << 20

func stdinQueueNew() *stdinQueue {
	q := &stdinQueue{}
	q.more = sync.NewCond(&q.mu)
	return q
}

func (q *stdinQueue) push(it stdinItem) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed || q.size+len(it.b) > stdinQueueLimit {
		return
	}
	it.cmd = q.cmd
	q.items = append(q.items, it)
	q.size += len(it.b)
	q.more.Signal()
}

// next starts a new line: an interrupt meant for the last one goes.
func (q *stdinQueue) next() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.cmd++
}

func (q *stdinQueue) close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	q.more.Broadcast()
}

// Read waits for input and returns it.
func (q *stdinQueue) Read(p []byte) (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for {
		for len(q.items) > 0 && (q.items[0].interrupt || q.items[0].wake) && q.items[0].cmd != q.cmd {
			q.items = q.items[1:]
		}
		if len(q.items) > 0 {
			it := &q.items[0]
			switch {
			case it.interrupt:
				q.items = q.items[1:]
				return 0, io.EOF
			case it.wake:
				q.items = q.items[1:]
				return 0, nil
			}
			n := copy(p, it.b)
			it.b = it.b[n:]
			q.size -= n
			if len(it.b) == 0 {
				q.items = q.items[1:]
			}
			return n, nil
		}
		if q.closed {
			return 0, io.EOF
		}
		q.more.Wait()
	}
}
