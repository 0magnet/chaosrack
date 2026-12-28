//go:build gio && cgo && unix && !js && !android

package commands

import (
	"github.com/0magnet/chaosrack/gio/giooutput"
	"github.com/0magnet/chaosrack/pkg/server"
)

// outputWindowSet gives the rack a second window for a projector.
func outputWindowSet() { server.OutputWindowOpen = giooutput.Open }

// micPermissionAskSet does nothing where an app records with no asking.
func micPermissionAskSet() {}
