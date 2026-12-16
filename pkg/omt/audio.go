// MIT License
//
// Copyright (c) 2025 Open Media Transport Contributors
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// Ported to Go from libomtnet: codecs/OMTFPA1Codec.cs and OMTClock.cs.

package omt

import (
	"encoding/binary"
	"errors"
	"math"
	"time"
)

// ErrAudio is an audio frame this cannot send or read.
var ErrAudio = errors.New("omt: audio frame out of range")

// AudioFrame is planar 32-bit float audio: every sample of channel 0, then
// of channel 1, and on.
type AudioFrame struct {
	SampleRate        int
	Channels          int
	SamplesPerChannel int
	Timestamp         int64 // 100 ns units; -1 has the sender count it
	Samples           []float32
	Metadata          string
}

// fpa1Encode is OMTFPA1Codec.Encode: the channels that are not all zero,
// and the mask of which they are (OMTFPA1Codec.cs:68-86).
func fpa1Encode(dst []byte, a *AudioFrame) ([]byte, uint32) {
	var active uint32
	n := a.SamplesPerChannel
	for c := range a.Channels {
		ch := a.Samples[c*n : (c+1)*n]
		empty := true
		for _, s := range ch {
			if math.Float32bits(s) != 0 {
				empty = false
				break
			}
		}
		if empty {
			continue
		}
		active |= 1 << c
		for _, s := range ch {
			dst = binary.LittleEndian.AppendUint32(dst, math.Float32bits(s))
		}
	}
	return dst, active
}

// fpa1Decode is OMTFPA1Codec.Decode: the channels back, the inactive ones
// zeros.
func fpa1Decode(dst []float32, data []byte, h *AudioHeader) ([]float32, error) {
	ch, n := int(h.Channels), int(h.SamplesPerChannel)
	if ch < 1 || ch > audioChannelsLimit || n < 1 || ch*n*4 > AudioMaxSize {
		return dst, ErrAudio
	}
	dst = append(dst[:0], make([]float32, ch*n)...)
	off := 0
	for c := range ch {
		if h.ActiveChannels&(1<<c) == 0 {
			continue
		}
		if off+n*4 > len(data) {
			return dst, ErrAudio
		}
		out := dst[c*n : (c+1)*n]
		for i := range out {
			out[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[off+4*i:]))
		}
		off += n * 4
	}
	return dst, nil
}

// clock is OMTClock: a frame's timestamp when the caller gives -1, one
// frame on from the last, skipping ahead when the frames fall behind real
// time. Unlike OMTClock it does not sleep to hold the caller to the rate.
type clock struct {
	audio      bool
	last       int64
	started    time.Time
	counted    int64
	rateN      int
	rateD      int
	sampleRate int
	interval   int64
}

func clockNew(audio bool) *clock { return &clock{audio: audio, last: -1, interval: -1} }

func (c *clock) reset(rateN, rateD, sampleRate int) {
	c.rateN, c.rateD, c.sampleRate = rateN, rateD, sampleRate
	if rateN > 0 && rateD > 0 {
		c.interval = int64(10000000 / (float64(rateN) / float64(rateD)))
	}
	c.started = time.Now()
	c.counted = 0
}

// stamp is OMTClock.Process (OMTClock.cs).
func (c *clock) stamp(ts int64, rateN, rateD, sampleRate, samples int) int64 {
	if (c.audio && sampleRate != c.sampleRate) || rateN != c.rateN || rateD != c.rateD {
		c.reset(rateN, rateD, sampleRate)
	}
	if ts == -1 {
		if c.last == -1 {
			c.reset(rateN, rateD, sampleRate)
			ts = 0
		} else {
			if c.audio && sampleRate > 0 && samples > 0 {
				c.interval = 10000000 * int64(samples) / int64(sampleRate)
			}
			ts = c.last + c.interval
			c.counted += c.interval
			diff := c.counted - time.Since(c.started).Milliseconds()*10000
			for c.interval > 0 && diff < -c.interval {
				ts += c.interval
				c.counted += c.interval
				diff += c.interval
			}
		}
	}
	c.last = ts
	return ts
}
