package videotake

import (
	"bytes"
	"image"
	"image/gif"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/gifenc"
)

// gifPalette is how many frames share a palette, made of their own colors: a second or
// so of them, as only their pictures wait at full depth.
const gifPalette = 12

// gifTake is a Take in memory, written as it ends.
type gifTake struct {
	dir   string
	size  image.Point
	most  int
	start time.Time
	pool  framePool
	in    chan gifFrame
	ended chan struct{}
	done  chan struct{}

	mu    sync.Mutex
	pace  framePace
	taken int
	over  bool

	// The rest is the goroutine's, and End's once that is done.
	pictures []*image.Paletted
	at       []time.Time
}

type gifFrame struct {
	m  *image.RGBA
	at time.Time
}

// GIFStart starts a take of frames of size, fps a second and most of them, for a new
// file in dir.
func GIFStart(dir string, size image.Point, fps, most int, start time.Time) Take {
	t := &gifTake{
		dir: dir, size: size, most: most, start: start, pool: newFramePool(size),
		in: make(chan gifFrame, framesMost), ended: make(chan struct{}), done: make(chan struct{}),
		pace: framePace{every: time.Second / time.Duration(fps), next: start},
	}
	go t.palettize()
	return t
}

func (t *gifTake) Size() image.Point                     { return t.size }
func (t *gifTake) Ended() <-chan struct{}                { return t.ended }
func (t *gifTake) Look(time.Time)                        {}
func (t *gifTake) SoundTake(_, _ []float32, _ time.Time) {}
func (t *gifTake) FrameBuffer() *image.RGBA              { return t.pool.take() }

func (t *gifTake) FrameDue(at time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.over || t.taken >= t.most || !t.pace.due(at) {
		return false
	}
	t.pace.taken(at)
	return true
}

func (t *gifTake) Frames() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.taken
}

func (t *gifTake) FrameTake(m *image.RGBA, at time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.over || t.taken >= t.most {
		t.pool.back(m)
		return
	}
	select {
	case t.in <- gifFrame{m, at}:
	default:
		t.pool.back(m)
		return
	}
	t.taken++
	if t.taken == t.most {
		close(t.ended)
	}
}

// palettize turns the frames into a GIF's as they come.
func (t *gifTake) palettize() {
	defer close(t.done)
	var wait []*image.RGBA
	flush := func() {
		if len(wait) == 0 {
			return
		}
		palette, memo := gifenc.AdaptivePalette(wait), map[uint32]uint8{}
		for _, m := range wait {
			t.pictures = append(t.pictures, gifenc.Palettize(m, palette, memo))
		}
		wait = wait[:0]
	}
	for f := range t.in {
		kept := image.NewRGBA(f.m.Rect)
		copy(kept.Pix, f.m.Pix)
		t.pool.back(f.m)
		t.at = append(t.at, f.at)
		if wait = append(wait, kept); len(wait) == gifPalette {
			flush()
		}
	}
	flush()
}

func (t *gifTake) End(at time.Time) Written {
	t.mu.Lock()
	if !t.over {
		t.over = true
		close(t.in)
	}
	t.mu.Unlock()
	<-t.done
	if len(t.pictures) == 0 {
		return Written{Err: ErrNoFrames}
	}
	if full := t.at[0].Add(time.Duration(t.most) * t.pace.every); len(t.at) == t.most && at.After(full) {
		at = full
	}
	g := &gif.GIF{Image: t.pictures}
	// A GIF's times are hundredths of a second, each rounded from the take's start so that
	// they do not add up to another length.
	hundredths := func(at time.Time) int { return int(at.Sub(t.at[0]).Milliseconds() / 10) }
	for i := range t.at {
		next := at
		if i+1 < len(t.at) {
			next = t.at[i+1]
		}
		g.Delay = append(g.Delay, max(hundredths(next)-hundredths(t.at[i]), 2))
	}
	w := Written{Length: at.Sub(t.at[0])}
	var b bytes.Buffer
	if w.Err = gif.EncodeAll(&b, g); w.Err == nil {
		w.Bytes = b.Len()
		w.File, w.Err = FileWrite(t.dir, t.start, "gif", b.Bytes())
	}
	return w
}
