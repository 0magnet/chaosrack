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
// Ported to Go from libomtnet: OMTFrame.cs and OMTBuffer.cs.

package omt

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

// Errors of the framing.
var (
	ErrVersion   = errors.New("omt: not a version 1 frame")
	ErrFrameSize = errors.New("omt: frame size out of range")
)

// VideoHeader is the extended header of a video frame (OMTVideoHeader,
// OMTFrame.cs).
type VideoHeader struct {
	Codec       Codec
	Width       int32
	Height      int32
	FrameRateN  int32
	FrameRateD  int32
	AspectRatio float32
	Flags       VideoFlags
	ColorSpace  ColorSpace
}

// AudioHeader is the extended header of an audio frame (OMTAudioHeader).
type AudioHeader struct {
	Codec             Codec
	SampleRate        int32
	SamplesPerChannel int32
	Channels          int32
	ActiveChannels    uint32
	Reserved          int32
}

// Frame is one frame on the wire: the header, the extended header of its
// type, the data and the frame's own metadata, which follows the data.
type Frame struct {
	Type      FrameType
	Timestamp int64 // in 100 ns units
	Video     VideoHeader
	Audio     AudioHeader
	Data      []byte
	// Metadata is the XML sent with a video or audio frame, NUL included
	// as libomtnet writes it (OMTUtils.cs:138 XMLToIntPtr).
	Metadata []byte
}

// extendedLength is the extended header's length for a frame type.
func extendedLength(t FrameType) int {
	switch t {
	case FrameVideo:
		return videoHeaderLength
	case FrameAudio:
		return audioHeaderLength
	}
	return 0
}

// frameSizeMax is the largest frame of a type this reads, past which the
// connection is broken off (VIDEO_MAX_SIZE and METADATA_FRAME_SIZE,
// OMTConstants.cs).
func frameSizeMax(t FrameType) int {
	if t == FrameMetadata {
		return MetadataMaxSize
	}
	return VideoMaxSize + videoHeaderLength + MetadataMaxSize
}

// Append writes the frame to dst. A metadata frame's XML is its Data, with
// no NUL and a metadata length of 0 (OMTBuffer.cs:109 FromMetadata).
func (f *Frame) Append(dst []byte) []byte {
	ext := extendedLength(f.Type)
	le := binary.LittleEndian
	dst = append(dst, protocolVersion, byte(f.Type))
	dst = le.AppendUint64(dst, uint64(f.Timestamp))                     //nolint:gosec // as the int64 is written
	dst = le.AppendUint16(dst, uint16(len(f.Metadata)))                 //nolint:gosec // a frame's metadata is held under 64 KB
	dst = le.AppendUint32(dst, uint32(ext+len(f.Data)+len(f.Metadata))) //nolint:gosec // frames are held under 16 MB
	switch f.Type {
	case FrameVideo:
		v := &f.Video
		for _, x := range []uint32{uint32(v.Codec), uint32(v.Width), uint32(v.Height), uint32(v.FrameRateN), uint32(v.FrameRateD), //nolint:gosec // written as they are
			math.Float32bits(v.AspectRatio), uint32(v.Flags), uint32(v.ColorSpace)} { //nolint:gosec // written as they are
			dst = le.AppendUint32(dst, x)
		}
	case FrameAudio:
		a := &f.Audio
		for _, x := range []uint32{uint32(a.Codec), uint32(a.SampleRate), uint32(a.SamplesPerChannel), uint32(a.Channels), //nolint:gosec // written as they are
			a.ActiveChannels, uint32(a.Reserved)} { //nolint:gosec // written as they are
			dst = le.AppendUint32(dst, x)
		}
	}
	dst = append(dst, f.Data...)
	return append(dst, f.Metadata...)
}

// FrameRead reads one frame from r into f, its Data and Metadata reusing
// buf's memory, and returns the buffer to pass to the next call.
func FrameRead(r io.Reader, f *Frame, buf []byte) ([]byte, error) {
	var h [headerLength + videoHeaderLength]byte
	if _, err := io.ReadFull(r, h[:headerLength]); err != nil {
		return buf, err
	}
	le := binary.LittleEndian
	if h[0] != protocolVersion {
		return buf, ErrVersion
	}
	f.Type = FrameType(h[1])
	f.Timestamp = int64(le.Uint64(h[2:])) //nolint:gosec // read as the int64 was written
	metaLen := int(le.Uint16(h[10:]))
	dataLen := int(int32(le.Uint32(h[12:]))) //nolint:gosec // an int32 on the wire
	ext := extendedLength(f.Type)
	if dataLen < ext+metaLen || dataLen > frameSizeMax(f.Type) {
		return buf, fmt.Errorf("%w: type %d, %d bytes", ErrFrameSize, f.Type, dataLen)
	}
	if ext > 0 {
		if _, err := io.ReadFull(r, h[headerLength:headerLength+ext]); err != nil {
			return buf, err
		}
		x := h[headerLength:]
		u := func(i int) uint32 { return le.Uint32(x[4*i:]) }
		if f.Type == FrameVideo {
			f.Video = VideoHeader{Codec(u(0)), int32(u(1)), int32(u(2)), int32(u(3)), int32(u(4)), //nolint:gosec // read as written
				math.Float32frombits(u(5)), VideoFlags(u(6)), ColorSpace(u(7))} //nolint:gosec // read as written
		} else {
			f.Audio = AudioHeader{Codec(u(0)), int32(u(1)), int32(u(2)), int32(u(3)), u(4), int32(u(5))} //nolint:gosec // read as written
		}
	}
	n := dataLen - ext
	if cap(buf) < n {
		buf = make([]byte, n)
	}
	buf = buf[:n]
	if _, err := io.ReadFull(r, buf); err != nil {
		return buf, err
	}
	// The frame's metadata is at the end of its data (OMTReceive.cs:1063-1076).
	f.Data, f.Metadata = buf[:n-metaLen], buf[n-metaLen:]
	return buf, nil
}

// MetadataText is a metadata frame's XML or a frame's own metadata, without
// the NUL a C sender ends it with. PROTOCOL.md has a NUL on metadata frames
// too, which OMTBuffer.cs:109 does not write.
func MetadataText(b []byte) string {
	return string(bytes.TrimRight(b, "\x00"))
}

// metadataBytes is XML as a frame's own metadata, NUL ended
// (OMTUtils.cs:138).
func metadataBytes(s string) []byte {
	if s == "" {
		return nil
	}
	return append([]byte(s), 0)
}
