package filechooser

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/godbus/dbus/v5"
)

// The portal's names (https://flatpak.github.io/xdg-desktop-portal, FileChooser and
// Request).
const (
	portalName     = "org.freedesktop.portal.Desktop"
	portalPath     = "/org/freedesktop/portal/desktop"
	portalOpenFile = "org.freedesktop.portal.FileChooser.OpenFile"
	requestName    = "org.freedesktop.portal.Request"
	requestClose   = requestName + ".Close"
)

var asked atomic.Uint64

// kindMIME is that a filter's entry is a media type and not a pattern.
const kindMIME = 1

type filterRule struct {
	Kind  uint32
	Value string
}

type filter struct {
	Name  string
	Rules []filterRule
}

// Open asks, and answers the paths chosen, none if nothing was, once the person has
// answered or ctx ends.
func Open(ctx context.Context, a Ask) ([]string, error) {
	address := busAddress()
	if address == "" {
		return nil, ErrMissing
	}
	conn, err := dbus.Connect(address)
	if err != nil {
		return nil, ErrMissing
	}
	defer conn.Close() //nolint:errcheck // a connection of its own
	if err := conn.AddMatchSignalContext(ctx, dbus.WithMatchInterface(requestName), dbus.WithMatchMember("Response")); err != nil {
		return nil, err
	}
	answers := make(chan *dbus.Signal, 8)
	conn.Signal(answers)
	options := map[string]dbus.Variant{
		"handle_token": dbus.MakeVariant(fmt.Sprintf("chaosrack%d", asked.Add(1))),
		"multiple":     dbus.MakeVariant(!a.Folder),
		"directory":    dbus.MakeVariant(a.Folder),
	}
	if !a.Folder && len(a.Kinds) > 0 {
		f := filter{Name: a.KindsName}
		for _, kind := range a.Kinds {
			f.Rules = append(f.Rules, filterRule{kindMIME, kind})
		}
		options["filters"] = dbus.MakeVariant([]filter{f})
	}
	var request dbus.ObjectPath
	if err := conn.Object(portalName, portalPath).CallWithContext(ctx, portalOpenFile, 0, "", a.Title, options).Store(&request); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var refused dbus.Error
		if errors.As(err, &refused) {
			return nil, ErrMissing
		}
		return nil, err
	}
	for {
		select {
		case <-ctx.Done():
			conn.Object(portalName, request).Go(requestClose, dbus.FlagNoReplyExpected, nil)
			return nil, ctx.Err()
		case s, ok := <-answers:
			if !ok {
				return nil, errors.New("the desktop's file chooser went away")
			}
			if s.Path == request {
				return answered(s.Body)
			}
		}
	}
}

// busAddress is where the session's bus is, "" for none. The library would start one.
func busAddress() string {
	if at := os.Getenv("DBUS_SESSION_BUS_ADDRESS"); at != "" {
		return at
	}
	path := filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "bus")
	if _, err := os.Stat(path); err != nil || !filepath.IsAbs(path) { //nolint:gosec // the system names it, and it is only looked for
		return ""
	}
	return "unix:path=" + dbus.EscapeBusAddressValue(path)
}

// answered are the paths in a Response: 0 for chosen, 1 for not.
func answered(body []any) ([]string, error) {
	var code uint32
	var results map[string]dbus.Variant
	if err := dbus.Store(body, &code, &results); err != nil {
		return nil, err
	}
	switch code {
	case 0:
	case 1:
		return nil, nil
	default:
		return nil, errors.New("the desktop's file chooser failed")
	}
	uris, ok := results["uris"].Value().([]string)
	if !ok {
		return nil, errors.New("the desktop's file chooser answered nothing")
	}
	var paths []string
	for _, uri := range uris {
		at, err := url.Parse(uri)
		if err == nil && at.Scheme == "file" && strings.HasPrefix(at.Path, "/") {
			paths = append(paths, filepath.Clean(at.Path))
		}
	}
	if len(paths) == 0 {
		return nil, errors.New("only files on this machine load")
	}
	return paths, nil
}
