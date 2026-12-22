// Package smf reads and writes Standard MIDI Files, formats 0, 1 and 2, as
// the MIDI Manufacturers Association's Standard MIDI Files 1.0 (RP-001)
// describes them, and turns one into notes in seconds (Song).
package smf

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Kind is what an event is.
type Kind uint8

// The event kinds.
const (
	NoteOff Kind = iota + 1
	NoteOn
	PolyPressure
	Controller
	Program
	ChannelPressure
	PitchBend
	Meta
	SysEx
)

// The meta events this package reads, by type (RP-001, Meta-Events).
const (
	MetaText      = 0x01
	MetaCopyright = 0x02
	MetaTrackName = 0x03
	MetaLyric     = 0x05
	MetaMarker    = 0x06
	MetaEndTrack  = 0x2F
	MetaTempo     = 0x51
)

// Event is one event of a track.
type Event struct {
	Tick    int64 // ticks from the track's start
	Kind    Kind
	Channel uint8 // 0..15, for a channel message
	// Data1 and Data2 are a channel message's two data bytes: the note and
	// its velocity, the controller and its value, the program, the pressure,
	// or a pitch bend's low and high seven bits.
	Data1, Data2 uint8
	MetaType     uint8  // a meta event's type
	Data         []byte // a meta event's or a system exclusive's bytes
	SysExEscape  bool   // a system exclusive sent as F7 rather than F0
}

// Track is one track's events, in order.
type Track struct{ Events []Event }

// Name is the track's name, its first track-name meta event's text.
func (t Track) Name() string {
	for _, e := range t.Events {
		if e.Kind == Meta && e.MetaType == MetaTrackName {
			return string(e.Data)
		}
	}
	return ""
}

// Division is how ticks are counted: ticks to a quarter note, or SMPTE
// frames a second and ticks to a frame.
type Division struct {
	TicksPerQuarter int
	SMPTEFrames     int // 24, 25, 29 (30 drop-frame, 29.97 a second) or 30; 0 for TicksPerQuarter
	TicksPerFrame   int
}

// File is a Standard MIDI File.
type File struct {
	Format   int
	Division Division
	Tracks   []Track
}

// ErrNotSMF is Parse's for anything else. ErrTruncated is where a track's
// data ran out, which Parse reads up to and does not report.
var (
	ErrNotSMF    = errors.New("smf: not a standard MIDI file")
	ErrTruncated = errors.New("smf: truncated")
)

// maxTracks bounds the tracks Parse takes: the header's count is 16 bits.
const maxTracks = 1 << 16

// Parse reads a Standard MIDI File. A track that ends without its
// end-of-track event, or whose length runs past the data, is read as far
// as the data goes, as players do; chunks other than tracks are skipped.
func Parse(b []byte) (*File, error) {
	if len(b) < 14 || string(b[:4]) != "MThd" {
		return nil, ErrNotSMF
	}
	hl := int(binary.BigEndian.Uint32(b[4:8]))
	if hl < 6 || hl > len(b)-8 {
		return nil, ErrNotSMF
	}
	f := &File{Format: int(binary.BigEndian.Uint16(b[8:10]))}
	ntrk := int(binary.BigEndian.Uint16(b[10:12]))
	div := binary.BigEndian.Uint16(b[12:14])
	if div&0x8000 != 0 {
		f.Division.SMPTEFrames = int(-int8(div >> 8)) //nolint:gosec // the high byte is the frame rate as a negative int8 (SMF 1.0, "MThd")
		f.Division.TicksPerFrame = int(div & 0xFF)
		switch f.Division.SMPTEFrames {
		case 24, 25, 29, 30:
		default:
			return nil, fmt.Errorf("smf: SMPTE format %d", f.Division.SMPTEFrames)
		}
		if f.Division.TicksPerFrame == 0 {
			return nil, errors.New("smf: zero ticks a frame")
		}
	} else {
		f.Division.TicksPerQuarter = int(div)
		if div == 0 {
			return nil, errors.New("smf: zero ticks a quarter note")
		}
	}
	if f.Format > 2 {
		return nil, fmt.Errorf("smf: format %d", f.Format)
	}
	rest := b[8+hl:]
	for len(rest) >= 8 && len(f.Tracks) < min(ntrk, maxTracks) {
		id, n := string(rest[:4]), int(binary.BigEndian.Uint32(rest[4:8]))
		rest = rest[8:]
		if n < 0 || n > len(rest) {
			n = len(rest)
		}
		body := rest[:n]
		rest = rest[n:]
		if id != "MTrk" {
			continue
		}
		t, err := parseTrack(body)
		if err != nil && !errors.Is(err, ErrTruncated) {
			return nil, fmt.Errorf("smf: track %d: %w", len(f.Tracks), err)
		}
		f.Tracks = append(f.Tracks, t)
	}
	if len(f.Tracks) == 0 {
		return nil, errors.New("smf: no tracks")
	}
	return f, nil
}

// vlq reads a variable-length quantity: at most four bytes, seven bits each.
func vlq(b []byte) (v int64, n int, err error) {
	for n < len(b) && n < 4 {
		c := b[n]
		n++
		v = v<<7 | int64(c&0x7F)
		if c&0x80 == 0 {
			return v, n, nil
		}
	}
	if n == 4 {
		return 0, n, errors.New("variable-length quantity over four bytes")
	}
	return 0, n, ErrTruncated
}

