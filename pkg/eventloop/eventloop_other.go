//go:build !js

package eventloop

// Yield returns at once: only a browser's one thread has to be given back.
func Yield() {}
