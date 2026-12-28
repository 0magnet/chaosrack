//go:build gio && cgo && android

package commands

import (
	"github.com/0magnet/gio/app"

	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// micPermissionAskSet has the rack ask Android for the microphone when MIC
// is switched on. A refused request answers done itself.
func micPermissionAskSet() {
	rackhost.MicPermissionAskSet(func(done func(granted bool)) {
		_ = app.PermissionRequest("android.permission.RECORD_AUDIO", done) //nolint:errcheck // answered false on an error
	})
}

// outputWindowSet leaves the rack without a second window, which an app has not.
func outputWindowSet() {}