// dataBytes is how many data bytes a channel message of status s has.
func dataBytes(s byte) int {
	switch s & 0xF0 {
	case 0xC0, 0xD0:
		return 1
	}
	return 2
}

var kindOf = map[byte]Kind{0x80: NoteOff, 0x90: NoteOn, 0xA0: PolyPressure, 0xB0: Controller, 0xC0: Program, 0xD0: ChannelPressure, 0xE0: PitchBend}

func parseTrack(b []byte) (Track, error) {
	var t Track
	var tick int64
	var running byte
	for len(b) > 0 {
		dt, n, err := vlq(b)
		if err != nil {
			return t, err
		}
		b = b[n:]
		tick += dt
		if len(b) == 0 {
			return t, ErrTruncated
		}
		e := Event{Tick: tick}
		switch s := b[0]; {
		case s == 0xFF:
			if len(b) < 2 {
				return t, ErrTruncated
			}
			e.Kind, e.MetaType = Meta, b[1]
			l, n, err := vlq(b[2:])
			if err != nil {
				return t, err
			}
			b = b[2+n:]
			if l > int64(len(b)) {
				return t, ErrTruncated
			}
			e.Data = b[:l:l]
			b = b[l:]
			running = 0 // RP-001: meta and sysex events cancel running status
			t.Events = append(t.Events, e)
			if e.MetaType == MetaEndTrack {
				return t, nil
			}
			continue
		case s == 0xF0 || s == 0xF7:
			e.Kind, e.SysExEscape = SysEx, s == 0xF7
			l, n, err := vlq(b[1:])
			if err != nil {
				return t, err
			}
			b = b[1+n:]
			if l > int64(len(b)) {
				return t, ErrTruncated
			}
			e.Data = b[:l:l]
			b = b[l:]
			running = 0
		case s >= 0xF1:
			return t, fmt.Errorf("status %#x in a file", s)
		default:
			if s&0x80 != 0 {
				running = s
				b = b[1:]
			} else if running == 0 {
				return t, errors.New("data byte with no running status")
			}
			nd := dataBytes(running)
			if len(b) < nd {
				return t, ErrTruncated
			}
			e.Kind, e.Channel = kindOf[running&0xF0], running&0x0F
			e.Data1 = b[0] & 0x7F
			if nd == 2 {
				e.Data2 = b[1] & 0x7F
			}
			b = b[nd:]
		}
		t.Events = append(t.Events, e)
	}
	return t, nil
}

// Encode writes f as a Standard MIDI File, a status byte on every channel
// message and an end-of-track event closing every track.
func (f *File) Encode() []byte {
	out := []byte("MThd")
	out = binary.BigEndian.AppendUint32(out, 6)
	out = binary.BigEndian.AppendUint16(out, uint16(f.Format))      //nolint:gosec // 0, 1 or 2
	out = binary.BigEndian.AppendUint16(out, uint16(len(f.Tracks))) //nolint:gosec // a file of 65535 tracks at most, as SMF counts them

	div := uint16(f.Division.TicksPerQuarter) //nolint:gosec // 15 bits, as SMF has it
	if f.Division.SMPTEFrames > 0 {
		div = uint16(uint8(-int8(f.Division.SMPTEFrames)))<<8 | uint16(f.Division.TicksPerFrame&0xFF) //nolint:gosec // 24 to 30 frames, as a negative int8
	}
	out = binary.BigEndian.AppendUint16(out, div)
	for _, t := range f.Tracks {
		body := encodeTrack(t)
		out = append(out, "MTrk"...)
		out = binary.BigEndian.AppendUint32(out, uint32(len(body))) //nolint:gosec // a track is far under 4 GB
		out = append(out, body...)
	}
	return out
}

// appendVLQ writes v as a variable-length quantity.
func appendVLQ(b []byte, v int64) []byte {
	v &= 0x0FFFFFFF
	var tmp [4]byte
	i := 3
	tmp[i] = byte(v & 0x7F)
	for v >>= 7; v > 0; v >>= 7 {
		i--
		tmp[i] = byte(v&0x7F) | 0x80
	}
	return append(b, tmp[i:]...)
}

var statusOf = map[Kind]byte{NoteOff: 0x80, NoteOn: 0x90, PolyPressure: 0xA0, Controller: 0xB0, Program: 0xC0, ChannelPressure: 0xD0, PitchBend: 0xE0}

func encodeTrack(t Track) []byte {
	var b []byte
	var last int64
	ended := false
	for _, e := range t.Events {
		if ended {
			break
		}
		dt := max(e.Tick-last, 0)
		last = max(e.Tick, last)
		switch e.Kind {
		case Meta:
			b = appendVLQ(b, dt)
			b = append(b, 0xFF, e.MetaType)
			b = appendVLQ(b, int64(len(e.Data)))
			b = append(b, e.Data...)
			ended = e.MetaType == MetaEndTrack
		case SysEx:
			s := byte(0xF0)
			if e.SysExEscape {
				s = 0xF7
			}
			b = appendVLQ(b, dt)
			b = append(b, s)
			b = appendVLQ(b, int64(len(e.Data)))
			b = append(b, e.Data...)
		default:
			s, ok := statusOf[e.Kind]
			if !ok {
				continue
			}
			s |= e.Channel & 0x0F
			b = appendVLQ(b, dt)
			b = append(b, s, e.Data1&0x7F)
			if dataBytes(s) == 2 {
				b = append(b, e.Data2&0x7F)
			}
		}
	}
	if !ended {
		b = append(b, 0, 0xFF, MetaEndTrack, 0)
	}
	return b
}
