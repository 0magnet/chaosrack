// Package chatcontrol lets a stream's chat turn the rack's controls, within
// limits its operator sets in a file: a whitelist of controls with the range
// and step chat may use, rate limits per viewer and for everyone, an optional
// vote over a window of seconds, and Bits that push further.
//
// A command is the prefix, a control's name and a move:
//
//	!rho up      one step up
//	!rho down    one step down
//	!rho 22.5    toward 22.5
//
// Nothing outside the whitelist is ever set.
//
// The input is a Chat line from pkg/twitchchat, so other sources, such as
// channel-point redemptions from Twitch's EventSub, can feed the same
// controller by calling Hear.
package chatcontrol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Config is the chat controls' file, as JSON.
type Config struct {
	// Prefix starts a command, "!" unless set.
	Prefix string `json:"prefix,omitempty"`
	// Controls are the only controls chat may move.
	Controls []Control `json:"controls"`
	// UserSeconds is how long one viewer waits between commands, 5 unless set.
	UserSeconds float64 `json:"user_seconds,omitempty"`
	// GlobalPerMinute is the most changes chat makes a minute, all viewers
	// together, 30 unless set.
	GlobalPerMinute int `json:"global_per_minute,omitempty"`
	// BitsPerStep is how many Bits buy one more step on a move, 100 unless
	// set. In a vote, they weigh the cheer's vote the same way.
	BitsPerStep int `json:"bits_per_step,omitempty"`
	// BitsStepsMost caps the steps one cheer moves, 10 unless set.
	BitsStepsMost int `json:"bits_steps_most,omitempty"`
	// Caption shows each change over the picture, with caption_set's
	// caption.
	Caption bool `json:"caption,omitempty"`
	// CaptionPosition is where: bottom, top or middle; top unless set.
	CaptionPosition string `json:"caption_position,omitempty"`

	readOnly bool
}

// ReadOnly is the config of a chat that is read and moves nothing.
func ReadOnly() Config { return Config{readOnly: true} }

// Control is one control chat may move.
type Control struct {
	// Name is what chat types, such as rho.
	Name string `json:"name"`
	// ID is the rack's control, as controls_list lists it.
	ID string `json:"id"`
	// Min, Max and Step bound what chat may do, inside the control's own
	// range.
	Min  float64 `json:"min"`
	Max  float64 `json:"max"`
	Step float64 `json:"step"`
	// VoteSeconds collects commands for this long from the first, then
	// moves the control once by the Vote rule. 0 moves on each command.
	VoteSeconds float64 `json:"vote_seconds,omitempty"`
	// Vote is "average", the weighted mean of where the commands ask for,
	// or "majority", the place asked for most. average unless set.
	Vote string `json:"vote,omitempty"`
}

// The defaults of what a config leaves out.
const (
	prefixDefault          = "!"
	userSecondsDefault     = 5
	globalPerMinuteDefault = 30
	bitsPerStepDefault     = 100
	bitsStepsMostDefault   = 10
	voteAverage            = "average"
	voteMajority           = "majority"
)

var controlName = regexp.MustCompile(`^[a-z0-9_-]{1,24}$`)

// ConfigRead reads and checks the file at path.
func ConfigRead(path string) (Config, error) {
	b, err := os.ReadFile(path) //nolint:gosec // the file the operator named
	if err != nil {
		return Config{}, err
	}
	var c Config
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := c.check(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

// check fills in the defaults and refuses what cannot work.
func (c *Config) check() error {
	if c.Prefix == "" {
		c.Prefix = prefixDefault
	}
	if c.UserSeconds == 0 {
		c.UserSeconds = userSecondsDefault
	}
	if c.GlobalPerMinute == 0 {
		c.GlobalPerMinute = globalPerMinuteDefault
	}
	if c.BitsPerStep == 0 {
		c.BitsPerStep = bitsPerStepDefault
	}
	if c.BitsStepsMost == 0 {
		c.BitsStepsMost = bitsStepsMostDefault
	}
	if c.CaptionPosition == "" {
		c.CaptionPosition = "top"
	}
	if c.UserSeconds < 0 || c.GlobalPerMinute < 0 || c.BitsPerStep < 0 || c.BitsStepsMost < 1 {
		return errors.New("user_seconds, global_per_minute, bits_per_step and bits_steps_most may not be negative")
	}
	if len(c.Controls) == 0 && !c.readOnly {
		return errors.New("no controls: chat would have nothing to move")
	}
	seen := map[string]bool{}
	for i := range c.Controls {
		k := &c.Controls[i]
		k.Name = strings.ToLower(k.Name)
		if !controlName.MatchString(k.Name) {
			return fmt.Errorf("control %d: name %q is not 1 to 24 letters, digits, - or _", i, k.Name)
		}
		if seen[k.Name] {
			return fmt.Errorf("control %s is named twice", k.Name)
		}
		seen[k.Name] = true
		if k.ID == "" {
			return fmt.Errorf("control %s: no id", k.Name)
		}
		if !(k.Min < k.Max) || k.Step <= 0 || k.Step > k.Max-k.Min {
			return fmt.Errorf("control %s: want min < max and 0 < step <= max-min", k.Name)
		}
		if k.Vote == "" {
			k.Vote = voteAverage
		}
		if k.Vote != voteAverage && k.Vote != voteMajority {
			return fmt.Errorf("control %s: vote %q is not average or majority", k.Name, k.Vote)
		}
		if k.VoteSeconds < 0 || k.VoteSeconds > 600 {
			return fmt.Errorf("control %s: vote_seconds %g is outside 0 to 600", k.Name, k.VoteSeconds)
		}
	}
	return nil
}
