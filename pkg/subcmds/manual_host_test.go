//go:build !js

package subcmds

import (
	"bytes"
	"strings"
	"testing"
)

// The search says where a control is and which key prints it, the best first.
func TestManualSearch(t *testing.T) {
	var out bytes.Buffer
	old := stdout
	stdout = &out
	defer func() { stdout = old }()
	if err := manualSearch(Dialer{}, "camera-zoom"); err != nil {
		t.Fatal(err)
	}
	first, _, _ := strings.Cut(out.String(), "\n")
	if f := strings.Fields(first); len(f) < 3 || !strings.HasPrefix(f[0], "2.") {
		t.Errorf("camera-zoom is first at %q", first)
	}
	out.Reset()
	if err := manualSearch(Dialer{}, "lorenz"); err != nil || !strings.Contains(out.String(), "model.lorenz ") {
		t.Errorf("lorenz: %v\n%s", err, out.String())
	}
	if err := manualSearch(Dialer{}, "xyzzyx"); err == nil {
		t.Error("nothing found is no error")
	}
}
