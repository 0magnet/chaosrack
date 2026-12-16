//go:build !js

package server

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/scenebuild"
)

// A scene built from source is read and played on a native rack: its
// layer's model and controls are set on the rack as it plays.
func TestSceneHostingReadsAndPlaysAScene(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go toolchain")
	}
	src, err := os.ReadFile("../../scenes/orbit/main.go")
	if err != nil {
		t.Fatal(err)
	}
	wasm, ps, err := scenebuild.Build(t.Context(), t.TempDir(), string(src))
	if err != nil || len(ps) > 0 {
		t.Fatalf("build: %v %+v", err, ps)
	}
	h := &sceneHosting{}
	plan, warn, err := h.Plan(t.Context(), "orbit", wasm, []string{"lorenz"})
	if err != nil || plan.Title != "Orbit" || len(warn) != 1 || warn[0] != "the rack has no model aizawa" {
		t.Fatalf("plan %+v warnings %v: %v", plan, warn, err)
	}
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Set(r.ModelControl(), "thomas"); err != nil {
		t.Fatal(err)
	}
	if err := h.Run(r, "orbit", wasm); err != nil {
		t.Fatal(err)
	}
	defer h.Stop() //nolint:errcheck // test cleanup
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		ctls, _ := r.Controls() //nolint:errcheck // a native rack's
		for _, c := range ctls {
			if c.ID == r.ModelControl() && c.Value == "lorenz" {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Error("the scene did not put Lorenz on the rack")
}
