package videodeck

import (
	"testing"
)

func TestPicturesAreToldFromVideosAndSongs(t *testing.T) {
	for _, c := range []struct {
		name, media    string
		picture, video bool
	}{
		{"a.PNG", "", true, false}, {"a.jpg", "image/jpeg", true, false}, {"b/a.jpeg", "", true, false}, {"a.webp", "", true, false},
		{"a.gif", "image/gif", true, false}, {"a.avif", "", true, false}, {"photo", "image/jpeg", true, false},
		{"a.svg", "image/svg+xml", false, false}, {"a.svg", "", false, false}, {"a.png", "image/svg+xml", false, false},
		{"a.heic", "image/heic", false, false}, {"a.mp4", "video/mp4", false, true}, {"a.mp3", "audio/mpeg", false, false}, {"png", "", false, false},
	} {
		if got := Picture(c.name, c.media); got != c.picture {
			t.Errorf("%s %s is a picture: %t", c.name, c.media, got)
		}
		if got := Video(c.name, c.media); got != c.video {
			t.Errorf("%s %s is a video: %t", c.name, c.media, got)
		}
	}
	if Type("a.JPG") != "image/jpeg" || Type("a.mp4") != "video/mp4" || Type("a.svg") != "" {
		t.Error("the folder serves another type")
	}
}

func TestALargePictureIsScaledDownInItsShape(t *testing.T) {
	for _, c := range [][4]int{{640, 480, 640, 480}, {2048, 100, 2048, 100}, {8000, 6000, 2048, 1536}, {6000, 8000, 1536, 2048}, {100000, 10, 2048, 1}, {2049, 2049, 2048, 2048}} {
		if w, h := PictureSize(c[0], c[1]); w != c[2] || h != c[3] {
			t.Errorf("%dx%d is made %dx%d, want %dx%d", c[0], c[1], w, h, c[2], c[3])
		}
	}
}

func TestAListPlaysOnPastItsPictures(t *testing.T) {
	const list = "vppvp" // a video, two pictures, a video, a picture
	picture := func(i int) bool { return list[i] == 'p' }
	for _, c := range []struct {
		at, way, want int
	}{{0, 1, 3}, {3, 1, 0}, {0, -1, 3}, {3, -1, 0}, {1, 1, 3}, {4, 1, 0}} {
		if got, ok := VideoNext(c.at, c.way, len(list), picture); !ok || got != c.want {
			t.Errorf("after %d by %d comes %d %t, want %d", c.at, c.way, got, ok, c.want)
		}
	}
	if _, ok := VideoNext(0, 1, 3, picture); ok {
		t.Error("another video follows the only one among pictures")
	}
	if _, ok := VideoNext(0, 1, 0, picture); ok {
		t.Error("there is a video in an empty list")
	}
}
