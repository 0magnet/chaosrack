//go:build !linux && (!js || canvasonly)

package videoin

import "fmt"

// deviceOpen has no V4L2 here: a device camera is Linux's.
func deviceOpen(path string) (Source, error) {
	return nil, fmt.Errorf("%s: a camera device is read on Linux only; name a video file instead", path)
}
