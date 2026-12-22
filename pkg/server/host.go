//go:build !js

package server

import (
	"encoding/json"
	"fmt"
	htmpl "html/template"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/0magnet/desk/panes/hostagent"
	"github.com/0magnet/desk/panes/hostproto"
	"github.com/gin-gonic/gin"
)

// Reaching the machine from chaosrack.
//
// The same agent desk-serve mounts, mounted here, so the desk inside chaosrack
// can have a real shell and real files rather than only websh's in-memory
// ones. It is one import and a route: the agent is an http.Handler and knows
// nothing about who is serving it, which is why it could move here without
// being changed.
//
// The DEFAULTS are the ones desk-serve uses, for the same reasons and with the
// same honesty about what they are worth:
//
//   - nothing is served unless --shell or --fs is passed;
//   - either flag with a non-loopback listener is refused outright rather than
//     warned about, because "a shell, reachable from the network, because a
//     flag defaulted" is not a sentence this should be able to produce;
//   - the Origin must match a page this listener served, and ordinary requests
//     are checked with Sec-Fetch-Site as well, because a browser does not send
//     Origin on a same-origin GET;
//   - a token from crypto/rand, per run, never written to disk.
//
// The Origin check is the load-bearing one. The token is honestly weaker: a
// browser sets Origin itself and script cannot forge it, whereas a local
// process running as you can read the token out of the served page — and such
// a process already has your shell without asking this one.

var (
	hostShell  bool
	hostShcmd  string
	hostFS     bool
	hostFSRoot string

	// hostToken is generated once, when the agent is mounted, and handed to
	// the page through the template. Empty means no agent, which is what a
	// static host and every default run produce.
	hostToken string
	hostHasFS bool
	hostAuth  bool

	// hostReconnect turns on named host shells that outlive the window they
	// were opened in — open one in the desk as "host NAME". hostSessions is
	// the registry holding them, nil when the flag is off, which is what the
	// agent checks: without it every shell belongs to its socket and dies
	// with it, exactly as before.
	hostReconnect     bool
	hostReconnectIdle time.Duration
	hostSessions      *hostagent.Registry
)

func init() {
	runCmd.Flags().BoolVar(&hostShell, "shell", false, "let the page run a real shell on this machine")
	runCmd.Flags().StringVar(&hostShcmd, "shell-cmd", "", "what --shell starts (default $SHELL, then /bin/sh)")
	runCmd.Flags().BoolVar(&hostFS, "fs", false, "let the page read and write this machine's files")
	runCmd.Flags().StringVar(&hostFSRoot, "fs-root", "", "confine --fs to this subtree (default: the whole filesystem)")
	runCmd.Flags().BoolVar(&hostAuth, "auth", false, "print the token instead of putting it in the page, and ask for it (for shared machines)")
	runCmd.Flags().BoolVar(&hostReconnect, "reconnect", false, "let a named host shell outlive its window (open it in the desk as: host NAME)")
	runCmd.Flags().DurationVar(&hostReconnectIdle, "reconnect-idle", 0, "reap a detached shell after this long (default 1h; negative never)")
}

// hostWanted reports whether either half of the agent was asked for.
func hostWanted() bool { return hostShell || hostFS }

// listenAddress is what the server binds: --bind, or this machine only.
//
// Loopback by default, whatever is switched on. The capture, the rack link
// and the routing switch answer whoever can reach them, and a default that
// put them on every interface put them on the LAN without anyone asking.
// Serving the rack to other machines is still one flag away, --bind 0.0.0.0
// (or --bind :PORT); --shell and --fs then refuse it (mountHostAgent).
func listenAddress() string {
	if bindAddr != "" {
		if _, _, err := net.SplitHostPort(bindAddr); err == nil {
			return bindAddr // already host:port
		}
		return net.JoinHostPort(bindAddr, strconv.Itoa(webPort))
	}
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(webPort))
}

// pagePort is the port the page is served on: --bind's own where it names
// one, --port otherwise.
func pagePort() int {
	if _, p, err := net.SplitHostPort(bindAddr); err == nil {
		if n, err := net.LookupPort("tcp", p); err == nil {
			return n
		}
	}
	return webPort
}

