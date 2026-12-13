// Package tabshell runs websh in a glterm tab that has no pty
// (glterm.StartStream), as in a browser, where there are none. It does what
// a pty's line discipline would: it echoes what is typed to a command
// reading lines, ends the command on Ctrl+C, and hands a full-screen one the
// keys as they come.
package tabshell

import (
	"context"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/0magnet/afero"
	"github.com/0magnet/websh/shell"
	"mvdan.cc/sh/v3/interp"

	"github.com/0magnet/progterm/glterm"
)

// Options configure Run. The zero value is usable.
type Options struct {
	// Host is the name in the prompt. Empty means "websh".
	Host string
	// Greeting is written once, before the first prompt.
	Greeting string
	// Env holds extra "NAME=value" variables.
	Env []string
	// FS is the filesystem the shell runs over. Nil is a fresh one in memory,
	// seeded as websh seeds its own.
	FS afero.Fs
	// Exec is the embedder's own commands, run in this process; see
	// shell.Shell.Exec. Its context carries the shell (shell.FromContext).
	Exec func(ctx context.Context, args []string) (code int, handled bool)
	// Run is a command line run first, shown at the first prompt as if typed,
	// as websh's console.Options.Run is.
	Run string
}

// Run is websh in the tab t until the shell exits or the tab is closed (a
// signal on sig, or the end of t's input), and returns its exit status.
func Run(t *glterm.TabStream, sig <-chan os.Signal, opt Options) int {
	fsys := opt.FS
	if fsys == nil {
		fsys = afero.NewMemMapFs()
		if err := shell.Seed(fsys); err != nil {
			t.WriteString("websh: seeding the filesystem: " + err.Error() + "\r\n") //nolint:errcheck,gosec // the tab shows it or nothing can
			return 1
		}
	}
	c := &console{t: t, host: opt.Host, lines: make(chan string, 8), in: stdinQueueNew()}
	if c.host == "" {
		c.host = "websh"
	}
	out := &tabWriter{c: c}
	sh, err := shell.New(fsys, c.in, out, out, opt.Env...)
	if err != nil {
		t.WriteString("websh: " + err.Error() + "\r\n") //nolint:errcheck,gosec // as above
		return 1
	}
	c.sh = sh
	if err := sh.PopulateBin(); err != nil {
		c.write("websh: /bin: " + err.Error() + "\r\n")
	}
	sh.Exec = opt.Exec
	sh.Size = t.Size
	sh.IsTerminal = func(w io.Writer) bool { return w == io.Writer(out) }
	sh.RawMode = c.rawSet
	sh.WakeStdin = func() { c.in.push(stdinItem{wake: true}) }
	c.ed = &shell.LineEditor{
		Echo:      c.write,
		Prompt:    func() string { return c.shown },
		Cols:      func() int { cols, _ := t.Size(); return cols },
		Submit:    func(l string) { c.running = true; c.lines <- l },
		Interrupt: func() { c.sh.CancelPending(); c.promptWrite() },
		EOF:       func() { c.write("\r\n"); c.promptWrite() },
		ClearScreen: func() {
			c.write("\x1b[2J\x1b[H")
			c.promptWrite()
			c.ed.Redisplay()
		},
		Complete: sh.Complete,
	}
	if err := sh.UseHistory(c.ed.History, c.ed.ClearHistory); err != nil {
		c.write("history unavailable: " + err.Error() + "\r\n")
	}
	if opt.Greeting != "" {
		c.write(strings.ReplaceAll(opt.Greeting, "\n", "\r\n"))
	}

	ended := make(chan struct{})
	go c.inputRead(ended)
	defer c.in.close()
	defer sh.StopJobs()

	c.rcSource()
	if opt.Run != "" {
		c.write(opt.Run + "\r\n")
		c.mu.Lock()
		c.running = true
		c.mu.Unlock()
		c.lines <- opt.Run
	}
	for {
		select {
		case <-ended:
			return 0
		case <-sig:
			c.interrupt()
			return 0
		case line := <-c.lines:
			code, exited := c.lineRun(line)
			if exited {
				return code
			}
		}
	}
}

