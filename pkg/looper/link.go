package looper

import (
	"encoding/binary"
	"errors"
	"math"
	"slices"
)

// LinkMost is how many bytes of layers a link carries. Past it the loop is
// left out of the link.
const LinkMost = 6000

// linkVersion is the first byte of a loop in a link.
const linkVersion = 1

// voiceMost is the longest sound a link may name.
const voiceMost = 4096

var errLink = errors.New("looper: not a loop")

// Encode is the layers as a link carries them, or nil for none. A layer
// being recorded goes in as far as it is.
func (l *Loop) Encode() []byte {
	if len(l.layers) == 0 || l.length <= 0 {
		return nil
	}
	b := []byte{linkVersion}
	b = binary.AppendUvarint(b, uint64(math.Round(l.length*1e6)))
	b = binary.AppendUvarint(b, uint64(l.bars))  //nolint:gosec // never negative
	b = binary.AppendUvarint(b, uint64(l.beats)) //nolint:gosec // never negative
	b = append(b, byte(len(l.layers)))           //nolint:gosec // LayersMost at most
	for i, la := range l.layers {
		if i > 0 && la.Voice == l.layers[i-1].Voice {
			b = append(b, 0)
		} else {
			b = binary.AppendUvarint(b, uint64(len(la.Voice))+1)
			b = append(b, la.Voice...)
		}
		notes := slices.Clone(la.Notes)
		slices.SortStableFunc(notes, func(a, c Note) int { return int(a.Start) - int(c.Start) })
		b = binary.AppendUvarint(b, uint64(len(notes)))
		last := uint32(0)
		for _, n := range notes {
			b = binary.AppendUvarint(b, uint64(n.Start-last))
			last = n.Start
			if n.Drum {
				b = append(b, n.Key|0x80, n.Velocity)
				continue
			}
			b = append(b, n.Key, n.Velocity)
			b = binary.AppendUvarint(b, uint64(n.Dur))
		}
	}
	return b
}

// Decode replaces the loop with the one Encode made b of. It is stopped, so
// a link never starts a sound. On an error the loop is left as it was.
func (l *Loop) Decode(b []byte) error {
	r := linkReader{b: b}
	if r.byte() != linkVersion {
		return errLink
	}
	length, bars, beats, count := r.uvarint(), r.uvarint(), r.uvarint(), int(r.byte())
	if length < 1000 || length > 2*LengthMost*1e6 || bars > 1000 || beats > 1<<14 || count < 1 || count > LayersMost {
		return errLink
	}
	layers := make([]Layer, count, LayersMost)
	for i := range layers {
		if n := r.uvarint(); n > 0 {
			if n > voiceMost {
				return errLink
			}
			layers[i].Voice = string(r.bytes(int(n - 1)))
		} else if i > 0 {
			layers[i].Voice = layers[i-1].Voice //nolint:gosec // i is above 0
		}
		notes := r.uvarint()
		if notes > NotesMost {
			return errLink
		}
		at := uint64(0)
		for range notes {
			at += r.uvarint()
			key, vel := r.byte(), r.byte()
			n := Note{Start: uint32(at), Key: key & 0x7f, Velocity: vel, Drum: key&0x80 != 0, Dur: 1} //nolint:gosec // at is checked below
			if !n.Drum {
				d := r.uvarint()
				if d < 1 || d > Ticks {
					return errLink
				}
				n.Dur = uint32(d)
			}
			if at >= Ticks || vel < 1 || vel > 127 {
				return errLink
			}
			layers[i].Notes = append(layers[i].Notes, n)
		}
	}
	if r.short || len(r.b) > 0 {
		return errLink
	}
	l.Clear()
	l.layers, l.state = layers, Stopped
	l.length, l.bars, l.beats = float64(length)/1e6, int(bars), int(beats)
	return nil
}

// linkReader reads b from its start, and says once there was too little.
type linkReader struct {
	b     []byte
	short bool
}

func (r *linkReader) bytes(n int) []byte {
	if n > len(r.b) {
		r.short, r.b = true, nil
		return nil
	}
	out := r.b[:n]
	r.b = r.b[n:]
	return out
}

func (r *linkReader) byte() byte {
	if b := r.bytes(1); b != nil {
		return b[0]
	}
	return 0
}

func (r *linkReader) uvarint() uint64 {
	v, n := binary.Uvarint(r.b)
	if n <= 0 {
		r.short, r.b = true, nil
		return 0
	}
	r.b = r.b[n:]
	return v
}
