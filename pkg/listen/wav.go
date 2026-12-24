package listen

import (
	"encoding/binary"
	"math"
)

// WAVHead is what a RIFF WAVE file of 16-bit PCM begins with, before its
// samples: frames of ch channels, rate a second.
func WAVHead(frames, ch, rate int) []byte {
	size, rate := frames*ch*2, max(rate, 0)
	b := make([]byte, 0, 44)
	b = append(b, "RIFF"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(36+size)) //nolint:gosec // a take is at most minutes long
	b = append(b, "WAVEfmt "...)
	b = binary.LittleEndian.AppendUint32(b, 16)
	b = binary.LittleEndian.AppendUint16(b, 1)                 // PCM
	b = binary.LittleEndian.AppendUint16(b, uint16(ch))        //nolint:gosec // 1 or 2
	b = binary.LittleEndian.AppendUint32(b, uint32(rate))      //nolint:gosec // a sample rate
	b = binary.LittleEndian.AppendUint32(b, uint32(rate*ch*2)) //nolint:gosec // bytes a second
	b = binary.LittleEndian.AppendUint16(b, uint16(ch*2))      //nolint:gosec // bytes a frame
	b = binary.LittleEndian.AppendUint16(b, 16)
	b = append(b, "data"...)
	return binary.LittleEndian.AppendUint32(b, uint32(size)) //nolint:gosec // as above
}

// WAV is c as a RIFF WAVE file of 16-bit PCM, two channels or, with mono,
// one (the two averaged).
func WAV(c Capture, mono bool) []byte {
	ch := 2
	if mono {
		ch = 1
	}
	b := append(make([]byte, 0, 44+len(c.L)*ch*2), WAVHead(len(c.L), ch, c.Rate)...)
	put := func(v float32) {
		b = binary.LittleEndian.AppendUint16(b, uint16(sample16(v))) //nolint:gosec // 16-bit PCM is two's complement
	}
	for i, l := range c.L {
		r := l
		if i < len(c.R) {
			r = c.R[i]
		}
		if mono {
			put((l + r) / 2)
			continue
		}
		put(l)
		put(r)
	}
	return b
}

// sample16 is v, full scale at 1, as a 16-bit sample, clipped.
func sample16(v float32) int16 {
	return int16(min(max(math.Round(float64(v)*32768), -32768), 32767))
}