// console is a websh session on a TabStream.
type console struct {
	t     *glterm.TabStream
	host  string
	sh    *shell.Shell
	ed    *shell.LineEditor
	in    *stdinQueue
	lines chan string

	// mu guards what follows, and the editor, between the goroutine that
	// reads the tab and the one that runs commands.
	mu      sync.Mutex
	shown   string // the prompt promptWrite drew last, which the editor draws again
	running bool
	raw     bool
	cooked  []rune // a line typed to a running command, held until Enter
	cancel  context.CancelFunc
}

func (c *console) write(s string) { c.t.WriteString(s) } //nolint:errcheck,gosec // a closed tab has nobody to tell

func (c *console) osc133(mark string) { c.write("\x1b]133;" + mark + "\x1b\\") }

// prompt is the prompt, colors and all.
func (c *console) prompt() string {
	if c.sh.Pending() {
		return "\x1b[1;33m>\x1b[0m "
	}
	if p, ok := c.sh.PS1(); ok {
		return p
	}
	dir := c.sh.Dir()
	if strings.HasPrefix(dir, "/home/user") {
		dir = "~" + dir[len("/home/user"):]
	}
	return "\x1b[1;32m" + c.host + "\x1b[0m:\x1b[1;34m" + dir + "\x1b[0m$ "
}

// promptWrite draws the prompt between the marks a terminal finds prompts
// and commands by (OSC 133).
func (c *console) promptWrite() {
	c.osc133("A")
	c.shown = c.prompt()
	c.write(shell.PromptText(c.shown))
	c.osc133("B")
}

// rcSource runs ~/.webshrc as a line runs, then draws the first prompt.
func (c *console) rcSource() {
	ctx, cancel := context.WithCancel(context.Background())
	c.mu.Lock()
	c.running, c.cancel = true, cancel
	c.mu.Unlock()
	err := c.sh.SourceRC(ctx)
	cancel()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.running, c.cancel = false, nil
	if err != nil && ctx.Err() == nil {
		c.write(c.host + ": " + shell.RCFile + ": " + strings.ReplaceAll(err.Error(), "\n", "\r\n") + "\r\n")
	}
	c.promptWrite()
}

// lineRun runs a submitted line, and reports the shell's status when the
// line exited it.
func (c *console) lineRun(line string) (code int, exited bool) {
	ctx, cancel := context.WithCancel(context.Background())
	c.mu.Lock()
	if !c.sh.Pending() {
		c.ed.AddHistory(line)
	}
	c.in.next()
	c.cooked = c.cooked[:0]
	c.running, c.cancel = true, cancel
	c.mu.Unlock()

	c.osc133("C")
	_, err := c.sh.Run(ctx, line)
	interrupted := ctx.Err() != nil
	cancel()
	code = exitCode(err)
	c.osc133("D;" + strconv.Itoa(code))

	c.mu.Lock()
	defer c.mu.Unlock()
	c.running, c.cancel, c.raw = false, nil, false
	if err != nil && !c.sh.Exited() {
		if msg := err.Error(); !strings.HasPrefix(msg, "exit status") && !errors.Is(err, context.Canceled) {
			c.write(c.host + ": " + strings.ReplaceAll(msg, "\n", "\r\n") + "\r\n")
		}
	}
	if c.sh.Exited() && !interrupted {
		return code, true
	}
	if !c.sh.Pending() {
		c.sh.ReportJobs(context.Background())
	}
	c.promptWrite()
	return 0, false
}

// rawSet is shell.Shell.RawMode: a full-screen program takes the keys as
// they come, and what was typed toward a line is its own.
func (c *console) rawSet(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if on && !c.raw && len(c.cooked) > 0 {
		c.in.push(stdinItem{b: []byte(string(c.cooked))})
		c.cooked = c.cooked[:0]
	}
	c.raw = on
}

// interrupt ends the running line, and a read it waits in.
func (c *console) interrupt() {
	c.mu.Lock()
	cancel := c.cancel
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	c.in.push(stdinItem{interrupt: true})
}

