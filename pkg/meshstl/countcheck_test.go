package meshstl

import (
	"encoding/binary"
	"strings"
	"testing"
)

// binaryDeclaring is a binary STL of one triangle under header, declaring
// count of them.
func binaryDeclaring(header string, count uint32) []byte {
	b := make([]byte, stlHeaderBytes+stlCountBytes+stlTriangleBytes)
	copy(b, header)
	binary.LittleEndian.PutUint32(b[stlHeaderBytes:], count)
	return b
}

// The count is believed only as far as the file has bytes for it, whatever
// the header says; text has no count.
func TestCountCheck(t *testing.T) {
	facet := "\nfacet normal 0 0 1\nouter loop\nvertex 0 0 0\nvertex 1 0 0\nvertex 0 1 0\nendloop\nendfacet\nendsolid\n"
	for name, c := range map[string]struct {
		data []byte
		ok   bool
	}{
		"empty":                    {nil, true},
		"one triangle":             {binaryDeclaring("", 1), true},
		"one too many":             {binaryDeclaring("", 2), false},
		"four billion":             {binaryDeclaring("", 0xffffffff), false},
		"binary headed solid":      {binaryDeclaring("solid by some CAD", 1), true},
		"binary headed solid, bad": {binaryDeclaring("solid by some CAD", 9), false},
		"text":                     {[]byte("solid t" + facet), true},
		// The parser takes this for binary, for want of a space after solid.
		"text the parser reads as binary": {[]byte("solid" + facet), false},
	} {
		err := CountCheck(c.data)
		if (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
		if err != nil && !strings.Contains(err.Error(), "triangles") {
			t.Errorf("%s: the error does not explain the refusal: %v", name, err)
		}
	}
}
