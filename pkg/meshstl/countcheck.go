package meshstl

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// Binary STL is an 80-byte header, a uint32 triangle count, then that many
// 50-byte triangles.
const (
	stlHeaderBytes   = 80
	stlCountBytes    = 4
	stlTriangleBytes = 50
)

// CountCheck refuses a binary STL that declares more triangles than it has
// bytes for. A parser makes room for the count before it reads one, and 200
// bytes of anything declare a hundred gigabytes of them.
func CountCheck(data []byte) error {
	if len(data) < stlHeaderBytes+stlCountBytes || readAsASCII(data) {
		return nil
	}
	count := binary.LittleEndian.Uint32(data[stlHeaderBytes:])
	need := uint64(stlHeaderBytes+stlCountBytes) + uint64(count)*stlTriangleBytes
	if need > uint64(len(data)) {
		return fmt.Errorf("stl: declares %d triangles, which needs %d bytes but the file is %d",
			count, need, len(data))
	}
	return nil
}

// readAsASCII reports whether the parser reads data as text, which it does on
// "solid " alone, and data is: a binary header often begins with it too.
func readAsASCII(data []byte) bool {
	return bytes.HasPrefix(data, []byte("solid ")) &&
		bytes.Contains(bytes.ToLower(data[:min(len(data), 1024)]), []byte("facet"))
}
