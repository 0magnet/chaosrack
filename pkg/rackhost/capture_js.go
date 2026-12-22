//go:build js

package rackhost

// hostCapture has no machine to capture in a browser: the page's own audio
// source is the page's.
func hostCapture(string, func([]float32) error) (func(), error) {
	return nil, errCaptureNone
}
