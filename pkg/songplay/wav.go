//go:build !js

package songplay

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
)

// The kinds of sample a WAV holds, by its format tag.
const (
	wavPCM        = 1
	wavFloat      = 3
	wavExtensible = 0xfffe
)

// wavFile is a WAV being read: PCM of 8 to 32 bits, or floats.
type wavFile struct {
	in                   io.ReadSeeker
	format               int
	rate, channels, bits int
	from, size, at       int64 // the samples' place in the file, their bytes, and how many are read
	buf                  []byte
}

var errWAV = errors.New("not a WAV of samples")

// wavOpen reads in's header.
func wavOpen(in io.ReadSeeker) (*wavFile, error) {
	var riff [12]byte
	if _, err := io.ReadFull(in, riff[:]); err != nil || string(riff[:4]) != "RIFF" || string(riff[8:]) != "WAVE" {
		return nil, errWAV
	}
	w, at := &wavFile{in: in}, int64(len(riff))
	for {
		var head [8]byte
		if _, err := io.ReadFull(in, head[:]); err != nil {
			return nil, errWAV
		}
		at += int64(len(head))
		size := int64(binary.LittleEndian.Uint32(head[4:]))
		switch string(head[:4]) {
		case "fmt ":
			if err := w.formatRead(size); err != nil {
				return nil, err
			}
		case "data":
			if w.rate == 0 {
				return nil, errWAV
			}
			end, err := in.Seek(0, io.SeekEnd)
			if err != nil {
				return nil, err
			}
			w.from, w.size = at, min(size, end-at)
			w.size -= w.size % w.frame()
			err = w.seek(0)
			return w, err
		}
		at += size + size%2
		if _, err := in.Seek(at, io.SeekStart); err != nil {
			return nil, err
		}
	}
}

func (w *wavFile) formatRead(size int64) error {
	if size < 16 || size > 1024 {
		return errWAV
	}
	b := make([]byte, size)
	if _, err := io.ReadFull(w.in, b); err != nil {
		return errWAV
	}
	at := func(i int) int { return int(binary.LittleEndian.Uint16(b[i:])) }
	w.format, w.channels, w.rate, w.bits = at(0), at(2), int(binary.LittleEndian.Uint32(b[4:])), at(14)
	if w.format == wavExtensible && size >= 26 {
		w.format = at(24)
	}
	whole := w.format == wavPCM && (w.bits == 8 || w.bits == 16 || w.bits == 24 || w.bits == 32)
	floats := w.format == wavFloat && (w.bits == 32 || w.bits == 64)
	if !whole && !floats || w.channels < 1 || w.channels > 32 || w.rate < 1000 || w.rate > 768000 {
		return errWAV
	}
	return nil
}

// frame is the bytes of a sample of every channel.
func (w *wavFile) frame() int64 { return int64(w.channels * w.bits / 8) }

func (w *wavFile) length() float64 { return float64(w.size/w.frame()) / float64(w.rate) }

// seek goes to seconds from the start.
func (w *wavFile) seek(seconds float64) error {
	w.at = min(int64(seconds*float64(w.rate))*w.frame(), w.size)
	_, err := w.in.Seek(w.from+w.at, io.SeekStart)
	return err
}

// next is the next stretch of samples, left and right in turn, one channel on
// both sides, with io.EOF beside the last.
func (w *wavFile) next() ([]float32, error) {
	if w.buf == nil {
		w.buf = make([]byte, 4096*w.frame())
	}
	n, err := io.ReadFull(w.in, w.buf[:min(int64(len(w.buf)), w.size-w.at)])
	w.at += int64(n)
	if err == nil && w.at >= w.size {
		err = io.EOF
	}
	wide, frame := w.bits/8, int(w.frame())
	out := make([]float32, 0, 2*n/frame)
	for i := 0; i+frame <= n; i += frame {
		l := w.sample(w.buf[i:])
		r := l
		if w.channels > 1 {
			r = w.sample(w.buf[i+wide:])
		}
		out = append(out, l, r)
	}
	return out, err
}

// sample is the sample b starts with, full scale at 1.
func (w *wavFile) sample(b []byte) float32 {
	switch {
	case w.format == wavFloat && w.bits == 64:
		return float32(math.Float64frombits(binary.LittleEndian.Uint64(b)))
	case w.format == wavFloat:
		return math.Float32frombits(binary.LittleEndian.Uint32(b))
	case w.bits == 8:
		return (float32(b[0]) - 128) / 128
	case w.bits == 16:
		return float32(int16(binary.LittleEndian.Uint16(b))) / (1 << 15) //nolint:gosec // two's complement
	case w.bits == 24:
		return float32(int32(b[0])<<8|int32(b[1])<<16|int32(b[2])<<24) / (1 << 31)
	}
	return float32(int32(binary.LittleEndian.Uint32(b))) / (1 << 31) //nolint:gosec // two's complement
}
