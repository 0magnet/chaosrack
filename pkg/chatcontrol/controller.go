package chatcontrol

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/twitchchat"
)

// Rack is what the controller moves: a page over the rack link, such as a
// *racklink.Client.
type Rack interface {
	Controls() ([]racktui.Control, error)
	Set(id, value string) error
}

// Captioner is a rack that shows captions, as caption_set does.
type Captioner interface {
	CaptionSet(c racklink.Caption) error
}

// How much the controller keeps for Feed.
const (
	keepChat     = 200
	keepCommands = 100
)

// captionSeconds is how long a change's caption shows.
const captionSeconds = 4

// Controller turns chat into moves of the whitelisted controls.
type Controller struct {
	cfg  Config
	rack Rack
	now  func() time.Time
	log  func(format string, args ...any)

	mu       sync.Mutex
	seq      int64
	chat     []Line
	commands []Command
	userLast map[string]time.Time
	changes  []time.Time // the changes made in the last minute
	votes    map[string]*vote
	last     *Command // the last command that moved a control
}

// Line is a chat line heard.
type Line struct {
	Seq  int64     `json:"seq"`
	Time time.Time `json:"time"`
	twitchchat.Chat
}

// Command is a command heard, and what came of it.
type Command struct {
	Seq     int64     `json:"seq"`
	Time    time.Time `json:"time"`
	User    string    `json:"user"`
	Control string    `json:"control"`
	Move    string    `json:"move"`
	Bits    int       `json:"bits,omitempty"`
	// Outcome is "set", "voted", or why it was refused.
	Outcome string `json:"outcome"`
	// Value is what the control was set to, for a set.
	Value string `json:"value,omitempty"`
	// Votes is how many commands a vote's set came from.
	Votes int `json:"votes,omitempty"`
}

// The outcomes of a command that was not refused.
const (
	OutcomeSet   = "set"
	OutcomeVoted = "voted"
)

// vote is one control's open vote.
type vote struct {
	ends   time.Time
	ballot []ballot
}

type ballot struct {
	target float64 // where the command asks the control to go
	weight float64
}

// New is a controller moving rack as cfg allows. log, if not nil, says
// what it does and what fails.
func New(cfg Config, rack Rack, log func(format string, args ...any)) (*Controller, error) {
	if err := cfg.check(); err != nil {
		return nil, err
	}
	if log == nil {
		log = func(string, ...any) {}
	}
	return &Controller{cfg: cfg, rack: rack, now: time.Now, log: log, userLast: map[string]time.Time{}, votes: map[string]*vote{}}, nil
}

// Run closes the votes as their windows end, until ctx ends.
func (c *Controller) Run(ctx context.Context) error {
	t := time.NewTicker(250 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			c.votesClose()
		}
	}
}

// Hear takes one chat line: kept for Feed, and carried out if it is a
// command.
func (c *Controller) Hear(ch twitchchat.Chat) {
	c.mu.Lock()
	now := c.now()
	c.seq++
	c.chat = append(c.chat, Line{Seq: c.seq, Time: now, Chat: ch})
	if len(c.chat) > keepChat {
		c.chat = c.chat[len(c.chat)-keepChat:]
	}
	text := ch.Text
	if ch.Bits > 0 {
		text = cheermotesCut(text)
	}
	k, move, ok := c.commandParse(text)
	if !ok {
		c.mu.Unlock()
		return
	}
	c.seq++
	cmd := Command{Seq: c.seq, Time: now, User: ch.Name, Control: k.Name, Move: move, Bits: ch.Bits}
	if cmd.User == "" {
		cmd.User = ch.User
	}
	c.mu.Unlock()

	cmd.Outcome, cmd.Value, cmd.Votes = c.carry(k, ch, move, now)
	c.commandKeep(cmd)
	if cmd.Outcome == OutcomeSet {
		c.announce(cmd)
	}
}

// cheermote is a cheer's word, such as Cheer100, which Twitch puts in the
// text of a message that cheers Bits, anywhere in it.
var cheermote = regexp.MustCompile(`^[A-Za-z]+[0-9]+$`)

// cheermotesCut is text without its cheermotes.
func cheermotesCut(text string) string {
	f := strings.Fields(text)
	kept := f[:0]
	for _, w := range f {
		if !cheermote.MatchString(w) {
			kept = append(kept, w)
		}
	}
	return strings.Join(kept, " ")
}

// commandParse finds the control and the move in text, which is a command
// when it starts with the prefix and a whitelisted control's name.
func (c *Controller) commandParse(text string) (Control, string, bool) {
	text, ok := strings.CutPrefix(strings.TrimSpace(text), c.cfg.Prefix)
	if !ok {
		return Control{}, "", false
	}
	f := strings.Fields(strings.ToLower(text))
	if len(f) == 0 {
		return Control{}, "", false
	}
	for _, k := range c.cfg.Controls {
		if k.Name == f[0] {
			move := ""
			if len(f) > 1 {
				move = f[1]
			}
			return k, move, true
		}
	}
	return Control{}, "", false
}

