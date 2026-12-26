//go:build js && !canvasonly

package videoin

import "errors"

// Open has no camera to open in the browser's Gio rack: the page reads its
// camera itself (pkg/attractor).
func Open(string) (Source, error) { return nil, errOpen }

// OpenOnce has no file to open here either.
func OpenOnce(string, float64) (Source, error) { return nil, errOpen }

var errOpen = errors.New("not read by the Gio rack in a browser; the page's own rack reads it")
