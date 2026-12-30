//go:build js

package videotake

import (
	"errors"
	"image"
	"time"
)

var errNoWebM = errors.New("a browser runs no ffmpeg: put FORMAT at gif")

// WebMReady is why a WebM cannot be recorded here.
func WebMReady() error { return errNoWebM }

// WebMStart starts nothing in a browser.
func WebMStart(string, image.Point, int, int, int, time.Time) (Take, error) { return nil, errNoWebM }