// inputRead reads what is typed in the tab until it is closed, and then
// closes ended.
func (c *console) inputRead(ended chan<- struct{}) {
	defer close(ended)
	var buf [4096]byte
	var tail []byte // the start of a character the next read ends
	for {
		n, err := c.t.Read(buf[:])
		if n > 0 {
			b := append(tail, buf[:n]...)
			tail = nil
			if cut := partialRune(b); cut > 0 {
				tail = append([]byte(nil), b[len(b)-cut:]...)
				b = b[:len(b)-cut]
			}
			c.typed(string(b))
		}
		if err != nil {
			return
		}
	}
}

// typed is what was typed: for the line editor at the prompt, for a
// full-screen program as it comes, and otherwise a line for the command,
// with Ctrl+C ending it.
func (c *console) typed(data string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case !c.running:
		c.ed.Input(data)
	case c.raw:
		c.in.push(stdinItem{b: []byte(data)})
	case strings.ContainsAny(data, "\x03\x1c"):
		c.write("^C\r\n")
		c.cooked = c.cooked[:0]
		if c.cancel != nil {
			c.cancel()
		}
		c.in.push(stdinItem{interrupt: true})
	default:
		c.cookedInput(data)
	}
}

// cookedInput is a terminal's line discipline in cooked mode: what is typed
// is echoed and held until Enter, Backspace, Ctrl+U and Ctrl+W edit it, and
// Ctrl+D at the start of a line ends the input.
func (c *console) cookedInput(data string) {
	var echo strings.Builder
	for _, r := range data {
		switch r {
		case '\r', '\n':
			echo.WriteString("\r\n")
			c.in.push(stdinItem{b: []byte(string(c.cooked) + "\n")})
			c.cooked = c.cooked[:0]
		case 0x7f, '\b':
			if n := len(c.cooked); n > 0 {
				c.cooked = c.cooked[:n-1]
				echo.WriteString("\b \b")
			}
		case 0x15:
			echo.WriteString(strings.Repeat("\b \b", len(c.cooked)))
			c.cooked = c.cooked[:0]
		case 0x17:
			n := len(c.cooked)
			for n > 0 && c.cooked[n-1] == ' ' {
				n--
			}
			for n > 0 && c.cooked[n-1] != ' ' {
				n--
			}
			echo.WriteString(strings.Repeat("\b \b", len(c.cooked)-n))
			c.cooked = c.cooked[:n]
		case 0x04:
			if len(c.cooked) == 0 {
				c.in.push(stdinItem{interrupt: true})
			} else {
				c.in.push(stdinItem{b: []byte(string(c.cooked))})
				c.cooked = c.cooked[:0]
			}
		default:
			c.cooked = append(c.cooked, r)
			if r < ' ' {
				echo.WriteString("^" + string(r+'@'))
			} else {
				echo.WriteRune(r)
			}
		}
	}
	c.write(echo.String())
}

// tabWriter is the shell's stdout and stderr in the tab: a line feed is a
// new line, as a cooked terminal's output processing makes it.
type tabWriter struct {
	c    *console
	mu   sync.Mutex
	tail []byte // the start of a character the next write ends
}

func (w *tabWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	b := append(w.tail, p...)
	w.tail = nil
	if cut := partialRune(b); cut > 0 {
		w.tail = append([]byte(nil), b[len(b)-cut:]...)
		b = b[:len(b)-cut]
	}
	if len(b) > 0 {
		w.c.write(strings.ReplaceAll(string(b), "\n", "\r\n"))
	}
	return len(p), nil
}

// exitCode is a line's exit status from what Run returned.
func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var es interp.ExitStatus
	if errors.As(err, &es) {
		return int(es)
	}
	return 1
}

// partialRune is how many bytes at the end of b begin a UTF-8 character that
// is not all there yet.
func partialRune(b []byte) int {
	for i := 1; i <= utf8.UTFMax-1 && i <= len(b); i++ {
		if utf8.RuneStart(b[len(b)-i]) {
			if utf8.FullRune(b[len(b)-i:]) {
				return 0
			}
			return i
		}
	}
	return 0
}
