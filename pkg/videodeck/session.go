package videodeck

import "github.com/0magnet/chaosrack/pkg/songdeck"

// DeadMost is how many stations in a row may give no picture before the band
// stops looking: then it is the network, or a country whose stations keep to it.
const DeadMost = 8

// DeadList is the stations that gave no picture, for as long as the page is open.
type DeadList struct {
	dead  map[string]bool
	inRow int
}

// Mark notes that url gave no picture, and reports whether to go on to another.
func (d *DeadList) Mark(url string) (another bool) {
	if d.dead == nil {
		d.dead = map[string]bool{}
	}
	d.dead[url] = true
	d.inRow++
	return d.inRow < DeadMost
}

// Fresh begins the count of those in a row again: a picture came, or a hand chose.
func (d *DeadList) Fresh() { d.inRow = 0 }

// Has reports whether url is one of them.
func (d *DeadList) Has(url string) bool { return d.dead[url] }

// Next is the nearest of count entries from at, going by a step of way and round
// the end, that is not dead, at itself first. It is not ok when all are.
func (d *DeadList) Next(at, way, count int, url func(int) string) (next int, ok bool) {
	for range count {
		at = (at%count + count) % count
		if !d.Has(url(at)) {
			return at, true
		}
		at += way
	}
	return 0, false
}

// Following is the video after at of count: round the end of the list, as a
// video dropped on the page has always played again.
func Following(at, count int) int {
	if next, ok := songdeck.After(at, count, 1); ok {
		return next
	}
	return 0
}
