// Package videodeck is the Video bay apart from what plays it: its bands, which
// files are videos, and which of the public TV stations it may show.
package videodeck

import (
	"strings"

	"github.com/0magnet/chaosrack/pkg/songdeck"
)

// The positions of SOURCE, in order.
const (
	BandTV     = "TV"
	BandFile   = "FILE"
	BandScreen = "SCREEN"
	BandCamera = "CAM"
	BandHost   = "HOST"
	BandTest   = "TEST"
	BandModel  = "MODEL"
)

// Bands are those positions as the selector has them.
var Bands = []string{BandTV, BandFile, BandScreen, BandCamera, BandHost, BandTest, BandModel}

// videoTypes are the files taken for videos, by their endings, and the types
// they are served as.
var videoTypes = map[string]string{
	".3gp":  "video/3gpp",
	".avi":  "video/x-msvideo",
	".flv":  "video/x-flv",
	".m2ts": "video/mp2t",
	".m4v":  "video/mp4",
	".mkv":  "video/x-matroska",
	".mov":  "video/quicktime",
	".mp4":  "video/mp4",
	".mpeg": "video/mpeg",
	".mpg":  "video/mpeg",
	".ogv":  "video/ogg",
	".ts":   "video/mp2t",
	".webm": "video/webm",
	".wmv":  "video/x-ms-wmv",
}

// Type is the media type the video or picture name is served as, "" for a file that
// is neither.
func Type(name string) string {
	if t := videoTypes[ending(name)]; t != "" {
		return t
	}
	return pictureTypes[ending(name)]
}

// Video reports whether a file is a video: by its name, or by the type a browser
// gives it, where that is not one of the Radio's songs called a video.
func Video(name, mediaType string) bool {
	return videoTypes[ending(name)] != "" || strings.HasPrefix(mediaType, "video/") && !songdeck.Song(name, mediaType)
}

// FolderOpen opens the folder of videos and pictures dir, with songdeck's guards.
func FolderOpen(dir string) (*songdeck.Folder, error) { return songdeck.FolderOf(dir, Type) }

// ServedPath is where chaosrack serve --videos has the folder: its Listing
// there, and each file under it by its path in the folder.
const ServedPath = "/videos/"

// Listing is what a page is told of the folder: its videos, and its pictures
// among them.
type Listing struct {
	Videos []string `json:"videos"`
}
