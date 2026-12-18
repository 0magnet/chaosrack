//go:build !js

package audiocap

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// The native captures on Windows and macOS hand over whatever the device
// mixes at, usually 48 kHz float32 stereo. The pipeline wants Options'
// rate and channels as interleaved float32, which is what pulse gives Linux.
// This file is that conversion. It is pure Go so its tests run anywhere.

// deviceFormat is how a capture device lays out its samples.
type deviceFormat struct {
	rate     int
	channels int
	bits     int  // bits a sample takes in the buffer: 16, 24 or 32
	float    bool // IEEE float rather than signed integer
	planar   bool // all of channel 0, then all of channel 1, rather than interleaved
}

func (f deviceFormat) String() string {
	kind := "int"
	if f.float {
		kind = "float"
	}
	layout := "interleaved"
	if f.planar {
		layout = "planar"
	}
	return fmt.Sprintf("%d Hz, %d ch, %s%d %s", f.rate, f.channels, kind, f.bits, layout)
}

func (f deviceFormat) bytesPerSample() int { return f.bits / 8 }

func (f deviceFormat) bytesPerFrame() int { return f.bytesPerSample() * f.channels }

func (f deviceFormat) validate() error {
	switch {
	case f.rate <= 0:
		return fmt.Errorf("device format %v: no sample rate", f)
	case f.channels <= 0:
		return fmt.Errorf("device format %v: no channels", f)
	case f.float && f.bits != 32:
		return fmt.Errorf("device format %v: only 32-bit float is supported", f)
	case !f.float && f.bits != 16 && f.bits != 24 && f.bits != 32:
		return fmt.Errorf("device format %v: only 16, 24 and 32-bit integer are supported", f)
	}
	return nil
}

// WAVEFORMATEX format tags and the WAVEFORMATEXTENSIBLE sub-formats this reads.
// https://learn.microsoft.com/en-us/windows/win32/api/mmreg/ns-mmreg-waveformatex
const (
	waveFormatPCM        = 0x0001
	waveFormatIEEEFloat  = 0x0003
	waveFormatExtensible = 0xFFFE
)

// The sub-format GUIDs share every byte after the first two with the tag.
// KSDATAFORMAT_SUBTYPE_PCM is 00000001-0000-0010-8000-00aa00389b71.
var waveSubFormatTail = [14]byte{0x00, 0x00, 0x00, 0x00, 0x10, 0x00, 0x80, 0x00, 0x00, 0xaa, 0x00, 0x38, 0x9b, 0x71}

// waveFormatParse reads a WAVEFORMATEX or WAVEFORMATEXTENSIBLE, as WASAPI's
// GetMixFormat returns it, from its little-endian bytes.
func waveFormatParse(b []byte) (deviceFormat, error) {
	if len(b) < 16 {
		return deviceFormat{}, fmt.Errorf("WAVEFORMATEX: %d bytes, want at least 16", len(b))
	}
	tag := binary.LittleEndian.Uint16(b[0:])
	f := deviceFormat{
		channels: int(binary.LittleEndian.Uint16(b[2:])),
		rate:     int(binary.LittleEndian.Uint32(b[4:])),
		bits:     int(binary.LittleEndian.Uint16(b[14:])),
	}
	if tag == waveFormatExtensible {
		// cbSize at 16, wValidBitsPerSample 18, dwChannelMask 20, SubFormat 24.
		if len(b) < 40 {
			return deviceFormat{}, fmt.Errorf("WAVEFORMATEXTENSIBLE: %d bytes, want 40", len(b))
		}
		sub := b[24:40]
		if [14]byte(sub[2:]) != waveSubFormatTail || sub[1] != 0 {
			return deviceFormat{}, errors.New("WAVEFORMATEXTENSIBLE: sub-format is neither PCM nor IEEE float")
		}
		tag = uint16(sub[0])
	}
	switch tag {
	case waveFormatPCM:
	case waveFormatIEEEFloat:
		f.float = true
	default:
		return deviceFormat{}, fmt.Errorf("WAVEFORMATEX: format tag 0x%04X is neither PCM nor IEEE float", tag)
	}
	return f, f.validate()
}

// samplesDecode turns raw device bytes into interleaved float32 frames.
// A trailing partial frame is dropped.
func samplesDecode(f deviceFormat, raw []byte) []float32 {
	bps, frames := f.bytesPerSample(), len(raw)/f.bytesPerFrame()
	out := make([]float32, frames*f.channels)
	for i := range frames {
		for c := range f.channels {
			at := (i*f.channels + c) * bps
			if f.planar {
				at = (c*frames + i) * bps
			}
			out[i*f.channels+c] = sampleDecode(f, raw[at:at+bps])
		}
	}
	return out
}

func sampleDecode(f deviceFormat, b []byte) float32 {
	switch {
	case f.float:
		return math.Float32frombits(binary.LittleEndian.Uint32(b))
	case f.bits == 16:
		return float32(int16(binary.LittleEndian.Uint16(b))) / (1 << 15) //nolint:gosec // the bits are a two's complement sample
	case f.bits == 24:
		v := int32(uint32(b[0])<<8|uint32(b[1])<<16|uint32(b[2])<<24) >> 8 //nolint:gosec // as above, then sign-extended
		return float32(v) / (1 << 23)
	default:
		// A 32-bit container holds 24-bit samples left-justified, so one
		// scale serves both.
		return float32(float64(int32(binary.LittleEndian.Uint32(b))) / (1 << 31)) //nolint:gosec // as above
	}
}

