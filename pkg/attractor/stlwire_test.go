package attractor

import (
	"encoding/binary"
	"math"
	"testing"
)

// A file that declares more triangles than it holds is refused before room
// is made for them, which ended the process.
func TestSTLFileWireRefusesACountTheFileCannotHold(t *testing.T) {
	data := make([]byte, 200)
	binary.LittleEndian.PutUint32(data[80:], math.MaxUint32)
	if _, err := STLFileWire(data); err == nil {
		t.Error("200 bytes declaring four billion triangles were read")
	}
}
