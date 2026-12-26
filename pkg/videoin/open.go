//go:build !js || canvasonly

package videoin

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"  // a still to read as the camera
	_ "image/jpeg" // a still to read as the camera
	_ "image/png"  // a still to read as the camera
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// DeviceDefault is the camera CAM opens natively when none is named.
const DeviceDefault = "/dev/video0"

// Open starts the camera spec names: a V4L2 device (/dev/videoN, Linux
// only), a y4m file, a still image (.png, .jpg, .gif), or any other video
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
	switch strings.ToLower(filepath.Ext(spec)) {
	case ".y4m":
		return y4mFileOpen(spec)
	case ".png", ".jpg", ".jpeg", ".gif":
		return stillOpen(spec)
	}
	return ffmpegOpen(spec, "-stream_loop", "-1")
}

// OpenOnce plays the video at path through ffmpeg, from start seconds into it to
// its end, where its last frame stays.
func OpenOnce(path string, start float64) (Source, error) {
	return ffmpegOpen(path, "-ss", strconv.FormatFloat(start, 'f', 3, 64))
}

// still is one picture as a camera that never changes.
type still struct{ latest }

func stillOpen(path string) (Source, error) {
	f, err := os.Open(path) //nolint:gosec // the file the operator named
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // read only
	m, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	rgba := image.NewRGBA(m.Bounds())
	draw.Draw(rgba, rgba.Rect, m, m.Bounds().Min, draw.Src)
	w, h := FitSize(rgba.Rect.Dx(), rgba.Rect.Dy())
	s := &still{}
	only := Scaled(rgba, w, h)
	only.Still = true
	s.put(only)
	return s, nil
}

func (s *still) Close() error { return nil }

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

// ffmpegOpen plays any video file ffmpeg reads, converted to y4m in a
// pipe, scaled to fit, read as the options how say.
func ffmpegOpen(path string, how ...string) (Source, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	bin, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, fmt.Errorf("%s: only y4m files and stills are read without ffmpeg, which is not on the PATH", path)
	}
	ctx, cancel := context.WithCancel(context.Background())
	scale := fmt.Sprintf("scale='min(%d,iw)':'min(%d,ih)':force_original_aspect_ratio=decrease", WidthMax, HeightMax)
	args := append([]string{"-nostdin", "-loglevel", "error"}, how...)
	args = append(args, "-i", path, "-vf", scale, "-an", "-f", "yuv4mpegpipe", "-pix_fmt", "yuv420p", "-")
	cmd := exec.CommandContext(ctx, bin, args...) //nolint:gosec // the file the operator named, as one argument
	out, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	said := &headWriter{most: 2048}
	cmd.Stderr = said
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("ffmpeg: %w", err)
	}
	y, err := y4mOpen(out)
	if err != nil {
		cancel()
		cmd.Wait() //nolint:errcheck,gosec // ffmpeg says why on stderr
		if why := strings.TrimSpace(string(said.b)); why != "" {
			return nil, fmt.Errorf("ffmpeg: %s", why)
		}
		return nil, fmt.Errorf("%s through ffmpeg: %w", path, err)
	}
	p := &player{stop: make(chan struct{}), done: make(chan struct{})}
	p.close = func() error {
		cancel()
		return nil
	}
	go func() {
		p.play(nil, y, false)
		cancel()
		cmd.Wait() //nolint:errcheck,gosec // stopped on purpose, or its error is the stream's
	}()
	return p, nil
}

// headWriter keeps the first most bytes written to it.
type headWriter struct {
	b    []byte
	most int
}

func (w *headWriter) Write(p []byte) (int, error) {
	w.b = append(w.b, p[:min(len(p), w.most-len(w.b))]...)
	return len(p), nil
}
