//go:build js && wasm && tinygo

package dom

// handlesSpread is for Go's finalizer lists, which TinyGo has not.
func handlesSpread() {}
