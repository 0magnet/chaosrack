package videodeck

import (
	"path"
	"strings"
)

// pictureTypes are the files taken for still pictures, by their endings, and the
// types they are served as. SVG is none of them: it can hold script and name
// files elsewhere.
var pictureTypes = map[string]string{
	".avif": "image/avif",
	".gif":  "image/gif",
	".jfif": "image/jpeg",
	".jpeg": "image/jpeg",
	".jpg":  "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
}

// PictureLongest is the most of a picture's width or height that is kept, in
// pixels. Every WebGL 2 has a texture that long (OpenGL ES 3.0.6, table 6.28).
const PictureLongest = 2048

// PictureSize is w by h scaled down, in its shape, to PictureLongest.
func PictureSize(w, h int) (int, int) {
	most := max(w, h)
	if most <= PictureLongest {
		return w, h
	}
	scaled := func(n int) int { return max((n*PictureLongest+most/2)/most, 1) }
	return scaled(w), scaled(h)
}

// PictureType reports whether mediaType is that of a still picture.
func PictureType(mediaType string) bool {
	for _, t := range pictureTypes {
		if t == mediaType {
			return true
		}
	}
	return false
}

// Picture reports whether a file is a still picture: by the image type a browser gives
// it, or where it gives none by its name.
func Picture(name, mediaType string) bool {
	if strings.HasPrefix(mediaType, "image/") {
		return PictureType(mediaType)
	}
	return pictureTypes[ending(name)] != ""
}

func ending(name string) string { return strings.ToLower(path.Ext(name)) }

// VideoNext is the nearest video of count clips after at, going by a step of way
// and round the end, so that a list plays on past its pictures. It is not ok when
// at is the only one.
func VideoNext(at, way, count int, picture func(int) bool) (next int, ok bool) {
	for range count - 1 {
		at = ((at+way)%count + count) % count
		if !picture(at) {
			return at, true
		}
	}
	return 0, false
}