// carry carries out one command, and says what came of it.
func (c *Controller) carry(k Control, ch twitchchat.Chat, move string, now time.Time) (outcome, value string, votes int) {
	steps := 1.0
	if ch.Bits > 0 && c.cfg.BitsPerStep > 0 {
		steps += math.Min(float64(ch.Bits/c.cfg.BitsPerStep), float64(c.cfg.BitsStepsMost-1))
	}
	var delta, target float64
	absolute := false
	switch move {
	case "up", "+", "more":
		delta = steps * k.Step
	case "down", "-", "less":
		delta = -steps * k.Step
	default:
		v, err := strconv.ParseFloat(move, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return "refused: say up, down or a number", "", 0
		}
		target, absolute = v, true
	}

	c.mu.Lock()
	// A cheer is not held back by the viewer's own limit: it was paid for.
	if last, ok := c.userLast[ch.User]; ok && ch.Bits == 0 && now.Sub(last) < seconds(c.cfg.UserSeconds) {
		c.mu.Unlock()
		return fmt.Sprintf("refused: one command each %gs per viewer", c.cfg.UserSeconds), "", 0
	}
	c.userLast[ch.User] = now
	c.mu.Unlock()

	// Read after the viewer's limit, so a flood of commands does not turn
	// into a flood of reads of the rack.
	cur, err := c.valueRead(k)
	if err != nil {
		return "refused: " + err.Error(), "", 0
	}
	if k.VoteSeconds > 0 {
		if !absolute {
			target = cur + delta
		}
		c.mu.Lock()
		v := c.votes[k.Name]
		if v == nil {
			v = &vote{ends: now.Add(seconds(k.VoteSeconds))}
			c.votes[k.Name] = v
		}
		v.ballot = append(v.ballot, ballot{target: k.clamp(target), weight: steps})
		c.mu.Unlock()
		return OutcomeVoted, "", 0
	}
	c.mu.Lock()
	taken := c.globalTake(now)
	c.mu.Unlock()
	if !taken {
		return fmt.Sprintf("refused: chat already made %d changes this minute", c.cfg.GlobalPerMinute), "", 0
	}
	if absolute {
		// Toward the number, as far as the bits allow.
		reach := steps * k.Step
		target = cur + math.Max(-reach, math.Min(reach, target-cur))
	} else {
		target = cur + delta
	}
	value, err = c.set(k, target)
	if err != nil {
		return "refused: " + err.Error(), "", 0
	}
	return OutcomeSet, value, 1
}

// globalTake counts a change against the minute's limit, or reports false
// when the limit is reached. c.mu is held.
func (c *Controller) globalTake(now time.Time) bool {
	cut := 0
	for cut < len(c.changes) && now.Sub(c.changes[cut]) >= time.Minute {
		cut++
	}
	c.changes = c.changes[cut:]
	if len(c.changes) >= c.cfg.GlobalPerMinute {
		return false
	}
	c.changes = append(c.changes, now)
	return true
}

// votesClose moves each control whose vote has ended.
func (c *Controller) votesClose() {
	now := c.now()
	c.mu.Lock()
	type closed struct {
		k Control
		v *vote
	}
	var due []closed
	for _, k := range c.cfg.Controls {
		if v := c.votes[k.Name]; v != nil && !now.Before(v.ends) {
			delete(c.votes, k.Name)
			if len(v.ballot) > 0 {
				due = append(due, closed{k, v})
			}
		}
	}
	c.mu.Unlock()
	for _, d := range due {
		target := d.v.result(d.k)
		c.mu.Lock()
		c.seq++
		cmd := Command{Seq: c.seq, Time: now, User: "chat vote", Control: d.k.Name, Move: strconv.FormatFloat(target, 'g', 6, 64), Votes: len(d.v.ballot)}
		ok := c.globalTake(now)
		c.mu.Unlock()
		if !ok {
			cmd.Outcome = fmt.Sprintf("refused: chat already made %d changes this minute", c.cfg.GlobalPerMinute)
		} else if value, err := c.set(d.k, target); err != nil {
			cmd.Outcome = "refused: " + err.Error()
		} else {
			cmd.Outcome, cmd.Value = OutcomeSet, value
		}
		c.commandKeep(cmd)
		if cmd.Outcome == OutcomeSet {
			c.announce(cmd)
		}
	}
}

// commandKeep keeps cmd for Feed.
func (c *Controller) commandKeep(cmd Command) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.commands = append(c.commands, cmd)
	if len(c.commands) > keepCommands {
		c.commands = c.commands[len(c.commands)-keepCommands:]
	}
}

// result is where the vote moves k: the weighted mean of the ballots, or
// the place with the most weight behind it, the earliest on a tie.
func (v *vote) result(k Control) float64 {
	if k.Vote == voteMajority {
		weight := map[float64]float64{}
		best, bestW := 0.0, -1.0
		for _, b := range v.ballot {
			t := k.snap(b.target)
			weight[t] += b.weight
		}
		for _, b := range v.ballot {
			t := k.snap(b.target)
			if weight[t] > bestW {
				best, bestW = t, weight[t]
			}
		}
		return best
	}
	var sum, w float64
	for _, b := range v.ballot {
		sum += b.target * b.weight
		w += b.weight
	}
	return sum / w
}

