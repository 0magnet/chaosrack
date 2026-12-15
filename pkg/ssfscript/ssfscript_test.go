//go:build !js

package ssfscript

import (
	"os"
	"strings"
	"testing"
)

func TestStepSetsUniformsAndControls(t *testing.T) {
	s, err := New(`
var n = 0;
function onKick(v, was) { setControl("speed", 2.5); }
function setup() { onOffToOn("syn_OnBeat", "onKick"); setUniform("pos", 0, 0); }
function update(dt) {
  n += dt;
  setUniform("pos", [n, TIME]);
  setUniform("tint", { r: 1, g: 0.5, b: 0.25 });
  uniforms.legacy = inputs.speed * 2;
  if (n > 0.05) print("n", n);
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	r, ok, err := s.Step(0.03, map[string][]float64{"TIME": {1}, "syn_OnBeat": {0}, "speed": {1.5}, "pt": {0.1, 0.2}})
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if got := r.Uniforms["pos"]; len(got) != 2 || got[0] != 0.03 || got[1] != 1 {
		t.Errorf("pos %v", got)
	}
	if got := r.Uniforms["tint"]; len(got) != 3 || got[1] != 0.5 {
		t.Errorf("tint %v", got)
	}
	if got := r.Uniforms["legacy"]; len(got) != 1 || got[0] != 3 {
		t.Errorf("legacy %v", got)
	}
	if len(r.Controls) != 0 {
		t.Errorf("no beat yet, but %v", r.Controls)
	}
	r, _, err = s.Step(0.03, map[string][]float64{"TIME": {1.03}, "syn_OnBeat": {1}, "speed": {1.5}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Controls) != 1 || r.Controls[0].Name != "speed" || r.Controls[0].Values[0] != 2.5 {
		t.Errorf("controls %+v", r.Controls)
	}
	if len(r.Prints) != 1 || !strings.HasPrefix(r.Prints[0], "n 0.06") {
		t.Errorf("prints %q", r.Prints)
	}
}

func TestLoopIsStopped(t *testing.T) {
	s, err := New(`function update(dt) { for (;;) {} }`)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, _, err := s.Step(0.016, nil); err == nil {
		t.Fatal("a loop that never ends was not stopped")
	}
	if _, _, err := s.Step(0.016, nil); err == nil {
		t.Fatal("a stopped script ran again")
	}
}

func TestNoHostAccess(t *testing.T) {
	s, err := New(`function update(dt) { setUniform("has", typeof require === "undefined" && typeof process === "undefined" && typeof fetch === "undefined" ? 1 : 0); }`)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	r, _, err := s.Step(0.016, nil)
	if err != nil || r.Uniforms["has"][0] != 1 {
		t.Fatal(r, err)
	}
}

func TestTrailsScene(t *testing.T) {
	src, err := os.ReadFile("../../scenes/ssf/trails.synScene/script.js")
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(string(src))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	in := map[string][]float64{"orbit": {0.3}, "hue_speed": {0.2}, "syn_BassLevel": {0.5}, "scatter": {0}, "syn_OnBeat": {0}}
	for range 10 {
		r, _, err := s.Step(1.0/60, in)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Uniforms["dot_pos"]) != 2 || len(r.Uniforms["dot_hue"]) != 1 {
			t.Fatalf("uniforms %v", r.Uniforms)
		}
	}
}
