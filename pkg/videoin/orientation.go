//go:build !js

package videoin

import (
	"bytes"
	"encoding/binary"
)

// orientation is how the picture b, a JPEG, a PNG or a WebP, is to be turned to be
// upright, 1 to 8 as EXIF counts them (CIPA DC-008, 4.6.4, tag 0x0112), 1 for as it is.
func orientation(b []byte) int {
	exif := exifIn(b)
	exif = bytes.TrimPrefix(exif, []byte("Exif\x00\x00"))
	if len(exif) < 8 {
		return 1
	}
	var order binary.ByteOrder = binary.BigEndian
	if string(exif[:2]) == "II" {
		order = binary.LittleEndian
	}
	at := uint64(order.Uint32(exif[4:]))
	if at+2 > uint64(len(exif)) {
		return 1
	}
	entries := exif[at+2:]
	for range order.Uint16(exif[at:]) {
		if len(entries) < 12 {
			break
		}
		if order.Uint16(entries) == 0x0112 {
			if way := int(order.Uint16(entries[8:])); way >= 1 && way <= 8 {
				return way
			}
			break
		}
		entries = entries[12:]
	}
	return 1
}

// exifIn is the EXIF of the picture b, nil for one with none.
func exifIn(b []byte) []byte {
	switch {
	case bytes.HasPrefix(b, []byte{0xff, 0xd8}):
		return exifInJPEG(b[2:])
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return chunkNamed(b[8:], "eXIf", binary.BigEndian, true)
	case bytes.HasPrefix(b, []byte("RIFF")) && len(b) > 12 && string(b[8:12]) == "WEBP":
		return chunkNamed(b[12:], "EXIF", binary.LittleEndian, false)
	}
	return nil
}

// exifInJPEG looks through the segments up to the picture itself.
func exifInJPEG(b []byte) []byte {
	for len(b) >= 4 && b[0] == 0xff && b[1] != 0xda {
		long := int(binary.BigEndian.Uint16(b[2:]))
		if long < 2 || 2+long > len(b) {
			return nil
		}
		if body := b[4 : 2+long]; b[1] == 0xe1 && bytes.HasPrefix(body, []byte("Exif\x00\x00")) {
			return body
		}
		b = b[2+long:]
	}
	return nil
}

// chunkNamed is the chunk name among those of b: a PNG's have their length before
// the name and a sum after them, a RIFF's come at even places.
func chunkNamed(b []byte, name string, order binary.ByteOrder, png bool) []byte {
	for len(b) >= 8 {
		called, long := string(b[:4]), uint64(order.Uint32(b[4:]))
		after := long + long%2
		if png {
			called, long = string(b[4:8]), uint64(order.Uint32(b))
			after = long + 4
		}
		b = b[8:]
		if long > uint64(len(b)) {
			return nil
		}
		if called == name {
			return b[:long]
		}
		b = b[min(after, uint64(len(b))):]
	}
	return nil
}
