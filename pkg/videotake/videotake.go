// Package videotake records the picture and the sound of a rack as they are made: a WebM
// through ffmpeg, or a GIF with no other program. What draws and what plays hand over a
// frame or a stretch of sound and go on at once. A frame that comes while the encoder is
// busy is dropped, and the times of the rest stay as they were.
package videotake

import (
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Take is one being made. All of it but End returns at once, from any goroutine.
type Take interface {
	// Size is what every frame is.
	Size() image.Point
	// Look, called now and then, goes on with the sound where the speakers give none.
	Look(at time.Time)
	// FrameDue reports whether a frame made at at is wanted, and counts it as made.
	FrameDue(at time.Time) bool
	// FrameBuffer is a picture to draw a frame in, for FrameTake, or nil with the
	// encoder too far behind for another: the frame is dropped then.
	FrameBuffer() *image.RGBA
	// FrameTake takes m, of FrameBuffer, as the picture at at. Frames come in order.
	FrameTake(m *image.RGBA, at time.Time)
	// SoundTake takes what the speakers were given at at.
	SoundTake(l, r []float32, at time.Time)
	// Frames is how many frames it has.
	Frames() int
	// Ended is closed once it can take no more, by an error or a full GIF.
	Ended() <-chan struct{}
	// End finishes the file, with the last picture held until at.
	End(at time.Time) Written
}

// Written is what a take came out as.
type Written struct {
	File   string
	Bytes  int
	Length time.Duration
	// Err is why there is no file, or with File set, why it ended early.
	Err error
}

// ErrNoFrames is a take in which nothing was drawn.
var ErrNoFrames = errors.New("the take has no frames: nothing drew the scene while it ran")

// framesMost is how many frames wait for the encoder, the one it has with them.
const framesMost = 5

// framePool is the pictures frames are drawn in, which come back once they are encoded.
type framePool chan *image.RGBA

func newFramePool(size image.Point) framePool {
	p := make(framePool, framesMost)
	for range framesMost {
		p <- image.NewRGBA(image.Rectangle{Max: size})
	}
	return p
}

func (p framePool) take() *image.RGBA {
	select {
	case m := <-p:
		return m
	default:
		return nil
	}
}

func (p framePool) back(m *image.RGBA) {
	if m == nil {
		return
	}
	select {
	case p <- m:
	default:
	}
}

// framePace says when the next frame is due, rate times a second at most.
type framePace struct {
	every time.Duration
	next  time.Time
}

// paceEarly is how much sooner a frame may come, as a window's frames are not evenly
// apart.
const paceEarly = 4 * time.Millisecond

func (p *framePace) due(at time.Time) bool { return !at.Before(p.next.Add(-paceEarly)) }

func (p *framePace) taken(at time.Time) {
	if p.next = p.next.Add(p.every); p.next.Before(at) {
		p.next = at.Add(p.every - paceEarly)
	}
}

// FileNew makes the file for a take begun at start in dir, "" for the working directory,
// under a name of its own, never one that is there.
func FileNew(dir string, start time.Time, ext string) (*os.File, error) {
	const namesMost = 1000
	name := "chaosrack-" + start.Format("20060102-150405")
	for n := 1; ; n++ {
		file := name
		if n > 1 {
			file += "-" + strconv.Itoa(n)
		}
		f, err := os.OpenFile(filepath.Join(dir, file+"."+ext), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644) //nolint:gosec // a take, for the user to open
		if !errors.Is(err, os.ErrExist) {
			return f, err
		}
		if n >= namesMost {
			return nil, fmt.Errorf("%s: %w", name, os.ErrExist)
		}
	}
}

// FileWrite writes b as FileNew's file, and says where it is.
func FileWrite(dir string, start time.Time, ext string, b []byte) (string, error) {
	f, err := FileNew(dir, start, ext)
	if err != nil {
		return "", err
	}
	name := pathFull(f.Name())
	if _, err = f.Write(b); err == nil {
		err = f.Close()
	} else {
		f.Close() //nolint:errcheck,gosec // it is not kept
	}
	if err != nil {
		os.Remove(name) //nolint:errcheck,gosec // half a file is of no use
		return "", err
	}
	return name, nil
}

// pathFull is name with its directory, where that can be told.
func pathFull(name string) string {
	if abs, err := filepath.Abs(name); err == nil {
		return abs
	}
	return name
}
