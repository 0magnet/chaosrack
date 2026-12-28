package canvasrack

import "strings"

// LinkLoad sets the rack as a permalink of the page says, or its fragment
// alone, over the settings the store kept. skipped is what of it this rack
// cannot take. A link that says nothing leaves the rack as it is.
func (r *Rack) LinkLoad(link string) (skipped []string, err error) {
	if i := strings.IndexByte(link, '#'); i >= 0 {
		link = link[i+1:]
	}
	if link == "" {
		return nil, nil
	}
	_, skipped, _, err = r.rack.LinkLoad(link, false)
	return skipped, err
}
