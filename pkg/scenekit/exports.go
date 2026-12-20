//go:build (wasip1 || tinygo) && !scenelinked

package scenekit

// The module's exports, the same ABI as skywire's wasm routing policies:
// the host allocs room in the module's memory, writes its input there and
// calls an export with where it is; the answer comes back as ptr | len<<32,
// or 0 when there is none. The scenelinked tag leaves them out, for a
// player built with the scene in it (scene.LoadLinked).

import (
	"encoding/json"
	"math"
	"unsafe"
)

// inbox holds what the host is writing, and outbox the last answer, until
// the next call: the module's GC must not take either while the host reads.
var (
	inbox, outbox []byte
	audioL        []float32
	audioR        []float32
)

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
	p.ABI = ABI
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

// exportSceneAudio answers n samples of the scene's sound from sample at,
// as little-endian float32s, left then right, interleaved.
//
//go:wasmexport scene_audio
func exportSceneAudio(at int64, n uint32) uint64 {
	if registered.Audio == nil || n == 0 {
		return 0
	}
	if uint32(cap(audioL)) < n {
		audioL, audioR = make([]float32, n), make([]float32, n)
	}
	l, r := audioL[:n], audioR[:n]
	clear(l)
	clear(r)
	registered.Audio(at, l, r)
	if cap(outbox) < int(n)*8 {
		outbox = make([]byte, n*8)
	}
	outbox = outbox[:n*8]
	for i := range l {
		putFloat(outbox[i*8:], l[i])
		putFloat(outbox[i*8+4:], r[i])
	}
	return packed(outbox)
}

// exportSceneAsset answers the asset named by the bytes at ptr.
//
//go:wasmexport scene_asset
func exportSceneAsset(ptr, n uint32) uint64 {
	b := registered.Assets[string(input(ptr, n))]
	if len(b) == 0 {
		return 0
	}
	outbox = b
	return packed(b)
}

func putFloat(b []byte, f float32) {
	u := math.Float32bits(f)
	b[0], b[1], b[2], b[3] = byte(u), byte(u>>8), byte(u>>16), byte(u>>24)
}

func input(ptr, n uint32) []byte {
	// ptr is an address in this module's linear memory, which the host
	// wrote through alloc.
	return unsafe.Slice((*byte)(unsafe.Add(nil, uintptr(ptr))), n)
}

func answer(v any) uint64 {
	b, err := json.Marshal(v)
	if err != nil || len(b) == 0 {
		return 0
	}
	outbox = b
	return packed(outbox)
}

func packed(b []byte) uint64 {
	return uint64(uintptr(unsafe.Pointer(&b[0]))) | uint64(len(b))<<32
}
