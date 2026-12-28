package rackhost

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// A still picture of the Video bay's folder on this rack stands in the list as a
// video does, silent and without an end.

// stillPlaying is the sound of a picture: none, and never over.
type stillPlaying struct{}

func (stillPlaying) Take(_, _ []float32) int         { return 0 }
func (stillPlaying) Length() (length, start float64) { return 0, 0 }
func (stillPlaying) Ended() (ended bool, err error)  { return false, nil }
func (stillPlaying) Close()                          {}

// picture reports whether entry i is a still picture, which no song is.
func (b *songBank) picture(i int) bool {
	return b.round && i >= 0 && i < len(b.names) && videodeck.Picture(b.names[i], "")
}

// pictureOn reports whether a still picture is on.
func (b *songBank) pictureOn() bool { return b.on && b.picture(b.at) }

// videoAfter is the entry to go on to from the one on by way, for the bank whose
// list goes round: a video, as a picture would stay for good.
func (b *songBank) videoAfter(way int) (i int, ok bool) {
	return videodeck.VideoNext(b.at, way, len(b.names), b.picture)
}

// pictureSaid is what the bay says of the picture on. Called with the camera's lock
// held.
func (v *videoFeed) pictureSaid() string {
	if v.src != nil {
		if f := v.src.Frame(); f != nil && f.Still {
			return "picture, shown at " + strconv.Itoa(f.W) + "x" + strconv.Itoa(f.H)
		}
	}
	return "reading"
}