// listenHost is listenAddress's host, "" for every interface: where the
// server's other sockets (WebTransport's UDP) bind, so they are no more
// reachable than the page that offers them.
func listenHost() string {
	h, _, err := net.SplitHostPort(listenAddress())
	if err != nil {
		return ""
	}
	return h
}

// mountHostAgent adds the agent's routes to the router, and returns without
// doing anything if it was not asked for.
//
// gin is handed the agent with WrapH: the agent is a plain http.Handler, and
// the fewer frameworks that know about it the better. Its own guards run
// before anything it serves.
func mountHostAgent(r *gin.Engine, ln net.Listener) {
	if !hostWanted() {
		return
	}
	// Refusing rather than warning. The Origin check makes a non-loopback
	// listener less bad than it sounds, but this is not a decision to make by
	// omission.
	if a, ok := ln.Addr().(*net.TCPAddr); !ok || !a.IP.IsLoopback() {
		log.Fatalf("chaosrack: --shell/--fs need a loopback address; %s is reachable from elsewhere\n"+
			"           (drop --bind, or bind 127.0.0.1)", ln.Addr())
	}

	token, err := hostagent.NewToken()
	if err != nil {
		log.Fatalf("chaosrack: %v", err)
	}
	hostToken = token
	hostHasFS = hostFS
	if hostAuth {
		fmt.Printf("\nchaosrack: --auth is ON. The host shell will ask for this token:\n\n    %s\n\n", token)
	}

	cfg := hostagent.Config{
		Token:   token,
		Origins: servedOrigins(ln),
		Session: hostagent.SessionConfig{Shell: hostShcmd},
	}
	// Only with --shell: a registry without a shell to put in it is an unused
	// allocation, and the flag would read as if it did something.
	if hostReconnect && hostShell {
		cfg.Sessions = hostagent.NewRegistry(hostagent.RegistryConfig{
			IdleTimeout: hostReconnectIdle,
			Notify:      logSessionEvent,
		})
		hostSessions = cfg.Sessions
		reapSessionsOnSignal(hostSessions)
		printSessionsOnSignal(hostSessions)
	}
	if hostShell {
		r.GET(hostproto.Path, gin.WrapH(cfg.Handler()))
	}
	if hostFS {
		// One route per verb rather than a wildcard: gin's wildcards and the
		// agent's own mux would both want to own the path, and the agent is
		// the one that knows what its endpoints are.
		h := gin.WrapH(cfg.FSHandler(hostagent.FSConfig{Root: hostFSRoot}))
		for _, p := range []string{
			hostproto.FSStat, hostproto.FSList, hostproto.FSRead, hostproto.FSWrite,
			hostproto.FSMkdir, hostproto.FSRemove, hostproto.FSRename,
			hostproto.FSChmod, hostproto.FSChtimes, hostproto.FSTruncate,
		} {
			r.GET(p, h)
			r.POST(p, h)
		}
	}
	warnAboutHostAccess()
}

// servedOrigins is the set of Origin values a browser might send for a page
// this listener served.
//
// Both spellings, because they are different origins to the browser and only
// one of them is what the address bar ends up saying: the server may print
// 127.0.0.1 while the person types localhost, or the reverse, and a mismatch
// would refuse the connection for a reason that looks like a network fault.
func servedOrigins(ln net.Listener) []string {
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return []string{"http://" + ln.Addr().String()}
	}
	return []string{
		fmt.Sprintf("http://127.0.0.1:%d", addr.Port),
		fmt.Sprintf("http://localhost:%d", addr.Port),
		fmt.Sprintf("http://[::1]:%d", addr.Port),
	}
}

// hostConfigJS is what the page is told, as a JSON object for the template.
//
// Injected into the page rather than fetched, because a page that has to fetch
// its token can open a window before the answer arrives, and then the first
// shell of every session fails once.
//
// Only to a page asked for by one of this machine's names, as the audio feed
// is: the host agent also checks the Origin, but a page reached by a
// rebinding name should not hold the token at all.
func hostConfigJS(r *http.Request) htmpl.JS {
	if hostToken == "" || !trustedPageHost(r) {
		return ""
	}
	cfg := struct {
		Token string `json:"token,omitempty"`
		Auth  bool   `json:"auth,omitempty"`
		Path  string `json:"path,omitempty"`
		FS    bool   `json:"fs,omitempty"`
	}{Token: hostToken, FS: hostHasFS}
	if hostShell {
		cfg.Path = hostproto.Path
	}
	if hostAuth {
		// The page is told there IS a token to supply, and not what it is.
		// See desk's panes/hostauth: the injected token is only as private as
		// the page, and the Origin check does not stop a local process.
		cfg.Token, cfg.Auth = "", true
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		return ""
	}
	return htmpl.JS(b) //nolint:gosec // hex from crypto/rand and constants, marshaled by encoding/json
}

