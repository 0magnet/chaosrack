package attractor

import (
	"cmp"
	"hash/fnv"
	"slices"
	"strings"
)

// Live stations on the faces of the Video Solids, between those with a model of their own.
// Any number of faces may have one, and those nearest the eye play.

// VideoCubeStations is how many of the faces have a station, with VideoCubeModels.
const VideoCubeStations = "videocube-tv"

// FaceShown is what a face has: the station at Station, or else the model at Model. Both
// count from 0.
type FaceShown struct {
	Station, Model int
	TV             bool
}

// FacesShown is what each of count faces has with stations of them on the air, which are
// spread evenly. A station's face has the model too, until there is a picture.
func FacesShown(count, stations int) []FaceShown {
	stations = min(max(stations, 0), count)
	out := make([]FaceShown, count)
	for i := range out {
		at := i * stations / count
		out[i] = FaceShown{Station: at, Model: i % len(FaceModels), TV: (i+1)*stations/count > at}
	}
	return out
}

// faceStationsMixed is stations once each, in an order that has nothing to do with their
// names: list has one under several names, and its versions beside each other.
func faceStationsMixed(stations []videoStation) []videoStation {
	order := func(s videoStation) uint32 {
		h := fnv.New32a()
		_, _ = h.Write([]byte(s.url)) //nolint:errcheck // never fails
		return h.Sum32()
	}
	had := map[string]bool{}
	var out []videoStation
	for _, s := range stations {
		if name := faceStationName(s.name); !had[name] && !had[s.url] {
			had[name], had[s.url] = true, true
			out = append(out, s)
		}
	}
	slices.SortStableFunc(out, func(a, b videoStation) int { return cmp.Compare(order(a), order(b)) })
	return out
}

// videoStation is a station by its name and where its stream is.
type videoStation struct{ name, url string }

// faceStationName is name without the number of lines at its end.
func faceStationName(name string) string {
	words := strings.Fields(strings.ToLower(name))
	if n := len(words); n > 1 && strings.HasSuffix(words[n-1], "p") && strings.Trim(words[n-1], "0123456789") == "p" {
		words = words[:n-1]
	}
	return strings.Join(words, " ")
}
