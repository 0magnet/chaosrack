package racklink

import (
	"encoding/json"
	"fmt"
)

// OpCaptionSet shows narration over a page's scene (pkg/rackmcp's
// caption_set).
const OpCaptionSet = "captionset"

// Caption is narration shown over the scene: Text for Seconds (until the
// next caption when 0), at Position "bottom", "top" or "middle", in letters
// Size times the usual height.
type Caption struct {
	Text     string  `json:"text"`
	Seconds  float64 `json:"seconds,omitempty"`
	Position string  `json:"position,omitempty"`
	Size     float64 `json:"size,omitempty"`
}

// PageCaptioner is a page that shows captions. A page built before them
// answers OpCaptionSet "no operation".
type PageCaptioner interface {
	CaptionSet(c Caption) error
}

func answerCaptioner(rack PageRack, r Request) (bool, error) {
	if r.Op != OpCaptionSet {
		return false, nil
	}
	c, ok := rack.(PageCaptioner)
	if !ok {
		return true, fmt.Errorf("racklink: no operation %q", r.Op)
	}
	var a Caption
	if err := json.Unmarshal(r.Args, &a); err != nil {
		return true, err
	}
	return true, c.CaptionSet(a)
}

// CaptionSet shows c over the page's scene; an empty Text clears it.
func (cl *Client) CaptionSet(c Caption) error { return cl.play(OpCaptionSet, c, nil) }
