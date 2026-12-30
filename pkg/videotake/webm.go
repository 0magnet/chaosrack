//go:build !js

package videotake

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/0magnet/chaosrack/pkg/ffmpeg"
)

// WebMReady is why a WebM cannot be recorded here, or nil.
func WebMReady() error {
	if _, err := ffmpeg.Find(); err != nil {
		return errors.New("WebM needs ffmpeg: install the package ffmpeg, or put FORMAT at gif")
	}
	return nil
}

const (
	// soundWaitsMost is how much sound waits for the encoder, in seconds. One that is
	// further behind is not coming back.
	soundWaitsMost = 20
	// soundBlock is how many seconds of sound go in a block, a whole number of
	// milliseconds.
	soundBlock = 0.02
	// soundSample is the bytes of a sample, two sides of 32 bits.
	soundSample = 8
	// endWait is how long ffmpeg may take to finish the file.
	endWait = 20 * time.Second
)

// webM is a Take through ffmpeg.
type webM struct {
	size   image.Point
	rate   int
	file   string
	run    *ffmpeg.Run
	in     io.WriteCloser
	pool   framePool
	frames chan webMFrame
	sound  chan struct{} // there is some to write
	enough chan struct{} // no more comes
	ended  chan struct{} // the encoder is gone, or behind for good
	done   chan struct{} // ffmpeg has ended
	late   atomic.Bool   // it was stopped for taking too long to

	mu      sync.Mutex
	pace    framePace
	clock   soundClock
	pcm     []byte // sound that waits
	last    int64  // the last frame's millisecond
	taken   int
	over    bool
	err     error
	lastEnd float64
}

// webMFrame is a frame and its place in the file, in milliseconds.
type webMFrame struct {
	m  *image.RGBA
	ms int64
}

// WebMStart starts a take of frames of size, even both ways, and sound at rate, into a
// new file in dir. bits is how many a second the picture gets, fps the most frames.
func WebMStart(dir string, size image.Point, rate, fps, bits int, start time.Time) (Take, error) {
	if err := WebMReady(); err != nil {
		return nil, err
	}
	f, err := FileNew(dir, start, "webm")
	if err != nil {
		return nil, err
	}
	name := pathFull(f.Name())
	f.Close() //nolint:errcheck,gosec // empty: ffmpeg writes it
	video, sound := ffmpeg.WebMLiveArgs(bits)
	args := []string{"-y", "-f", "matroska", "-probesize", "4096", "-analyzeduration", "0", "-i", "pipe:0",
		"-map", "0:v:0", "-map", "0:a:0",
		// A player takes a picture this size for BT.709's colors, which the file then says too.
		"-vf", "scale=out_color_matrix=bt709:out_range=tv", "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", "-color_range", "tv",
		"-enc_time_base:v", "1:1000"}
	args = append(append(args, video...), sound...)
	args = append(args, "-cluster_time_limit", "1000", "-flush_packets", "1", "-f", "webm", ffmpeg.Name(name))
	run, in, err := ffmpeg.StartFed(context.Background(), args...)
	if err != nil {
		os.Remove(name) //nolint:errcheck,gosec // empty
		return nil, err
	}
	t := &webM{
		size: size, rate: rate, file: name, run: run, in: in, pool: newFramePool(size),
		frames: make(chan webMFrame, framesMost), sound: make(chan struct{}, 1), enough: make(chan struct{}),
		ended: make(chan struct{}), done: make(chan struct{}),
		pace: framePace{every: time.Second / time.Duration(fps), next: start}, clock: soundClock{rate: rate, start: start}, last: -1,
	}
	go t.write()
	return t, nil
}

func (t *webM) Size() image.Point      { return t.size }
func (t *webM) Ended() <-chan struct{} { return t.ended }

func (t *webM) FrameDue(at time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.over || t.err != nil || !t.pace.due(at) {
		return false
	}
	t.pace.taken(at)
	return true
}

func (t *webM) Look(at time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.over && t.err == nil {
		t.soundOwed(t.clock.silence(at))
	}
}

func (t *webM) FrameBuffer() *image.RGBA { return t.pool.take() }

func (t *webM) Frames() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.taken
}

func (t *webM) FrameTake(m *image.RGBA, at time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.over || t.err != nil {
		t.pool.back(m)
		return
	}
	t.frameQueue(m, t.clock.at(at))
}

// frameQueue has m written at seconds. Called with t.mu held.
func (t *webM) frameQueue(m *image.RGBA, seconds float64) {
	t.last = max(int64(math.Round(seconds*1000)), t.last+1)
	select {
	case t.frames <- webMFrame{m, t.last}:
		t.taken++
	default:
		t.pool.back(m)
	}
}

