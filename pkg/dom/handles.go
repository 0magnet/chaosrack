//go:build js && wasm && !tinygo

package dom

import "unsafe"

// Every object and string that comes from the page is given a finalizer by
// syscall/js, and Go keeps a span's finalizers in a list it walks from the
// start to add one (runtime.specialFindSplicePoint). The values are eight
// bytes, a thousand to a span, so while the panel is built each new one
// walked past hundreds: a sixth of the time the page took to open.
//
// handlesSpread leaves the span the next values would go in once it holds
// some, so no list gets long. The rest of the span is garbage, made and
// collected faster than the lists are walked.
func handlesSpread() {
	if handlesSeen++; handlesSeen%handlesEvery != 0 {
		return
	}
	const spanSize = 8 << 10
	block := new([16]byte) // the size class of the values' own blocks
	first := uintptr(unsafe.Pointer(block)) / spanSize
	for range spanSize / 16 {
		handlesRest = block
		if block = new([16]byte); uintptr(unsafe.Pointer(block))/spanSize != first {
			break
		}
	}
}

// handlesEvery is how many listeners are added between two spreads. A
// listener comes with about twenty values.
const handlesEvery = 4

var (
	handlesSeen int
	handlesRest *[16]byte
)