// clamp keeps v inside k's range.
func (k Control) clamp(v float64) float64 { return math.Max(k.Min, math.Min(k.Max, v)) }

// snap puts v on k's steps from its min, inside its range.
func (k Control) snap(v float64) float64 {
	return k.clamp(k.Min + math.Round((k.clamp(v)-k.Min)/k.Step)*k.Step)
}

// valueRead is k's control's value now, which must be a number.
func (c *Controller) valueRead(k Control) (float64, error) {
	ctl, err := c.control(k)
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseFloat(ctl.Value, 64)
	if err != nil {
		return 0, fmt.Errorf("%s reads %q, not a number", k.ID, ctl.Value)
	}
	return v, nil
}

func (c *Controller) control(k Control) (racktui.Control, error) {
	cs, err := c.rack.Controls()
	if err != nil {
		return racktui.Control{}, fmt.Errorf("the rack did not answer: %w", err)
	}
	for _, ctl := range cs {
		if ctl.ID == k.ID {
			if ctl.IsSelect || ctl.IsSwitch || ctl.IsText {
				return racktui.Control{}, fmt.Errorf("%s is not a dial", k.ID)
			}
			return ctl, nil
		}
	}
	return racktui.Control{}, fmt.Errorf("the rack has no control %s", k.ID)
}

// set moves k's control to target, snapped to k's steps and kept inside
// both k's range and the control's own.
func (c *Controller) set(k Control, target float64) (string, error) {
	ctl, err := c.control(k)
	if err != nil {
		return "", err
	}
	v := k.snap(target)
	if ctl.Min < ctl.Max {
		v = math.Max(ctl.Min, math.Min(ctl.Max, v))
	}
	value := strconv.FormatFloat(v, 'f', -1, 64)
	if err := c.rack.Set(k.ID, value); err != nil {
		return "", err
	}
	return value, nil
}

// announce shows cmd over the picture, when the config asks.
func (c *Controller) announce(cmd Command) {
	c.mu.Lock()
	c.last = &cmd
	c.mu.Unlock()
	c.log("chat: %s set %s to %s", cmd.User, cmd.Control, cmd.Value)
	if !c.cfg.Caption {
		return
	}
	captioner, ok := c.rack.(Captioner)
	if !ok {
		return
	}
	text := fmt.Sprintf("%s: %s → %s", cmd.User, cmd.Control, cmd.Value)
	if cmd.Votes > 1 {
		text = fmt.Sprintf("chat vote (%d): %s → %s", cmd.Votes, cmd.Control, cmd.Value)
	}
	if err := captioner.CaptionSet(racklink.Caption{Text: text, Seconds: captionSeconds, Position: c.cfg.CaptionPosition, Size: 1}); err != nil {
		c.log("chat: caption: %v", err)
	}
}

func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// Feed is what chat has said and done, for a performer to react to.
type Feed struct {
	Chat     []Line     `json:"chat"`
	Commands []Command  `json:"commands"`
	Votes    []VoteOpen `json:"votes,omitempty"`
	Last     *Command   `json:"last,omitempty"`
	Controls []Control  `json:"controls"`
	// Seq is the newest line's or command's number, for the next Feed's
	// since.
	Seq int64 `json:"seq"`
}

// VoteOpen is a vote still collecting.
type VoteOpen struct {
	Control string  `json:"control"`
	EndsIn  float64 `json:"ends_in_seconds"`
	Ballots int     `json:"ballots"`
	// Leading is where the vote would move the control if it ended now.
	Leading float64 `json:"leading"`
}

// Feed is the chat lines and commands after since, the newest limit of
// each, the open votes and the whitelist.
func (c *Controller) Feed(since int64, limit int) Feed {
	c.mu.Lock()
	defer c.mu.Unlock()
	f := Feed{Seq: c.seq, Controls: c.cfg.Controls, Last: c.last}
	for _, l := range c.chat {
		if l.Seq > since {
			f.Chat = append(f.Chat, l)
		}
	}
	for _, cmd := range c.commands {
		if cmd.Seq > since {
			f.Commands = append(f.Commands, cmd)
		}
	}
	if limit > 0 {
		f.Chat = f.Chat[max(0, len(f.Chat)-limit):]
		f.Commands = f.Commands[max(0, len(f.Commands)-limit):]
	}
	now := c.now()
	for _, k := range c.cfg.Controls {
		if v := c.votes[k.Name]; v != nil && len(v.ballot) > 0 {
			f.Votes = append(f.Votes, VoteOpen{Control: k.Name, EndsIn: v.ends.Sub(now).Seconds(), Ballots: len(v.ballot), Leading: k.snap(v.result(k))})
		}
	}
	return f
}

// ErrNoChat is the answer where no chat is being read.
var ErrNoChat = errors.New("no chat is being read: start chaosrack stream with --twitch-chat CHANNEL")
