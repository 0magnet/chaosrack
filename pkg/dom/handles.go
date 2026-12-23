//go:build js && wasm && !tinygo

package dom

import "unsafe"

// Every object and string that comes from the page is given a finalizer by
// syscall/js, and Go keeps a span's finalizers in a list it walks from the
// start to add one (runtime.specialFindSplicePoint). The values are eight
// bytes, a thousand to a span, so while the panel is built each new one
// walked past hundreds: a sixth of the time the page took to open.
//
// handlesSpread leaves the span the next values would go in, so no list gets
// long. The rest of the span is garbage, made and collected faster than the
// lists are walked. It is called for every second listener, and each of those
// comes with about twenty values.
func handlesSpread() {
	const spanSize = 8 << 10
	block := new([16]byte)                             // the size class of the values' own blocks
	first := uintptr(unsafe.Pointer(block)) / spanSize //nolint:gosec // its address, only compared
	for range spanSize / 16 {
		handlesRest = block
		if block = new([16]byte); uintptr(unsafe.Pointer(block))/spanSize != first { //nolint:gosec // as above
			break
		}
	}
}

// handlesRest is written so that the blocks are really allocated.
var handlesRest *[16]byte //nolint:unused // only ever written
