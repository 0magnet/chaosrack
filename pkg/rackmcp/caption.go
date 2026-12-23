package rackmcp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/racklink"
)

// Captioner is a rack that shows narration over its scene: *rackhost.Rack
// and PageRack are.
type Captioner interface {
	CaptionSet(c racklink.Caption) error
}

// What one caption may be.
const (
	captionRunesMost   = 280
	captionSecondsMost = 600
	captionSizeLeast   = 0.5
	captionSizeMost    = 3
)

// captionPositions are the places a caption may go.
var captionPositions = []string{"bottom", "top", "middle"}

// CaptionSetArgs is caption_set's input.
type CaptionSetArgs struct {
	Text     string  `json:"text" jsonschema:"what to show, up to 280 characters; empty clears the caption"`
	Seconds  float64 `json:"seconds,omitempty" jsonschema:"how long it shows before it fades, up to 600; until the next caption unless given"`
	Position string  `json:"position,omitempty" jsonschema:"bottom, top or middle of the scene; bottom unless given"`
	Size     float64 `json:"size,omitempty" jsonschema:"letter height as a multiple of the usual, 0.5 to 3; 1 unless given"`
}

func captionTools(s *mcp.Server, p player) {
	mcp.AddTool(s, &mcp.Tool{Name: "caption_set", Description: "Show narration over the scene, large plain letters on a soft dark band, " +
		"for seconds (until the next caption unless given), then fade it out. position is bottom, top or middle; size scales the letters 0.5 to 3. " +
		"Empty text clears it. scene_screenshot shows it, and so do a native rack's recordings."}, p.captionSet)
}

func (p player) captionSet(_ context.Context, _ *mcp.CallToolRequest, a CaptionSetArgs) (*mcp.CallToolResult, Done, error) {
	c, ok := p.r.(Captioner)
	if !ok {
		return nil, Done{}, errors.New("this rack does not show captions")
	}
	caption, err := CaptionOf(a)
	if err != nil {
		return nil, Done{}, err
	}
	return nil, Done{Done: true}, c.CaptionSet(caption)
}

// CaptionOf checks a and fills in its defaults.
func CaptionOf(a CaptionSetArgs) (racklink.Caption, error) {
	text := strings.TrimSpace(a.Text)
	if n := len([]rune(text)); n > captionRunesMost {
		return racklink.Caption{}, fmt.Errorf("text is %d characters, more than %d", n, captionRunesMost)
	}
	if a.Seconds < 0 || a.Seconds > captionSecondsMost {
		return racklink.Caption{}, fmt.Errorf("seconds %g is outside 0 to %d", a.Seconds, captionSecondsMost)
	}
	pos := a.Position
	if pos == "" {
		pos = captionPositions[0]
	}
	known := false
	for _, k := range captionPositions {
		known = known || k == pos
	}
	if !known {
		return racklink.Caption{}, fmt.Errorf("position %q is not one of %s", pos, strings.Join(captionPositions, ", "))
	}
	size := a.Size
	if size == 0 {
		size = 1
	}
	if size < captionSizeLeast || size > captionSizeMost {
		return racklink.Caption{}, fmt.Errorf("size %g is outside %g to %g", size, captionSizeLeast, float64(captionSizeMost))
	}
	return racklink.Caption{Text: captionQuotesCurl(text), Seconds: a.Seconds, Position: pos, Size: size}, nil
}

// captionQuotesCurl turns each straight apostrophe into a curly one: ’ after
// a letter or digit (it’s, Thomas’) and ‘ before one. The page's system-ui
// font drew the straight one with a wide gap on each side ("it ' s").
func captionQuotesCurl(text string) string {
	if !strings.Contains(text, "'") {
		return text
	}
	rs := []rune(text)
	word := func(i int) bool {
		return i >= 0 && i < len(rs) && (unicode.IsLetter(rs[i]) || unicode.IsDigit(rs[i]))
	}
	for i, r := range rs {
		if r != '\'' {
			continue
		}
		switch {
		case word(i - 1):
			rs[i] = '’'
		case word(i + 1):
			rs[i] = '‘'
		}
	}
	return string(rs)
}

// CaptionSet shows c over the page's scene.
func (p PageRack) CaptionSet(c racklink.Caption) error {
	l, ok := p.Link.(Captioner)
	if !ok {
		return errors.New("this page does not show captions")
	}
	return l.CaptionSet(c)
}
