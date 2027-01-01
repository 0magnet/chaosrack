//go:build !js

package rackhost

import (
	"os"
	"slices"
	"strings"
	"testing"
)

const (
	differencesFile = "testdata/differences.tsv"
	feltFile        = "testdata/felt.txt"
	portPage        = "../../docs/gio-port.md"
	differencesFrom = "<!-- differences: written by DIFFERENCES_WRITE=1 go test ./pkg/rackhost -run TestTheDifferences -->\n"
	differencesTo   = "<!-- end of the differences -->\n"
)

// difference is a line of differences.tsv.
type difference struct {
	controls                             []string
	what, page, native, why, state, size string
}

func differences(t *testing.T) (out []difference) {
	t.Helper()
	b, err := os.ReadFile(differencesFile)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(b)) {
		line = strings.TrimRight(line, "\n")
		if line == "" || line[0] == '#' {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 7 || slices.Contains(f, "") {
			t.Fatalf("%s: %q has %d columns and not 7, or an empty one", differencesFile, line, len(f))
		}
		d := difference{what: f[1], page: f[2], native: f[3], why: f[4], state: f[5], size: f[6]}
		if f[0] != "-" {
			d.controls = strings.Fields(f[0])
		}
		if d.state != "meant" && d.state != "left" || !slices.Contains([]string{"small", "middle", "large", "-"}, d.size) || (d.state == "left") != (d.size != "-") {
			t.Errorf("%s: %s is %q and %q", differencesFile, d.what, d.state, d.size)
		}
		out = append(out, d)
	}
	return out
}

// The list in docs/gio-port.md is the table's.
func TestTheDifferencesAreInTheDocs(t *testing.T) {
	var list strings.Builder
	for _, part := range []struct{ state, title string }{{"left", "Left to close, most noticed first:"}, {"meant", "Meant:"}} {
		list.WriteString("\n" + part.title + "\n\n")
		if part.state == "left" {
			list.WriteString("| What | Page | Native rack | Why | Size |\n|---|---|---|---|---|\n")
		} else {
			list.WriteString("| What | Page | Native rack | Why |\n|---|---|---|---|\n")
		}
		for _, d := range differences(t) {
			if d.state != part.state {
				continue
			}
			row := []string{d.what, d.page, d.native, d.why}
			if part.state == "left" {
				row = append(row, d.size)
			}
			list.WriteString("| " + strings.Join(row, " | ") + " |\n")
		}
	}
	list.WriteString("\n")
	b, err := os.ReadFile(portPage)
	if err != nil {
		t.Fatal(err)
	}
	before, rest, ok := strings.Cut(string(b), differencesFrom)
	was, after, end := strings.Cut(rest, differencesTo)
	if !ok || !end {
		t.Fatalf("%s has no place for the list", portPage)
	}
	if was == list.String() {
		return
	}
	if os.Getenv("DIFFERENCES_WRITE") == "" {
		t.Fatalf("%s does not say what %s does: run DIFFERENCES_WRITE=1 go test ./pkg/rackhost -run TestTheDifferences", portPage, differencesFile)
	}
	if err := os.WriteFile(portPage, []byte(before+differencesFrom+list.String()+differencesTo+after), 0o600); err != nil { //nolint:gosec // the page named above
		t.Fatal(err)
	}
}

// What the trials of every control cannot see (unfelt) and the table agree: what is a
// difference has a line, and what is not has none.
func TestTheDifferencesAgreeWithTheTrials(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	known := func(id string) bool {
		for _, c := range r.ctls {
			if strings.HasPrefix(c.ID, id) {
				return true
			}
		}
		return false
	}
	told := map[string]bool{}
	for _, d := range differences(t) {
		for _, id := range d.controls {
			if !known(id) {
				t.Errorf("%s: the panel has no control %s", differencesFile, id)
			}
			told[id] = true
		}
	}
	for _, u := range unfelt {
		for _, id := range strings.Fields(u.ids) {
			switch {
			case !known(id):
				t.Errorf("unfelt: the panel has no control %s", id)
			case u.differs && !told[id]:
				t.Errorf("unfelt says %s differs from the page (%s), and %s has no line for it", id, u.why, differencesFile)
			case !u.differs && told[id]:
				t.Errorf("%s has a line for %s, and unfelt says it is as the page's: %s", differencesFile, id, u.why)
			}
		}
	}
}

// Every control outside the model bank, but for the knobs of a model inside, which stand for
// the model's own, has been tried (felt.txt, from a run of
// TestControlsAreFelt), or has a line that says why not.
func TestEveryControlIsAccountedFor(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(feltFile)
	if err != nil && os.Getenv("DIFFERENCES_WRITE") == "" {
		t.Fatal(err)
	}
	felt := map[string]bool{}
	for _, id := range strings.Fields(string(b)) {
		felt[id] = true
	}
	inBank := controlOwners(t)
	var accounted []string
	for _, c := range r.ctls {
		if _, model := inBank[c.ID]; model || bankOnly(c.ID) || len(r.paging.insideOf[c.ID]) > 0 || unfeltReason(c.ID) != "" {
			delete(felt, c.ID)
			continue
		}
		accounted = append(accounted, c.ID)
		if !felt[c.ID] {
			if os.Getenv("DIFFERENCES_WRITE") == "" {
				t.Errorf("%s is new: try it with CONTROL_ONLY=%s go test ./pkg/rackhost -run TestControlsAreFelt, and add it to %s, or to unfelt and %s", c.ID, c.ID, feltFile, differencesFile)
			}
		}
		delete(felt, c.ID)
	}
	if os.Getenv("DIFFERENCES_WRITE") != "" {
		slices.Sort(accounted)
		if err := os.WriteFile(feltFile, []byte(strings.Join(accounted, "\n")+"\n"), 0o600); err != nil { //nolint:gosec // the page named above
			t.Fatal(err)
		}
		return
	}
	for id := range felt {
		t.Errorf("%s has %s, which the panel does not", feltFile, id)
	}
}
