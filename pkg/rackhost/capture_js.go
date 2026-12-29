//go:build js

package rackhost

// hostCapture has no machine to capture in a browser: the page's own audio
// source is the page's.
func hostCapture(string, func([]float32) error) (func(), error) {
	return nil, errCaptureNone
}

// hostCaptureApart is nil: there is no capture of the machine to leave the
// rack's own sound out of.
var hostCaptureApart func(source string, write func([]float32) error, apart func(bool)) (func(), error)

// roomFiles reports whether the rack can read a file by its path.
const roomFiles = false
