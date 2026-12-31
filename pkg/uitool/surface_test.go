package uitool

import (
	"path/filepath"
	"strings"
	"testing"
)

// The parts of a layout run are judged as the run in one: an exception that only
// one part needs stays, one that none needs is told, and so is a part that moves.
func TestTheLayoutPartsAreJudgedTogether(t *testing.T) {
	dir := t.TempDir()
	first, second := map[string][]string{}, map[string][]string{}
	for i, at := range surfaceMoves {
		if i%2 == 0 {
			first[at] = []string{"comes"}
		} else {
			second[at] = []string{"goes"}
		}
	}
	judge := func() []string {
		t.Helper()
		for name, found := range map[string]map[string][]string{"1.json": first, "2.json": second} {
			if err := surfaceFoundWrite(filepath.Join(dir, name), found); err != nil {
				t.Fatal(err)
			}
		}
		return surfaceJudge(filepath.Join(dir, "*.json"))
	}
	if fails := judge(); len(fails) != 0 {
		t.Errorf("with every exception needed: %v", fails)
	}
	delete(first, surfaceMoves[0])
	second["9.9.9 knob"] = []string{"goes"}
	if got := strings.Join(judge(), "\n"); !strings.Contains(got, surfaceMoves[0]+" is listed") || !strings.Contains(got, "9.9.9 knob: goes") {
		t.Errorf("judged as %q", got)
	}
	if len(surfaceJudge(filepath.Join(dir, "none*"))) == 0 {
		t.Error("no files at all pass")
	}
}

func TestPartOf(t *testing.T) {
	if k, n, ok := partOf("2/4"); k != 2 || n != 4 || !ok {
		t.Error(k, n, ok)
	}
	for _, bad := range []string{"", "2", "0/4", "5/4", "a/b"} {
		if _, _, ok := partOf(bad); ok {
			t.Errorf("%q is taken", bad)
		}
	}
}
