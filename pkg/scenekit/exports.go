//go:build wasip1 || tinygo

package scenekit

// The module's exports, the same ABI as skywire's wasm routing policies:
// the host allocs room for its JSON in the module's memory, writes it there
// and calls scene_init or scene_frame with where it is; the answer comes
// back as ptr | len<<32, or 0 when the scene could not read what it got.

import (
	"encoding/json"
	"unsafe"
)

// inbox holds what the host is writing, and outbox the last answer, until
// the next call: the module's GC must not take either while the host reads.
var inbox, outbox []byte

//go:wasmexport alloc
func exportAlloc(size uint32) uint32 {
	inbox = make([]byte, max(size, 1))
	return uint32(uintptr(unsafe.Pointer(&inbox[0])))
}

//go:wasmexport scene_init
func exportSceneInit(ptr, n uint32) uint64 {
	var s Setup
	if json.Unmarshal(input(ptr, n), &s) != nil {
		return 0
	}
	var p Plan
	if registered.Init != nil {
		p = registered.Init(s)
	}
	return answer(p)
}

//go:wasmexport scene_frame
func exportSceneFrame(ptr, n uint32) uint64 {
	var in In
	if json.Unmarshal(input(ptr, n), &in) != nil || registered.Frame == nil {
		return 0
	}
	return answer(registered.Frame(in))
}

func input(ptr, n uint32) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(uintptr(ptr))), n)
}

func answer(v any) uint64 {
	b, err := json.Marshal(v)
	if err != nil || len(b) == 0 {
		return 0
	}
	outbox = b
	return uint64(uintptr(unsafe.Pointer(&outbox[0]))) | uint64(len(outbox))<<32
}
