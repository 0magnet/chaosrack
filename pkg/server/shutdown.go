//go:build !js

package server

import (
	"os"
	"os/signal"
	"sync"
	"syscall"
)

// The server's cleanups on Ctrl-C or SIGTERM, all run, in the order they were
// asked for, before it exits. Each used to catch the signal itself and exit
// when done, and with two of them (--shell's sessions, --wobbulate's routing)
// whichever finished first ended the process with the other's work undone: a
// detached shell still running as the user, or the null sink left the default.
var shutdown struct {
	sync.Mutex
	hooks []func()
	once  sync.Once
}

// onShutdown runs f when the server is stopped by a signal, or by its
// command's context (shutdownHooksRun).
func onShutdown(f func()) {
	shutdown.Lock()
	shutdown.hooks = append(shutdown.hooks, f)
	shutdown.Unlock()
	shutdown.once.Do(func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
		go func() {
			<-ch
			shutdownHooksRun()
			os.Exit(0)
		}()
	})
}

// shutdownHooksRun runs the cleanups asked for so far, in order, and forgets
// them.
func shutdownHooksRun() {
	shutdown.Lock()
	hooks := shutdown.hooks
	shutdown.hooks = nil
	shutdown.Unlock()
	for _, h := range hooks {
		h()
	}
}
