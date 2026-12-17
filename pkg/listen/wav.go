package listen

import (
	"encoding/binary"
	"math"
)

// WAV is c as a RIFF WAVE file of 16-bit PCM, two channels or, with mono,
// one (the two averaged).
func WAV(c Capture, mono bool) []byte {
	ch := 2
	if mono {
		ch = 1
	}
	n := len(c.L)
	size := n * ch * 2
	b := make([]byte, 44+size)
	copy(b[0:], "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+size)) //nolint:gosec // a window is at most seconds long
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)                           // PCM
	binary.LittleEndian.PutUint16(b[22:], uint16(ch))                  //nolint:gosec // 1 or 2
	binary.LittleEndian.PutUint32(b[24:], uint32(max(c.Rate, 0)))      //nolint:gosec // a sample rate
	binary.LittleEndian.PutUint32(b[28:], uint32(max(c.Rate, 0)*ch*2)) //nolint:gosec // bytes a second
	binary.LittleEndian.PutUint16(b[32:], uint16(ch*2))                //nolint:gosec // bytes a frame
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(size)) //nolint:gosec // as above
	o := 44
	for i, l := range c.L {
		r := l
		if i < len(c.R) {
			r = c.R[i]
		}
		if mono {
			binary.LittleEndian.PutUint16(b[o:], uint16(sample16((l+r)/2))) //nolint:gosec // 16-bit PCM is two's complement
			o += 2
			continue
		}
		binary.LittleEndian.PutUint16(b[o:], uint16(sample16(l)))   //nolint:gosec // as above
		binary.LittleEndian.PutUint16(b[o+2:], uint16(sample16(r))) //nolint:gosec // as above
		o += 4
	}
	return b
}

// sample16 is v, full scale at 1, as a 16-bit sample, clipped.
func sample16(v float32) int16 {
	return int16(min(max(math.Round(float64(v)*32768), -32768), 32767))
}
