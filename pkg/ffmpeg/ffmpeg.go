//go:build !js || canvasonly

// Package ffmpeg runs the program ffmpeg as a child, for what the rack does not
// decode itself.
package ffmpeg

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// ErrMissing is that there is no ffmpeg on this machine.
var ErrMissing = errors.New("needs ffmpeg, which is not installed")

// Program is the program run. Tests change it.
var Program = "ffmpeg"

// Find is where the program is, or ErrMissing.
func Find() (string, error) {
	bin, err := exec.LookPath(Program)
	if err != nil {
		return "", ErrMissing
	}
	return bin, nil
}

// Name is the file at path as an argument: a name with a colon or a dash in it
// is then neither an address nor an option.
func Name(path string) string { return "file:" + path }

const (
	// saidMost is how much of what it says is kept, and endWait how long it may
	// hold its pipes once it is ended.
	saidMost = 8 << 10
	endWait  = time.Second
)

// Run is ffmpeg running.
type Run struct {
	// Outs are the pipes it writes, as the arguments name them (Out).
	Outs []io.Reader
	cmd  *exec.Cmd
	stop context.CancelFunc
	ends []*os.File
	said headBuffer
}

// Out is the argument that names output i of a Run.
func Out(i int) string {
	if i == 0 {
		return "pipe:1"
	}
	return fmt.Sprintf("pipe:%d", 2+i)
}

// Start runs ffmpeg with args and outs outputs until ctx ends, or this process
// does, as its pipes go then. More than one output is not to be had on Windows.
func Start(ctx context.Context, outs int, args ...string) (*Run, error) {
	r, _, err := start(ctx, outs, false, args)
	return r, err
}

// StartFed runs ffmpeg with args on what is written to in, its pipe:0, until in is
// closed. It gives way to other programs and is left alone by the terminal's Ctrl+C.
func StartFed(ctx context.Context, args ...string) (r *Run, in io.WriteCloser, err error) {
	return start(ctx, 0, true, args)
}

func start(ctx context.Context, outs int, fed bool, args []string) (*Run, io.WriteCloser, error) {
	bin, err := Find()
	if err != nil {
		return nil, nil, err
	}
	ctx, stop := context.WithCancel(ctx)
	r := &Run{stop: stop, said: headBuffer{most: saidMost}}
	fail := func(err error) (*Run, io.WriteCloser, error) {
		r.endsClose()
		stop()
		return nil, nil, err
	}
	args = append([]string{"-nostdin", "-hide_banner", "-loglevel", "error"}, args...)
	r.cmd = exec.CommandContext(ctx, bin, args...) //nolint:gosec // no shell, and each caller names a file or an address as one argument
	r.cmd.WaitDelay, r.cmd.Stderr = endWait, &r.said
	var in io.WriteCloser
	if fed {
		OwnGroup(r.cmd)
		if in, err = r.cmd.StdinPipe(); err != nil {
			return fail(err)
		}
	}
	for i := range outs {
		if i == 0 {
			first, err := r.cmd.StdoutPipe()
			if err != nil {
				return fail(err)
			}
			r.Outs = []io.Reader{first}
			continue
		}
		read, write, err := os.Pipe()
		if err != nil {
			return fail(err)
		}
		r.Outs, r.ends = append(r.Outs, read), append(r.ends, read)
		r.cmd.ExtraFiles = append(r.cmd.ExtraFiles, write)
	}
	err = r.cmd.Start()
	for _, write := range r.cmd.ExtraFiles {
		write.Close() //nolint:errcheck,gosec // the child has its own
	}
	if err != nil {
		return fail(fmt.Errorf("ffmpeg: %w", err))
	}
	if fed {
		yield(r.cmd)
	}
	return r, in, nil
}

func (r *Run) endsClose() {
	for _, end := range r.ends {
		end.Close() //nolint:errcheck,gosec // read only
	}
}

// Stop ends it. Wait is still to be called.
func (r *Run) Stop() { r.stop() }

// Wait waits for its end, once its outputs are read or it is stopped, and answers
// what it said was wrong.
func (r *Run) Wait() error {
	err := r.cmd.Wait()
	r.stop()
	r.endsClose()
	if said := r.said.last(); err != nil && said != "" {
		return errors.New(said)
	}
	return err
}

// headBuffer keeps the first most bytes written to it.
type headBuffer struct {
	bytes.Buffer
	most int
}

func (b *headBuffer) Write(p []byte) (int, error) {
	b.Buffer.Write(p[:max(min(len(p), b.most-b.Len()), 0)])
	return len(p), nil
}

// last is the last line said.
func (b *headBuffer) last() string {
	lines := strings.Split(strings.TrimSpace(b.String()), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// Said is what ffmpeg says of the file or address in, which it says before it asks
// for an output.
func Said(ctx context.Context, in string) string {
	bin, err := Find()
	if err != nil {
		return ""
	}
	said, _ := exec.CommandContext(ctx, bin, "-nostdin", "-hide_banner", "-i", in).CombinedOutput() //nolint:errcheck,gosec // it ends with an error for want of an output
	return string(said)
}

var helps sync.Map // by program and topic

// Help is what the program says of topic.
func Help(ctx context.Context, topic string) string {
	bin, err := Find()
	if err != nil {
		return ""
	}
	key := bin + " " + topic
	if said, ok := helps.Load(key); ok {
		return said.(string) //nolint:errcheck,forcetypeassert // stored below
	}
	said, err := exec.CommandContext(ctx, bin, "-hide_banner", "-h", topic).Output() //nolint:gosec // a topic of the caller's own
	if err == nil {
		helps.Store(key, string(said))
	}
	return string(said)
}

// Said is what it has said was wrong, once Wait has answered.
func (r *Run) Said() string { return r.said.String() }