func (t *webM) SoundTake(l, r []float32, at time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.over || t.err != nil {
		return
	}
	t.soundOwed(t.clock.fill(len(l), at))
	for i := range l {
		t.pcm = binary.LittleEndian.AppendUint32(t.pcm, math.Float32bits(max(-1, min(1, l[i]))))
		t.pcm = binary.LittleEndian.AppendUint32(t.pcm, math.Float32bits(max(-1, min(1, r[i]))))
	}
	if len(t.pcm) > soundWaitsMost*t.rate*soundSample {
		t.fail(errors.New("the encoder did not keep up"))
		return
	}
	t.soundTell()
}

// soundOwed has n samples of silence written. Called with t.mu held.
func (t *webM) soundOwed(n int) {
	if n <= 0 {
		return
	}
	t.pcm = append(t.pcm, make([]byte, n*soundSample)...)
	t.soundTell()
}

func (t *webM) soundTell() {
	select {
	case t.sound <- struct{}{}:
	default:
	}
}

// fail ends the take for err. Called with t.mu held.
func (t *webM) fail(err error) {
	if t.err == nil {
		t.err = err
		close(t.ended)
	}
}

// write feeds ffmpeg until no more comes or it is gone, and waits for its end.
func (t *webM) write() {
	defer close(t.done)
	out := matroskaWriter{w: t.in}
	err := out.start(t.size.X, t.size.Y, t.rate)
	block := int(soundBlock*float64(t.rate)) * soundSample
	var pcm []byte
	at := 0 // the samples written
	soundOut := func(all bool) error {
		t.mu.Lock()
		pcm = append(pcm, t.pcm...)
		t.pcm = t.pcm[:0]
		t.mu.Unlock()
		from := 0
		for err == nil && (len(pcm)-from >= block || all && from < len(pcm)) {
			b := pcm[from:min(from+block, len(pcm))]
			err = out.block(matroskaSound, int64(at)*1000/int64(t.rate), b)
			from, at = from+len(b), at+len(b)/soundSample
		}
		pcm = append(pcm[:0], pcm[from:]...)
		return err
	}
	picture := func(f webMFrame) error {
		if err := soundOut(false); err != nil {
			return err
		}
		return out.block(matroskaVideo, f.ms, f.m.Pix)
	}
	var kept *image.RGBA // the last frame written, for End to hold
	keep := func(m *image.RGBA) { t.pool.back(kept); kept = m }
	for more := true; more && err == nil; {
		select {
		case f := <-t.frames:
			err = picture(f)
			keep(f.m)
		case <-t.sound:
			err = soundOut(false)
		case <-t.enough:
			more = false
		case <-t.ended:
			more = false
		}
	}
	for more := true; more && err == nil; {
		select {
		case f := <-t.frames:
			err = picture(f)
			keep(f.m)
		default:
			more = false
		}
	}
	t.mu.Lock()
	gone, hold, last := t.err, int64(math.Round(t.lastEnd*1000)), t.last
	t.mu.Unlock()
	if err == nil && gone == nil && kept != nil && hold > last {
		err = out.block(matroskaVideo, hold, kept.Pix)
	}
	if err == nil {
		err = soundOut(true)
	}
	if closed := t.in.Close(); err == nil && !errors.Is(closed, os.ErrClosed) {
		err = closed
	}
	said := t.run.Wait()
	switch {
	case t.late.Load():
		err = errors.New("ffmpeg did not finish the file")
	case said != nil:
		err = fmt.Errorf("ffmpeg ended by itself: %w", said)
	case err != nil:
		err = fmt.Errorf("ffmpeg ended by itself: %w", err)
	}
	t.mu.Lock()
	if err != nil {
		t.fail(err)
	}
	t.mu.Unlock()
}

func (t *webM) End(at time.Time) Written {
	t.mu.Lock()
	if !t.over {
		t.over = true
		t.soundOwed(t.clock.silenceOver(at, 0.1))
		t.lastEnd = t.clock.at(at)
		close(t.enough)
	}
	length, taken := t.lastEnd, t.taken
	if t.err != nil {
		length = float64(t.last) / 1000
	}
	t.mu.Unlock()
	// An encoder that hangs holds up the writing too, so the wait is counted from here.
	stop := time.AfterFunc(endWait, func() {
		t.late.Store(true)
		t.run.Stop()
	})
	<-t.done
	stop.Stop()
	t.mu.Lock()
	defer t.mu.Unlock()
	w := Written{File: t.file, Length: time.Duration(length * float64(time.Second)), Err: t.err}
	if st, err := os.Stat(t.file); err == nil {
		w.Bytes = int(st.Size())
	}
	if taken == 0 || w.Bytes == 0 {
		os.Remove(t.file) //nolint:errcheck,gosec // nothing in it
		w.File = ""
		if w.Err == nil {
			w.Err = ErrNoFrames
		}
	}
	return w
}