// hostPrint serializes the two things that write session lines to stdout. Only
// needed because PrintSessions emits a table as many writes, so an event line
// arriving mid-table would land inside a row.
var hostPrint sync.Mutex

// logSessionEvent reports a session appearing, detaching or ending.
//
// Unconditional under --reconnect rather than behind its own flag: it is one
// line per window opened or closed on an otherwise silent stdout, and the main
// effect of a suppression flag would be that somebody turns it on and stops
// seeing the shells they left running.
func logSessionEvent(ev hostagent.SessionEvent, s hostagent.SessionInfo) {
	hostPrint.Lock()
	defer hostPrint.Unlock()
	hostagent.PrintEvent(os.Stdout, "chaosrack: ", ev, s)
}

// reapSessionsOnSignal kills every detached shell when the server is stopped.
//
// WITHOUT THIS, "stop the server to revoke access" is a half-truth for
// --reconnect, and that sentence is what the feature's safety rests on.
// Exiting closes the pty masters, which sends SIGHUP to each shell — and a
// shell that trapped HUP ignores it, gets reparented to init, and carries on
// running as you with nothing left that knows it exists. Closing the registry
// can only do its job while there is still a process around to do it.
//
// Only for the reconnect path: without a registry every shell has a socket and
// dies when the process holding it does, and a handler would only change how
// Ctrl-C looks.
func reapSessionsOnSignal(reg *hostagent.Registry) {
	if reg == nil {
		return
	}
	onShutdown(reg.Close)
}

// warnAboutHostAccess says what was just turned on, loudly and every time,
// because the whole risk of this is someone leaving it running after they
// stopped thinking about it.
func warnAboutHostAccess() {
	if hostShell {
		fmt.Printf("chaosrack: --shell is ON: this page can run commands on this machine as you.\n")
	}
	if hostReconnect && hostShell {
		// Said out loud because it removes the simplest revocation there was.
		// Until now closing the window ended the shell; a named one now keeps
		// running with nothing on screen to remind anybody it is there, and
		// what ends it is this process stopping or the idle timeout.
		idle := "1h"
		switch {
		case hostReconnectIdle < 0:
			idle = "never"
		case hostReconnectIdle > 0:
			idle = hostReconnectIdle.String()
		}
		fmt.Printf("chaosrack: --reconnect is ON: a named host shell keeps running after its window closes.\n")
		fmt.Printf("chaosrack:   detached shells are reaped after %s of nobody attaching; stopping the server kills them all.\n", idle)
		fmt.Printf("chaosrack:   kill -USR1 %d lists them.\n", os.Getpid())
	}
	if hostFS {
		scope := "your whole filesystem"
		if hostFSRoot != "" {
			scope = hostFSRoot
		}
		fmt.Printf("chaosrack: --fs is ON: this page can read and write %s.\n", scope)
	}
	fmt.Printf("chaosrack:   guarded by a per-run token and an Origin check; stop the server to revoke both.\n")
	if !hostAuth {
		fmt.Printf("chaosrack:   the token is in the served page. On a machine with other users on it,\n")
		fmt.Printf("chaosrack:   add --auth so it is printed here instead — they can read the page.\n")
	}
}

// shownAddress is where to open the page: the address the server is bound
// to, or 127.0.0.1 when that is every interface.
func shownAddress() string {
	h, p, err := net.SplitHostPort(listenAddress())
	if err != nil {
		return listenAddress()
	}
	if ip := net.ParseIP(h); h == "" || (ip != nil && ip.IsUnspecified()) {
		h = "127.0.0.1"
	}
	return net.JoinHostPort(h, p)
}
