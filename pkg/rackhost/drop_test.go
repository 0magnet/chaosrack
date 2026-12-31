package rackhost

import (
	"encoding/hex"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/shader"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// dropped are files in a folder of their own, by name.
func dropped(t *testing.T, contents ...string) (paths []string) {
	t.Helper()
	dir := t.TempDir()
	for i := 0; i+1 < len(contents); i += 2 {
		at := filepath.Join(dir, contents[i])
		if err := os.WriteFile(at, []byte(contents[i+1]), 0o600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, at)
	}
	return paths
}

func TestDroppedSongsAndVideosPlayAsLoadedOnesDo(t *testing.T) {
	r, p, _ := stationsOn(t)
	r.LoaderSet(&loaderMade{})
	radioTurn(t, r, radioPower, "1")
	fill(r, 0.1)
	if err := r.FilesDrop(dropped(t, "two.wav", "", "one.wav", "")); err != nil {
		t.Fatal(err)
	}
	if peak := peakOf(fill(r, 0.1)); math.Abs(peak-0.1) > 1e-3 || len(p.sounding()) != 0 {
		t.Errorf("the songs peak at %g with %v open", peak, p.sounding())
	}
	if name, _, _ := looked(t, r, receiverRadio); name != "one" || r.value(radioBand) != "FILE" || r.value(radioPower) != "1" {
		t.Errorf("the dial says %q on %s", name, r.value(radioBand))
	}
	if err := r.FilesDrop(dropped(t, "clip.mp4", "")); err != nil {
		t.Fatal(err)
	}
	if peak := peakOf(fill(r, 0.1)); math.Abs(peak-0.2) > 1e-3 {
		t.Errorf("the video peaks at %g", peak)
	}
	if name, _, _ := looked(t, r, receiverVideo); name != "clip" || r.value(videoBand) != videodeck.BandFile {
		t.Errorf("the bay says %q on %s", name, r.value(videoBand))
	}
	// Of a video and a song the song is heard, and the video seen.
	if err := r.FilesDrop(dropped(t, "seen.mp4", "", "heard.wav", "")); err != nil {
		t.Fatal(err)
	}
	if peak := peakOf(fill(r, 0.1)); math.Abs(peak-0.1) > 1e-3 || r.value(videoSound) != "0" {
		t.Errorf("both peak at %g with the video's SOUND at %s", peak, r.value(videoSound))
	}
	if name, _, _ := looked(t, r, receiverVideo); name != "seen" || r.value(videoPower) != "1" {
		t.Errorf("the bay says %q", name)
	}
}

// droppedNote is a MIDI file of one note.
const droppedNote = "4d546864000000060000000100604d54726b0000000c00903c64" + "60803c0000ff2f00"

func TestADroppedMIDIFilePlays(t *testing.T) {
	r, _, _ := stationsOn(t)
	b, err := hex.DecodeString(droppedNote)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.FilesDrop(dropped(t, "note.mid", string(b))); err != nil {
		t.Fatal(err)
	}
	if r.value(playerPlay) != "1" || filepath.Base(r.value(midiPath)) != "note.mid" {
		t.Errorf("Play is at %s with %q", r.value(playerPlay), r.value(midiPath))
	}
	if err := r.FilesDrop(dropped(t, "bad.mid", "no notes")); err == nil || strings.Contains(err.Error(), midiPath) {
		t.Errorf("a file that is no MIDI file is refused with %v", err)
	}
	if filepath.Base(r.value(midiPath)) != "note.mid" {
		t.Error("the file refused took the place of the one loaded")
	}
}

func TestADroppedShaderIsTheModel(t *testing.T) {
	r, _, _ := stationsOn(t)
	if err := r.FilesDrop([]string{filepath.Join("..", "..", "scenes", "ssf", "trails.synScene")}); err != nil {
		t.Fatal(err)
	}
	if file := strconv.Itoa(len(shader.BundledNames)); r.shaders.loaded == nil || r.model() != "shader" || r.value("shader-pick") != file {
		t.Errorf("the model is %s, SHDR at %s", r.model(), r.value("shader-pick"))
	}
	was := r.shaders.loaded
	if err := r.FilesDrop(dropped(t, "bad.json", "{")); err == nil || r.shaders.loaded != was {
		t.Errorf("a file that is no shader is refused with %v", err)
	}
}

func TestADropTheRackCannotTakeChangesNothing(t *testing.T) {
	r, _, _ := stationsOn(t)
	r.LoaderSet(&loaderMade{})
	before := r.LinkNow()
	for _, paths := range [][]string{nil, {"/nowhere/gone.mp3"}, {t.TempDir()}, {"/dev/zero"}, dropped(t, "s.wasm", "")} {
		if err := r.FilesDrop(paths); (err == nil) != (len(paths) == 0) {
			t.Errorf("%v is refused with %v", paths, err)
		}
	}
	if r.LinkNow() != before {
		t.Error("a control moved")
	}
	r.LoaderSet(nil)
	if err := r.FilesDrop(dropped(t, "a.wav", "")); err == nil {
		t.Error("a rack that plays no files takes a song")
	}
}
