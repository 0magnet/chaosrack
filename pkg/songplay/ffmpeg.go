//go:build !js

package songplay

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ErrNoDecoder is a song of a kind that takes ffmpeg, where there is none.
var ErrNoDecoder = errors.New("needs ffmpeg, which is not installed")

// ffmpegNamed is the program that reads what the rack cannot. Tests change it.
var ffmpegNamed = "ffmpeg"

// ffmpegRead reads the file at path to its end through ffmpeg.
func (s *Song) ffmpegRead(ctx context.Context, path string, from float64, rate int) error {
	bin, err := exec.LookPath(ffmpegNamed)
	if err != nil {
		return ErrNoDecoder
	}
	// file: keeps a name with a colon in it from being an address.
	in := "file:" + path
	length := ffmpegLength(ctx, bin, in)
	args := []string{"-nostdin", "-loglevel", "error"}
	if start := s.lengthSet(length, from); start > 0 {
		args = append(args, "-ss", strconv.FormatFloat(start, 'f', 3, 64))
	}
	args = append(args, "-i", in, "-map", "0:a:0", "-f", "f32le", "-ac", "2", "-ar", strconv.Itoa(rate), "-")
	cmd := exec.CommandContext(ctx, bin, args...) //nolint:gosec // a song in the folder the operator named, as one argument
	cmd.WaitDelay = time.Second
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ffmpeg: %w", err)
	}
	defer cmd.Wait() //nolint:errcheck // what it brought says whether it could
	read, buf, brought := bufio.NewReader(out), make([]byte, 8*4096), false
	for {
		n, err := io.ReadFull(read, buf)
		p := make([]float32, n/8*2)
		for i := range p {
			p[i] = math.Float32frombits(binary.LittleEndian.Uint32(buf[4*i:]))
		}
		samplesClean(p)
		brought = brought || len(p) > 0
		if perr := s.put(ctx, p, rate); perr != nil {
			return perr
		}
		if err != nil {
			if !brought && from == 0 {
				return fmt.Errorf("%s is not a song ffmpeg reads", filepath.Base(path))
			}
			return nil
		}
	}
}

// ffmpegLength is how long ffmpeg says in is, in seconds, 0 if it does not.
func ffmpegLength(ctx context.Context, bin, in string) float64 {
	said, _ := exec.CommandContext(ctx, bin, "-nostdin", "-hide_banner", "-i", in).CombinedOutput() //nolint:errcheck,gosec // it wants an output, and says the length first
	_, after, _ := strings.Cut(string(said), "Duration: ")
	clock, _, _ := strings.Cut(after, ",")
	var h, m int
	var sec float64
	if n, err := fmt.Sscanf(clock, "%d:%d:%f", &h, &m, &sec); err != nil || n != 3 {
		return 0
	}
	return float64(h*3600+m*60) + sec
}
