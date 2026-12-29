package filechooser

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// portalMade answers as the desktop's portal does.
type portalMade struct {
	conn    *dbus.Conn
	code    uint32
	uris    []string
	silent  bool
	options chan map[string]dbus.Variant
	closed  chan struct{}
}

const requestMade = dbus.ObjectPath("/org/freedesktop/portal/desktop/request/made/1")

func (p *portalMade) OpenFile(_, _ string, options map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	p.options <- options
	if !p.silent {
		go func() {
			time.Sleep(50 * time.Millisecond)
			p.conn.Emit(requestMade, requestName+".Response", p.code, map[string]dbus.Variant{"uris": dbus.MakeVariant(p.uris)}) //nolint:errcheck,gosec // a test's
		}()
	}
	return requestMade, nil
}

func (p *portalMade) Close() *dbus.Error { close(p.closed); return nil }

// busMade is a session bus of the test's own, with p on it if there is one.
func busMade(t *testing.T, p *portalMade) {
	t.Helper()
	cmd := exec.Command("dbus-daemon", "--session", "--nofork", "--print-address")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Skip("no dbus-daemon here")
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() }) //nolint:errcheck,gosec // the test's own
	address, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Skip("dbus-daemon does not start here")
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", strings.TrimSpace(address))
	if p == nil {
		return
	}
	if p.conn, err = dbus.Connect(strings.TrimSpace(address)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.conn.Close() }) //nolint:errcheck,gosec // the test's own
	p.options, p.closed = make(chan map[string]dbus.Variant, 1), make(chan struct{})
	for path, name := range map[dbus.ObjectPath]string{portalPath: "org.freedesktop.portal.FileChooser", requestMade: requestName} {
		if err := p.conn.Export(p, path, name); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := p.conn.RequestName(portalName, dbus.NameFlagDoNotQueue); err != nil {
		t.Fatal(err)
	}
}

func TestTheFilesChosenAreAnswered(t *testing.T) {
	p := &portalMade{uris: []string{"file:///a/b%20c.wav", "https://a.example/x.wav", "file:///a/d.mp3"}}
	busMade(t, p)
	paths, err := Open(t.Context(), Ask{Title: "Songs", KindsName: "Songs", Kinds: []string{"audio/*"}})
	if err != nil || !slices.Equal(paths, []string{"/a/b c.wav", "/a/d.mp3"}) {
		t.Errorf("%q, %v", paths, err)
	}
	if o := <-p.options; o["multiple"].Value() != true || o["directory"].Value() != false || fmt.Sprint(o["filters"].Value()) != "[[Songs [[1 audio/*]]]]" || dbus.SignatureOf([]filter{}).String() != "a(sa(us))" {
		t.Errorf("it was asked with %v", o)
	}
}

func TestNothingChosenIsNoError(t *testing.T) {
	busMade(t, &portalMade{code: 1})
	if paths, err := Open(t.Context(), Ask{Folder: true}); err != nil || paths != nil {
		t.Errorf("%q, %v", paths, err)
	}
}

func TestAnAskThatIsGivenUpCloses(t *testing.T) {
	p := &portalMade{silent: true}
	busMade(t, p)
	ctx, stop := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer stop()
	if _, err := Open(ctx, Ask{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("it says %v", err)
	}
	select {
	case <-p.closed:
	case <-time.After(3 * time.Second):
		t.Error("the chooser stays open")
	}
}

func TestADesktopWithNoChooserSaysSo(t *testing.T) {
	busMade(t, nil)
	if _, err := Open(t.Context(), Ask{}); !errors.Is(err, ErrMissing) {
		t.Errorf("a bus with no portal: %v", err)
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "")
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	if _, err := Open(t.Context(), Ask{}); !errors.Is(err, ErrMissing) {
		t.Errorf("no bus: %v", err)
	}
}
