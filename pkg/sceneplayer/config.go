package sceneplayer

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/scene"
)

// Config is what the player plays, as `chaosrack scene export` writes it
// into the page: the scenes' files beside the page, a playlist's timing as
// render's flags take it, and controls as name=value.
type Config struct {
	// Title is what the page shows before it plays.
	Title      string   `json:"title,omitempty"`
	Scenes     []string `json:"scenes"`
	Each       string   `json:"each,omitempty"`
	Crossfade  string   `json:"crossfade,omitempty"`
	Transition string   `json:"transition,omitempty"`
	Controls   []string `json:"controls,omitempty"`
}

// ConfigRead reads the page's config, JSON, with a link's query string
// laid over it: each, crossfade and transition as the page's links take
// them, and any other key a scene control, as ?drive=0.8 turns drive.
func ConfigRead(text, query string) (Config, error) {
	var c Config
	if err := json.Unmarshal([]byte(text), &c); err != nil {
		return c, fmt.Errorf("the player's config: %w", err)
	}
	if len(c.Scenes) == 0 {
		return c, fmt.Errorf("the player's config names no scene")
	}
	q, err := url.ParseQuery(strings.TrimPrefix(query, "?"))
	if err != nil {
		return c, fmt.Errorf("the link's query: %w", err)
	}
	for _, k := range slices.Sorted(func(yield func(string) bool) {
		for k := range q {
			if !yield(k) {
				return
			}
		}
	}) {
		v := q.Get(k)
		switch k {
		case "each":
			c.Each = v
		case "crossfade":
			c.Crossfade = v
		case "transition":
			c.Transition = v
		default:
			if k != "" {
				c.Controls = append(c.Controls, k+"="+v)
			}
		}
	}
	return c, nil
}

// Playlist is c's scenes and their timing, checked.
func (c Config) Playlist() (scene.Playlist, error) {
	return scene.PlaylistParse(strings.Join(c.Scenes, ","), c.Each, c.Crossfade, c.Transition)
}
