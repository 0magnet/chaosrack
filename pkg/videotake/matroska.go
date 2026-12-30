//go:build !js

package videotake

import (
	"encoding/binary"
	"io"
	"math"
)

// matroskaWriter writes plain pictures and sound, each with its time, as one Matroska
// stream (RFC 9559), which ffmpeg reads from a pipe. A pipe for each would need a third
// file handle, which Windows does not pass on, and would leave out the frames' times.
type matroskaWriter struct {
	w    io.Writer
	head []byte
}

const (
	matroskaVideo = 1
	matroskaSound = 2
	// matroskaTick is the length of a unit of time, a millisecond, in nanoseconds.
	matroskaTick = 1_000_000
)

// element is an element of id, with body in it.
func element(id uint32, body ...[]byte) []byte {
	n := 0
	for _, b := range body {
		n += len(b)
	}
	e := elementHead(nil, id, n)
	for _, b := range body {
		e = append(e, b...)
	}
	return e
}

// elementHead adds the head of an element of id with n bytes in it to b.
func elementHead(b []byte, id uint32, n int) []byte {
	for shift := 24; shift >= 0; shift -= 8 {
		if id>>shift != 0 {
			b = append(b, byte(id>>shift)) //nolint:gosec // a byte of it
		}
	}
	return binary.BigEndian.AppendUint64(b, 1<<56|uint64(n)) //nolint:gosec // a length, on eight bytes
}

func elementUint(id uint32, v uint64) []byte {
	return element(id, binary.BigEndian.AppendUint64(nil, v))
}

func elementText(id uint32, s string) []byte { return element(id, []byte(s)) }

// start writes what comes before the first picture: that they are w by h, RGBA, and the
// sound two sides of 32 bit floats at rate.
func (m *matroskaWriter) start(w, h, rate int) error {
	b := element(0x1A45DFA3, // EBML
		elementUint(0x4286, 1), elementUint(0x42F7, 1), elementUint(0x42F2, 4), elementUint(0x42F3, 8), // its version, and how long ids and lengths are
		elementText(0x4282, "matroska"), elementUint(0x4287, 4), elementUint(0x4285, 2))
	b = append(b, 0x18, 0x53, 0x80, 0x67, 0x01, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF) // Segment, of no known length
	b = append(b, element(0x1549A966,                                                     // Info
		elementUint(0x2AD7B1, matroskaTick), elementText(0x4D80, "chaosrack"), elementText(0x5741, "chaosrack"))...)
	track := func(number, kind uint64, codec string, of []byte) []byte {
		return element(0xAE, elementUint(0xD7, number), elementUint(0x73C5, number), elementUint(0x83, kind),
			elementUint(0x9C, 0), elementText(0x86, codec), of)
	}
	b = append(b, element(0x1654AE6B, // Tracks
		track(matroskaVideo, 1, "V_UNCOMPRESSED", element(0xE0,
			elementUint(0xB0, uint64(w)), elementUint(0xBA, uint64(h)), elementText(0x2EB524, "RGBA"))), //nolint:gosec // a picture's size
		track(matroskaSound, 2, "A_PCM/FLOAT/IEEE", element(0xE1,
			element(0xB5, binary.BigEndian.AppendUint64(nil, math.Float64bits(float64(rate)))),
			elementUint(0x9F, 2), elementUint(0x6264, 32))))...)
	_, err := m.w.Write(b)
	return err
}

// block writes body at ms of track.
func (m *matroskaWriter) block(track byte, ms int64, body []byte) error {
	const blockHead = 4                            // the track, the time from the cluster's on two bytes, and the flags
	stamp := elementUint(0xE7, uint64(max(ms, 0))) //nolint:gosec // not below 0
	b := elementHead(nil, 0xA3, blockHead+len(body))
	b = append(b, 0x80|track, 0, 0, 0x80)
	m.head = elementHead(m.head[:0], 0x1F43B675, len(stamp)+len(b)+len(body)) // Cluster
	m.head = append(append(m.head, stamp...), b...)
	if _, err := m.w.Write(m.head); err != nil {
		return err
	}
	_, err := m.w.Write(body)
	return err
}
