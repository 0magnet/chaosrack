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
// Ported to Go from libomtnet (github.com/openmediatransport/libomtnet),
// whose files the comments cite by name and line.

// Package omt is Open Media Transport in pure Go: a sender and a receiver of
// VMX1 video, FPA1 audio and XML metadata over TCP, and DNS-SD discovery of
// _omt._tcp sources without Avahi.
//
// The protocol is PROTOCOL.md of libomtnet. Where that document is silent
// or disagrees with libomtnet's C#, this follows the C#, and the comment
// says where.
package omt

import (
	"encoding/xml"
	"strings"
)

// FrameType is a frame's kind, a bit each so that subscriptions combine
// (OMTFrameType, OMTPublicTypes.cs).
type FrameType uint8

// The frame types.
const (
	FrameMetadata FrameType = 1
	FrameVideo    FrameType = 2
	FrameAudio    FrameType = 4
)

// Codec is a FourCC, as the extended headers carry it.
type Codec uint32

// The codecs (OMTCodec, OMTPublicTypes.cs).
const (
	CodecVMX1 Codec = 0x31584D56
	CodecFPA1 Codec = 0x31415046
	CodecUYVY Codec = 0x59565955
	CodecYUY2 Codec = 0x32595559
	CodecBGRA Codec = 0x41524742
	CodecNV12 Codec = 0x3231564E
	CodecYV12 Codec = 0x32315659
	CodecUYVA Codec = 0x41565955
	CodecP216 Codec = 0x36313250
	CodecPA16 Codec = 0x36314150
)

// VideoFlags describe a video frame (OMTVideoFlags, OMTPublicTypes.cs).
type VideoFlags int32

// The flags.
const (
	VideoInterlaced    VideoFlags = 1
	VideoAlpha         VideoFlags = 2
	VideoPremultiplied VideoFlags = 4
	VideoPreview       VideoFlags = 8
	VideoHighBitDepth  VideoFlags = 16
)

// ColorSpace is a video frame's matrix: 0 undefined, 601 or 709.
type ColorSpace int32

// The color spaces.
const (
	ColorSpaceUndefined ColorSpace = 0
	ColorSpaceBT601     ColorSpace = 601
	ColorSpaceBT709     ColorSpace = 709
)

// Quality is the quality a receiver asks of a sender (OMTQuality,
// OMTPublicTypes.cs).
type Quality int

// The qualities.
const (
	QualityDefault Quality = 0
	QualityLow     Quality = 1
	QualityMedium  Quality = 50
	QualityHigh    Quality = 100
)

// String is the name the suggested quality command carries.
func (q Quality) String() string {
	switch q {
	case QualityLow:
		return "Low"
	case QualityMedium:
		return "Medium"
	case QualityHigh:
		return "High"
	}
	return "Default"
}

// qualityParse is the quality named s, as OMTChannel.cs ProcessMetadata
// matches the enum's names.
func qualityParse(s string) (Quality, bool) {
	for _, q := range []Quality{QualityDefault, QualityLow, QualityMedium, QualityHigh} {
		if q.String() == s {
			return q, true
		}
	}
	return QualityDefault, false
}

// Tally is whether a source is on a switcher's preview or program.
type Tally struct {
	Preview bool
	Program bool
}

// The limits and defaults (OMTConstants.cs).
const (
	PortStart          = 6400
	PortEnd            = 6600
	DiscoveryPort      = 6399 // OMTPublicConstants.DISCOVERY_SERVER_DEFAULT_PORT
	VideoMaxSize       = 10485760
	AudioMaxSize       = 1048576
	MetadataMaxSize    = 65536
	MetadataQueueMax   = 60
	URLPrefix          = "omt://"
	headerLength       = 16
	videoHeaderLength  = 32
	audioHeaderLength  = 24
	protocolVersion    = 1
	audioChannelsLimit = 32
)

// The fixed commands. Receivers match them exactly, the double == in the
// tally ones too (OMTMetadata.cs:38-49).
const (
	commandSubscribeVideo    = `<OMTSubscribe Video="true" />`
	commandSubscribeAudio    = `<OMTSubscribe Audio="true" />`
	commandSubscribeMetadata = `<OMTSubscribe Metadata="true" />`
	commandPreviewOn         = `<OMTSettings Preview="true" />`
	commandPreviewOff        = `<OMTSettings Preview="false" />`
	commandTallyPreview      = `<OMTTally Preview="true" Program=="false" />`
	commandTallyProgram      = `<OMTTally Preview="false" Program=="true" />`
	commandTallyBoth         = `<OMTTally Preview="true" Program=="true" />`
	commandTallyNone         = `<OMTTally Preview="false" Program=="false" />`
	prefixQuality            = `<OMTSettings Quality=`
	prefixIdentity           = `<OMTInfo`
	prefixRedirect           = `<OMTRedirect`
)

// tallyCommand is OMTMetadata.FromTally (OMTMetadata.cs:106).
func tallyCommand(t Tally) string {
	switch {
	case t.Preview && t.Program:
		return commandTallyBoth
	case t.Preview:
		return commandTallyPreview
	case t.Program:
		return commandTallyProgram
	}
	return commandTallyNone
}

// tallyParse is the tally a command sets, if it is one.
func tallyParse(s string) (Tally, bool) {
	switch s {
	case commandTallyBoth:
		return Tally{true, true}, true
	case commandTallyPreview:
		return Tally{Preview: true}, true
	case commandTallyProgram:
		return Tally{Program: true}, true
	case commandTallyNone:
		return Tally{}, true
	}
	return Tally{}, false
}

// qualityCommand is the suggested quality command (OMTReceive.cs
// SendSuggestedQuality, the SUGGESTED_QUALITY template of OMTMetadata.cs).
func qualityCommand(q Quality) string {
	return prefixQuality + `"` + q.String() + `" />`
}

// qualityCommandParse reads the Quality attribute of a suggested quality
// command, as OMTChannel.cs ProcessMetadata does.
func qualityCommandParse(s string) (Quality, bool) {
	var v struct {
		Quality string `xml:"Quality,attr"`
	}
	if xml.Unmarshal([]byte(s), &v) != nil {
		return QualityDefault, false
	}
	return qualityParse(v.Quality)
}

// Identity is what a sender says it is (OMTSenderInfo, OMTPublicTypes.cs).
type Identity struct {
	ProductName  string `xml:"ProductName,attr"`
	Manufacturer string `xml:"Manufacturer,attr"`
	Version      string `xml:"Version,attr"`
}

// XML is the OMTInfo element, as XmlTextWriter writes it
// (OMTPublicTypes.cs:238).
func (id Identity) XML() string {
	var b strings.Builder
	b.WriteString("<OMTInfo")
	for _, a := range [][2]string{{"ProductName", id.ProductName}, {"Manufacturer", id.Manufacturer}, {"Version", id.Version}} {
		b.WriteString(" " + a[0] + `="`)
		_ = xml.EscapeText(&b, []byte(a[1])) //nolint:errcheck,gosec // a bytes.Buffer does not fail
		b.WriteString(`"`)
	}
	b.WriteString(" />")
	return b.String()
}

// identityParse reads an OMTInfo element.
func identityParse(s string) (Identity, bool) {
	var id Identity
	if !strings.HasPrefix(s, prefixIdentity) || xml.Unmarshal([]byte(s), &id) != nil {
		return Identity{}, false
	}
	return id, true
}
