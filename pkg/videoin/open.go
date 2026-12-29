//go:build !js || canvasonly

package videoin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/ffmpeg"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// DeviceDefault is the camera CAM opens natively when none is named.
const DeviceDefault = "/dev/video0"

// Open starts the camera spec names: a V4L2 device (/dev/videoN, Linux
// only), a y4m file, a still image (OpenStill), or any other video
// file through ffmpeg, which must be on the PATH, or an Open Media
// Transport source, omt:ADDRESS (omt.go). A file plays at its own frame
// rate, over again from the start at its end.
func Open(spec string) (Source, error) {
	if spec == "" {
		spec = DeviceDefault
	}
	if address, ok := omtSpec(spec); ok {
		return omtOpen(address)
	}
	if strings.HasPrefix(spec, "/dev/") {
		return deviceOpen(spec)
	}
	switch ext := strings.ToLower(filepath.Ext(spec)); {
	case ext == ".y4m":
		return y4mFileOpen(spec)
	case videodeck.Picture(spec, ""):
		return OpenStill(spec)
	}
	return ffmpegOpen(spec, "-stream_loop", "-1")
}

// OpenOnce plays the video at path through ffmpeg, from start seconds into it to
// its end, where its last frame stays.
func OpenOnce(path string, start float64) (Source, error) {
	return ffmpegOpen(path, "-ss", strconv.FormatFloat(start, 'f', 3, 64))
}

// player plays a y4m stream at its frame rate in a goroutine of its own.
type player struct {
	latest
	stop chan struct{}
	done chan struct{}
	// close is what stops the stream's reader.
	close func() error
}

func (p *player) Close() error {
	select {
	case <-p.stop:
	default:
		close(p.stop)
	}
	err := p.close()
	<-p.done
	return err
}

// play reads frames from open's stream at their rate until stop, opening
// it again at its end when loop is set.
func (p *player) play(open func() (*y4mReader, error), y *y4mReader, loop bool) {
	defer close(p.done)
	period := time.Duration(float64(time.Second) / y.fps())
	next := time.Now()
	frames := 0 // read since the stream was last opened
	for {
		f, err := y.next()
		if errors.Is(err, io.EOF) && loop {
			if frames == 0 {
				p.fail(errors.New("the file holds no whole frame"))
				return
			}
			frames = 0
			if y, err = open(); err == nil {
				continue
			}
		}
		if err != nil {
			select {
			case <-p.stop:
			default:
				p.fail(err)
			}
			return
		}
		p.put(f)
		frames++
		next = next.Add(period)
		if d := time.Until(next); d > 0 {
			select {
			case <-p.stop:
				return
			case <-time.After(d):
			}
		} else {
			next = time.Now()
			select {
			case <-p.stop:
				return
			default:
			}
		}
	}
}

func y4mFileOpen(path string) (Source, error) {
	var file *os.File
	open := func() (*y4mReader, error) {
		if file != nil {
			file.Close() //nolint:errcheck,gosec // read only, opened again
		}
		f, err := os.Open(path) //nolint:gosec // the file the operator named
		if err != nil {
			return nil, err
		}
		file = f
		return y4mOpen(f)
	}
	y, err := open()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	p := &player{stop: make(chan struct{}), done: make(chan struct{})}
	p.close = func() error { return nil }
	go func() {
		p.play(open, y, true)
		file.Close() //nolint:errcheck,gosec // read only
	}()
	return p, nil
}

// FitFilter is ffmpeg's filter that brings a picture down to WidthMax by
// HeightMax, its shape kept.
var FitFilter = fmt.Sprintf("scale='min(%d,iw)':'min(%d,ih)':force_original_aspect_ratio=decrease", WidthMax, HeightMax)

// ffmpegOpen plays any video file ffmpeg reads, converted to y4m in a
// pipe, scaled to fit, read as the options how say.
func ffmpegOpen(path string, how ...string) (Source, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	p, err := ffmpegPlay(path, slices.Concat(how, []string{"-i", ffmpeg.Name(path)}))
	if errors.Is(err, ffmpeg.ErrMissing) {
		return nil, fmt.Errorf("%s: only y4m files and stills are read without ffmpeg, which is not on the PATH", path)
	}
	return p, err
}

// screenRate is how many frames a second a screen is read at.
const screenRate = "30"

// OpenScreen reads window id of the X server display, or with 0 its whole screen,
// through ffmpeg.
func OpenScreen(display string, id uint32) (Source, error) {
	how := []string{"-f", "x11grab", "-framerate", screenRate}
	if id != 0 {
		how = append(how, "-window_id", strconv.FormatUint(uint64(id), 10))
	}
	return ffmpegPlay("the screen", append(how, "-i", display))
}

// ffmpegPlay plays what ffmpeg reads with the options and the input in, called name.
func ffmpegPlay(name string, in []string) (Source, error) {
	args := slices.Concat(in, []string{"-vf", FitFilter, "-an", "-f", "yuv4mpegpipe", "-pix_fmt", "yuv420p", ffmpeg.Out(0)})
	run, err := ffmpeg.Start(context.Background(), 1, args...)
	if err != nil {
		return nil, err
	}
	y, err := y4mOpen(run.Outs[0])
	if err != nil {
		run.Stop()
		if why := run.Wait(); why != nil && why.Error() != "signal: killed" {
			return nil, fmt.Errorf("ffmpeg: %w", why)
		}
		return nil, fmt.Errorf("%s through ffmpeg: %w", name, err)
	}
	p := &player{stop: make(chan struct{}), done: make(chan struct{})}
	p.close = func() error {
		run.Stop()
		return nil
	}
	go func() {
		p.play(nil, y, false)
		run.Stop()
		run.Wait() //nolint:errcheck,gosec // stopped on purpose, or its error is the stream's
	}()
	return p, nil
}

// Y4M is a picture as ffmpeg writes it to a pipe.
type Y4M struct{ read *y4mReader }

// Y4MOpen reads r's header.
func Y4MOpen(r io.Reader) (*Y4M, error) {
	y, err := y4mOpen(r)
	return &Y4M{y}, err
}

// Next is the next frame, io.EOF after the last.
func (y *Y4M) Next() (*Frame, error) { return y.read.next() }
