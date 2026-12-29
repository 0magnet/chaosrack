//go:build !js

package songplay

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/ffmpeg"
)

// ErrNoDecoder is a song of a kind that takes ffmpeg, where there is none.
var ErrNoDecoder = ffmpeg.ErrMissing

// ffmpegRead reads the file at path to its end through ffmpeg.
func (s *Song) ffmpegRead(ctx context.Context, path string, from float64, rate int) error {
	if _, err := ffmpeg.Find(); err != nil {
		return err
	}
	in := ffmpeg.Name(path)
	var args []string
	if start := s.lengthSet(ffmpegLength(ctx, in), from); start > 0 {
		args = append(args, "-ss", strconv.FormatFloat(start, 'f', 3, 64))
	}
	args = append(args, "-i", in, "-map", "0:a:0", "-f", "f32le", "-ac", "2", "-ar", strconv.Itoa(rate), ffmpeg.Out(0))
	run, err := ffmpeg.Start(ctx, 1, args...)
	if err != nil {
		return err
	}
	defer run.Wait() //nolint:errcheck // what it brought says whether it could
	defer run.Stop()
	brought := false
	err = SamplesRead(run.Outs[0], func(p []float32) error {
		brought = brought || len(p) > 0
		return s.put(ctx, p, rate)
	})
	if err == nil && !brought && from == 0 {
		return fmt.Errorf("%s is not a song ffmpeg reads", filepath.Base(path))
	}
	return err
}

// SamplesRead gives put the samples of r, 32 bit floats, left and right in turn,
// until its end or put's error.
func SamplesRead(r io.Reader, put func([]float32) error) error {
	read, buf := bufio.NewReader(r), make([]byte, 8*4096)
	for {
		n, err := io.ReadFull(read, buf)
		p := make([]float32, n/8*2)
		for i := range p {
			p[i] = math.Float32frombits(binary.LittleEndian.Uint32(buf[4*i:]))
		}
		samplesClean(p)
		if perr := put(p); perr != nil {
			return perr
		}
		if err != nil {
			return nil //nolint:nilerr // the end, whatever ended it
		}
	}
}

// ffmpegLength is how long ffmpeg says in is, in seconds, 0 if it does not.
func ffmpegLength(ctx context.Context, in string) float64 {
	_, after, _ := strings.Cut(ffmpeg.Said(ctx, in), "Duration: ")
	clock, _, _ := strings.Cut(after, ",")
	var h, m int
	var sec float64
	if n, err := fmt.Sscanf(clock, "%d:%d:%f", &h, &m, &sec); err != nil || n != 3 {
		return 0
	}
	return float64(h*3600+m*60) + sec
}
