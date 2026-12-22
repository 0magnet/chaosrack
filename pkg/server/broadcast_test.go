//go:build !js

package server

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestStreamKeyReadTakesEnvThenAPrivateFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "key")
	if err := os.WriteFile(p, []byte("live_123_abc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if k, err := streamKeyRead(p, ""); err != nil || k != "live_123_abc" {
		t.Errorf("file: %q, %v", k, err)
	}
	if k, err := streamKeyRead(p, " live_env "); err != nil || k != "live_env" {
		t.Errorf("env: %q, %v", k, err)
	}
	if err := os.Chmod(p, 0o644); err != nil { //nolint:gosec // a key others can read, on purpose
		t.Fatal(err)
	}
	if _, err := streamKeyRead(p, ""); err == nil || !strings.Contains(err.Error(), "chmod 600") {
		t.Errorf("a key others can read was taken: %v", err)
	}
	if _, err := streamKeyRead(filepath.Join(dir, "none"), ""); err == nil {
		t.Error("no file, no env, and no error")
	}
}

func TestRTMPURLAddsTheKeyAndTheBandwidthTest(t *testing.T) {
	u, err := rtmpURL("rtmp://live.twitch.tv/app/", "k", true)
	if err != nil || u != "rtmp://live.twitch.tv/app/k?bandwidthtest=true" {
		t.Errorf("%q, %v", u, err)
	}
	for _, bad := range []string{"http://x/app", "rtmp://x/app?a=b"} {
		if _, err := rtmpURL(bad, "k", false); err == nil {
			t.Errorf("%s was taken", bad)
		}
	}
}

func TestEncoderPickFallsBackToX264(t *testing.T) {
	works := func(enc string) error {
		if enc == "x264" || enc == "nvenc" {
			return nil
		}
		return errors.New("no")
	}
	if e, err := encoderPick("auto", works); err != nil || e != "nvenc" {
		t.Errorf("auto: %s, %v", e, err)
	}
	if _, err := encoderPick("vaapi", works); err == nil {
		t.Error("a vaapi that does not work was picked")
	}
	if _, err := encoderPick("h265", works); err == nil {
		t.Error("an unknown encoder was picked")
	}
}

func TestFFmpegArgsAreWhatTwitchAsks(t *testing.T) {
	a := ffmpegArgs("x264", streamQualities["720p60"], 6000, "rtmp://h/app/KEY")
	s := strings.Join(a, " ")
	for _, want := range []string{"-c:v libx264", "-r 60", "-g 120", "-b:v 6000k", "-maxrate 6000k", "nal-hrd=cbr", "-c:a aac", "-b:a 160k", "-ar 48000", "-f flv rtmp://h/app/KEY"} {
		if !strings.Contains(s, want) {
			t.Errorf("no %q in %s", want, s)
		}
	}
	if a[len(a)-1] != "rtmp://h/app/KEY" {
		t.Errorf("the URL is not last: %v", a)
	}
	if v := ffmpegArgs("vaapi", streamQualities["1080p30"], 4500, "u"); !slices.Contains(v, "-vaapi_device") || !slices.Contains(v, "60") {
		t.Errorf("vaapi 1080p30: %v", v)
	}
}

func TestRedactorCutsTheKeyOutOfEveryLine(t *testing.T) {
	var out bytes.Buffer
	r := &redactor{key: "live_1_x", w: &out}
	for _, p := range []string{"Error opening rtmp://h/app/live", "_1_x: refused\nand live%5F1%5Fx too\npartial"} {
		if _, err := r.Write([]byte(p)); err != nil {
			t.Fatal(err)
		}
	}
	got := out.String()
	if strings.Contains(got, "live_1_x") || strings.Contains(got, "live%5F1%5Fx") || strings.Contains(got, "partial") {
		t.Errorf("got %q", got)
	}
	if strings.Count(got, "<stream key>") != 2 {
		t.Errorf("got %q", got)
	}
}

// A serve run after stream in the same process, as in a window's tab, does
// not broadcast.
func TestStreamLeavesServeNotBroadcasting(t *testing.T) {
	was := streamFlags
	t.Cleanup(func() { streamFlags, broadcastOn = was, false })
	cmd := StreamCommand()
	streamFlags.quality = "none"
	if err := cmd.RunE(cmd, nil); err == nil {
		t.Fatal("--quality none was taken")
	}
	if broadcastOn {
		t.Error("serve would broadcast after stream has ended")
	}
}

// Only the page opened with the broadcast's own token is on air.
func TestPageOnAir(t *testing.T) {
	b := &broadcaster{token: "abc"}
	for at, want := range map[string]bool{
		"/rack/page/ws?broadcast=%2Fbroadcast%2Fabc": true,
		"/rack/page?broadcast=/broadcast/abc":        true,
		"/rack/page?broadcast=/broadcast/other":      false,
		"/rack/page/ws":                              false,
	} {
		req := httptest.NewRequest(http.MethodGet, at, http.NoBody)
		req.RemoteAddr = "127.0.0.1:5000"
		if got := b.pageOnAir(req); got != want {
			t.Errorf("%s on air %v, want %v", at, got, want)
		}
		if (*broadcaster)(nil).pageOnAir(req) {
			t.Errorf("%s on air with no broadcast", at)
		}
	}
}
