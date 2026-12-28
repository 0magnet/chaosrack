package videodeck

import (
	"net/url"
	"time"
)

// DeadMost is how many stations in a row may give no picture before the rack
// stops looking: then it is the network, or a country whose stations keep to it.
const DeadMost = 8

// How long a station that refused is passed over, and one that was only slow or
// stood still, as a busy computer makes any; and how many of one site's may
// refuse, with none that played, before the rest of them are passed over too.
const (
	deadRefused  = time.Hour
	deadLate     = 3 * time.Minute
	deadSiteMost = 5
)

// DeadList is the stations to pass over, by the time until which.
type DeadList struct {
	until map[string]time.Time
	sites map[string]int // refusals by host, or -1 for one that has played
	inRow int
}

// Refused notes that url does not play, and reports whether to go on to another.
func (d *DeadList) Refused(url string, now time.Time) (another bool) {
	site := deadSite(url)
	if d.sites == nil {
		d.sites = map[string]int{}
	}
	if d.sites[site] >= 0 && !now.Before(d.until[url]) {
		d.sites[site]++
	}
	return d.pass(url, now.Add(deadRefused))
}

// Late is Refused for one that gave no picture in time, or stopped.
func (d *DeadList) Late(url string, now time.Time) (another bool) {
	return d.pass(url, now.Add(deadLate))
}

func (d *DeadList) pass(url string, until time.Time) (another bool) {
	if d.until == nil {
		d.until = map[string]time.Time{}
	}
	d.until[url] = until
	d.inRow++
	return d.inRow < DeadMost
}

// Played notes that url gave a picture.
func (d *DeadList) Played(url string) {
	if d.sites == nil {
		d.sites = map[string]int{}
	}
	d.sites[deadSite(url)] = -1
	delete(d.until, url)
	d.Fresh()
}

// deadSite is the host of a station's address.
func deadSite(address string) string {
	if u, err := url.Parse(address); err == nil && u.Host != "" {
		return u.Host
	}
	return address
}

// Fresh begins the count of those in a row again: a picture came, or a hand chose.
func (d *DeadList) Fresh() { d.inRow = 0 }

// Has reports whether url is to be passed over at now.
func (d *DeadList) Has(url string, now time.Time) bool {
	return now.Before(d.until[url]) || d.sites[deadSite(url)] >= deadSiteMost
}

// Next is the nearest of count entries from at, going by a step of way and round
// the end, that is not to be passed over, at itself first. It is not ok when all are.
func (d *DeadList) Next(at, way, count int, now time.Time, url func(int) string) (next int, ok bool) {
	for range count {
		at = (at%count + count) % count
		if !d.Has(url(at), now) {
			return at, true
		}
		at += way
	}
	return 0, false
}
