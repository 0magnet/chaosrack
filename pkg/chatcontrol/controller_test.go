package chatcontrol

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/twitchchat"
)

// fakeRack holds a dial rho from 0 to 50 and a switch, and records sets
// and captions.
type fakeRack struct {
	mu       sync.Mutex
	values   map[string]string
	sets     []string
	captions []string
}

func newFakeRack() *fakeRack {
	return &fakeRack{values: map[string]string{"rho": "20", "power": "1"}}
}

func (f *fakeRack) Controls() ([]racktui.Control, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return []racktui.Control{
		{ControlInfo: controlspec.ControlInfo{ID: "rho", Min: 0, Max: 50, Step: 0.1}, Value: f.values["rho"]},
		{ControlInfo: controlspec.ControlInfo{ID: "power", IsSwitch: true}, Value: f.values["power"]},
	}, nil
}

func (f *fakeRack) Set(id, value string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.values[id] = value
	f.sets = append(f.sets, id+"="+value)
	return nil
}

func (f *fakeRack) CaptionSet(c racklink.Caption) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.captions = append(f.captions, c.Text)
	return nil
}

func (f *fakeRack) rho(t *testing.T) float64 {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	v, err := strconv.ParseFloat(f.values["rho"], 64)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// clock is a time the test moves by hand.
type clock struct{ t time.Time }

func (c *clock) now() time.Time       { return c.t }
func (c *clock) step(d time.Duration) { c.t = c.t.Add(d) }
func chat(user, text string) twitchchat.Chat {
	return twitchchat.Chat{User: user, Name: user, Text: text}
}

func controllerNew(t *testing.T, cfg Config) (*Controller, *fakeRack, *clock) {
	t.Helper()
	r := newFakeRack()
	c, err := New(cfg, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	clk := &clock{t: time.Unix(1000, 0)}
	c.now = clk.now
	return c, r, clk
}

func rhoConfig() Config {
	return Config{Controls: []Control{{Name: "rho", ID: "rho", Min: 14, Max: 30, Step: 0.5}}, Caption: true}
}

func TestUpAndDownMoveOneStepAndCaption(t *testing.T) {
	c, r, clk := controllerNew(t, rhoConfig())
	c.Hear(chat("ann", "!rho up"))
	if v := r.rho(t); v != 20.5 {
		t.Fatalf("rho %g after up, want 20.5", v)
	}
	clk.step(10 * time.Second)
	c.Hear(chat("ann", "!RHO down"))
	if v := r.rho(t); v != 20 {
		t.Fatalf("rho %g after down, want 20", v)
	}
	if len(r.captions) != 2 || !strings.Contains(r.captions[0], "ann: rho → 20.5") {
		t.Errorf("captions %q", r.captions)
	}
	f := c.Feed(0, 0)
	if len(f.Chat) != 2 || len(f.Commands) != 2 || f.Last == nil || f.Last.Value != "20" {
		t.Errorf("feed %+v", f)
	}
}

func TestANumberMovesOneStepTowardItAndBitsFurther(t *testing.T) {
	c, r, clk := controllerNew(t, rhoConfig())
	c.Hear(chat("ann", "!rho 29"))
	if v := r.rho(t); v != 20.5 {
		t.Fatalf("rho %g, want one step toward 29", v)
	}
	clk.step(10 * time.Second)
	// Twitch puts the cheer's word in the text, here before the command.
	cheer := chat("bob", "Cheer200 !rho up cheer100")
	cheer.Bits = 300
	c.Hear(cheer)
	if v := r.rho(t); v != 22.5 {
		t.Fatalf("rho %g after 300 bits, want 4 steps up to 22.5", v)
	}
	clk.step(10 * time.Second)
	big := chat("cat", "!rho up")
	big.Bits = 100000
	c.Hear(big)
	if v := r.rho(t); v != 27.5 {
		t.Fatalf("rho %g after a huge cheer, want bits_steps_most (10) steps to 27.5", v)
	}
	clk.step(10 * time.Second)
	c.Hear(big)
	if v := r.rho(t); v != 30 {
		t.Fatalf("rho %g, want held at max 30", v)
	}
}

func TestRateLimits(t *testing.T) {
	cfg := rhoConfig()
	cfg.GlobalPerMinute = 3
	c, r, clk := controllerNew(t, cfg)
	c.Hear(chat("ann", "!rho up"))
	c.Hear(chat("ann", "!rho up"))
	if len(r.sets) != 1 {
		t.Fatalf("ann's second command at once was taken: %v", r.sets)
	}
	// A cheer is not held to the viewer's limit.
	cheer := chat("ann", "!rho up")
	cheer.Bits = 1
	c.Hear(cheer)
	c.Hear(chat("bob", "!rho up"))
	c.Hear(chat("cat", "!rho up"))
	if len(r.sets) != 3 {
		t.Fatalf("sets %v, want the global limit of 3", r.sets)
	}
	f := c.Feed(0, 0)
	last := f.Commands[len(f.Commands)-1]
	if !strings.Contains(last.Outcome, "changes this minute") {
		t.Errorf("last outcome %q", last.Outcome)
	}
	clk.step(61 * time.Second)
	c.Hear(chat("dan", "!rho up"))
	if len(r.sets) != 4 {
		t.Errorf("a new minute took no command: %v", r.sets)
	}
}

func TestNothingOutsideTheWhitelistIsSet(t *testing.T) {
	cfg := rhoConfig()
	cfg.Controls = append(cfg.Controls, Control{Name: "power", ID: "power", Min: 0, Max: 1, Step: 1})
	c, r, _ := controllerNew(t, cfg)
	for _, text := range []string{"!power 0", "!lorenz-rho 3", "!set rho 3", "rho up", "!rho NaN", "!rho Inf", "!rho banana", "!"} {
		c.Hear(chat("u"+text, text))
	}
	if len(r.sets) != 0 {
		t.Errorf("chat set %v", r.sets)
	}
	for _, cmd := range c.Feed(0, 0).Commands {
		if !strings.HasPrefix(cmd.Outcome, "refused") {
			t.Errorf("%+v was not refused", cmd)
		}
	}
}

func TestVoteAverageAndMajority(t *testing.T) {
	cfg := rhoConfig()
	cfg.Controls[0].VoteSeconds = 10
	c, r, clk := controllerNew(t, cfg)
	c.Hear(chat("a", "!rho 24"))
	c.Hear(chat("b", "!rho 26"))
	whale := chat("w", "!rho 14")
	whale.Bits = 100 // weighs 2
	c.Hear(whale)
	if len(r.sets) != 0 {
		t.Fatalf("a vote set before it ended: %v", r.sets)
	}
	if f := c.Feed(0, 0); len(f.Votes) != 1 || f.Votes[0].Ballots != 3 {
		t.Fatalf("votes %+v", f.Votes)
	}
	clk.step(11 * time.Second)
	c.votesClose()
	// (24 + 26 + 2*14) / 4 = 19.5
	if v := r.rho(t); v != 19.5 {
		t.Fatalf("rho %g after the average vote, want 19.5", v)
	}
	if !strings.Contains(r.captions[0], "chat vote (3)") {
		t.Errorf("caption %q", r.captions)
	}

	cfg.Controls[0].Vote = voteMajority
	c, r, clk = controllerNew(t, cfg)
	c.Hear(chat("a", "!rho 25"))
	c.Hear(chat("b", "!rho 25.1")) // snaps to 25
	c.Hear(chat("c", "!rho up"))   // 20.5
	clk.step(11 * time.Second)
	c.votesClose()
	if v := r.rho(t); v != 25 {
		t.Fatalf("rho %g after the majority vote, want 25", v)
	}
}

func TestConfigReadChecks(t *testing.T) {
	dir := t.TempDir()
	write := func(s string) string {
		p := filepath.Join(dir, "c.json")
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	c, err := ConfigRead(write(`{"controls":[{"name":"Rho","id":"lorenz-rho","min":14,"max":30,"step":0.5,"vote_seconds":15}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if c.Prefix != "!" || c.Controls[0].Name != "rho" || c.Controls[0].Vote != voteAverage || c.GlobalPerMinute != 30 {
		t.Errorf("defaults %+v", c)
	}
	for _, bad := range []string{
		`{"controls":[]}`,
		`{"controls":[{"name":"rho","id":"x","min":1,"max":1,"step":1}]}`,
		`{"controls":[{"name":"rho","id":"x","min":0,"max":1,"step":0}]}`,
		`{"controls":[{"name":"two words","id":"x","min":0,"max":1,"step":1}]}`,
		`{"controls":[{"name":"rho","id":"x","min":0,"max":1,"step":1,"vote":"loudest"}]}`,
		`{"controls":[{"name":"rho","id":"x","min":0,"max":1,"step":1}],"typo":1}`,
	} {
		if _, err := ConfigRead(write(bad)); err == nil {
			t.Errorf("%s was taken", bad)
		}
	}
}