// channelsMix maps interleaved frames of in channels to out channels, 1 or 2.
// Mono is the mean of the first two channels. Stereo takes the first two, which
// are front left and right in both WASAPI's and Core Audio's order, and doubles
// a mono source. Center and surround channels are dropped, not folded in.
func channelsMix(p []float32, in, out int) []float32 {
	if in == out {
		return p
	}
	frames := len(p) / in
	res := make([]float32, frames*out)
	for i := range frames {
		frame := p[i*in : i*in+in]
		switch {
		case out == 1:
			res[i] = (frame[0] + frame[1]) / 2
		case in == 1:
			res[2*i], res[2*i+1] = frame[0], frame[0]
		default:
			res[2*i], res[2*i+1] = frame[0], frame[1]
		}
	}
	return res
}

// The resampler's windowed-sinc kernel: taps either side of the point, and
// how many fractional positions between two input samples get a table row.
const (
	resampleHalfTaps = 24
	resamplePhases   = 256
)

// resampler converts interleaved frames from one rate to another as they
// stream in, with a Blackman-windowed sinc. The output position is kept as a
// whole input frame plus a numerator over the output rate, so it never drifts.
type resampler struct {
	in, out, channels int
	kernel            [][]float32 // [phase][tap], taps summing to one
	pending           []float32   // input frames not yet behind the kernel
	base              int64       // input frame index of pending[0]
	at                int64       // input frame the next output sits at or after
	frac              int         // the next output's offset past at, over out
}

func resamplerNew(in, out, channels int) *resampler {
	r := &resampler{in: in, out: out, channels: channels, kernel: sincKernel(in, out)}
	// History of silence ahead of the first frame, so the first output can be
	// centered on it like every other.
	r.pending = make([]float32, resampleHalfTaps*channels)
	r.at = resampleHalfTaps
	return r
}

// sincKernel builds the table. The cutoff sits a little under the lower of
// the two Nyquist rates, so a downsample does not fold the top octave back.
func sincKernel(in, out int) [][]float32 {
	cutoff := 0.92 * math.Min(1, float64(out)/float64(in))
	width := float64(resampleHalfTaps)
	table := make([][]float32, resamplePhases)
	for p := range table {
		frac := float64(p) / resamplePhases
		row := make([]float64, 2*resampleHalfTaps)
		sum := 0.0
		for j := range row {
			x := float64(j-resampleHalfTaps+1) - frac
			w := 0.0
			if t := (x + width) / (2 * width); t > 0 && t < 1 {
				w = 0.42 - 0.5*math.Cos(2*math.Pi*t) + 0.08*math.Cos(4*math.Pi*t)
			}
			row[j] = sinc(cutoff*x) * w
			sum += row[j]
		}
		table[p] = make([]float32, len(row))
		for j, v := range row {
			table[p][j] = float32(v / sum)
		}
	}
	return table
}

func sinc(x float64) float64 {
	if x == 0 {
		return 1
	}
	return math.Sin(math.Pi*x) / (math.Pi * x)
}

// push takes interleaved frames and returns every output frame they complete.
func (r *resampler) push(p []float32) []float32 {
	r.pending = append(r.pending, p...)
	end := r.base + int64(len(r.pending)/r.channels)
	var res []float32
	for {
		at, phase := r.at, (r.frac*resamplePhases+r.out/2)/r.out
		if phase == resamplePhases {
			at, phase = at+1, 0
		}
		first := at - resampleHalfTaps + 1
		if at+resampleHalfTaps >= end {
			break
		}
		taps := r.kernel[phase]
		for c := range r.channels {
			var acc float32
			for j, w := range taps {
				acc += w * r.pending[int(first-r.base+int64(j))*r.channels+c]
			}
			res = append(res, acc)
		}
		r.frac += r.in
		r.at += int64(r.frac / r.out)
		r.frac %= r.out
	}
	// Drop what no later output can reach.
	if drop := r.at - resampleHalfTaps + 1 - r.base; drop > 0 {
		n := int(drop) * r.channels
		r.pending = append(r.pending[:0], r.pending[n:]...)
		r.base += drop
	}
	return res
}

// converter is a device format to Options' rate and channels, as a stream.
type converter struct {
	from     deviceFormat
	channels int
	resample *resampler // nil when the rates match
}

func converterNew(from deviceFormat, rate, channels int) (*converter, error) {
	if err := from.validate(); err != nil {
		return nil, err
	}
	c := &converter{from: from, channels: channels}
	if from.rate != rate {
		c.resample = resamplerNew(from.rate, rate, channels)
	}
	return c, nil
}

// convert decodes raw device bytes and returns them at the target format. It
// can return nothing while the resampler fills.
func (c *converter) convert(raw []byte) []float32 {
	p := channelsMix(samplesDecode(c.from, raw), c.from.channels, c.channels)
	if c.resample != nil {
		p = c.resample.push(p)
	}
	return p
}
