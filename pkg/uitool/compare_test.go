package uitool

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// compareTestRoot is the repository, seen from this package.
const compareTestRoot = "../.."

func compareTestPages(t *testing.T) map[string]string {
	t.Helper()
	pages, err := comparePages(compareTestRoot)
	if err != nil {
		t.Fatal(err)
	}
	return pages
}

func TestCompareIsUpToDate(t *testing.T) {
	for path, want := range compareTestPages(t) {
		got, err := os.ReadFile(filepath.Join(compareTestRoot, path)) //nolint:gosec // a path the command composed
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s is out of date: run `go run . uitool compare`", path)
		}
	}
}

var (
	compareTestTable   = regexp.MustCompile(`(?s)<table.*?</table>`)
	compareTestRow     = regexp.MustCompile(`(?s)<tr.*?</tr>`)
	compareTestCell    = regexp.MustCompile(`<t[hd]\b[^>]*>`)
	compareTestColspan = regexp.MustCompile(`colspan="(\d+)"`)
	compareTestInner   = regexp.MustCompile(`href="#([^"]+)"`)
	compareTestID      = regexp.MustCompile(`id="([^"]+)"`)
)

func TestCompareRowsAreEquallyWide(t *testing.T) {
	tables := compareTestTable.FindAllString(compareTestPages(t)[comparePagePath], -1)
	if len(tables) != 4 {
		t.Fatalf("%d tables, want 4", len(tables))
	}
	for i, table := range tables {
		want := 0
		for _, row := range compareTestRow.FindAllString(table, -1) {
			width := 0
			for _, cell := range compareTestCell.FindAllString(row, -1) {
				span := 1
				if m := compareTestColspan.FindStringSubmatch(cell); m != nil {
					var err error
					if span, err = strconv.Atoi(m[1]); err != nil {
						t.Fatal(err)
					}
				}
				width += span
			}
			if want == 0 {
				want = width
			}
			if width != want {
				t.Errorf("table %d: a row is %d cells wide, the first is %d: %.90s", i+1, width, want, row)
			}
		}
	}
}

func TestCompareInnerLinksHaveTargets(t *testing.T) {
	page := compareTestPages(t)[comparePagePath]
	targets := map[string]bool{}
	for _, m := range compareTestID.FindAllStringSubmatch(page, -1) {
		if targets[m[1]] {
			t.Errorf("the id %s is there twice", m[1])
		}
		targets[m[1]] = true
	}
	links := compareTestInner.FindAllStringSubmatch(page, -1)
	if len(links) == 0 {
		t.Fatal("the page has no links to its notes")
	}
	for _, m := range links {
		if !targets[m[1]] {
			t.Errorf("nothing on the page is called #%s", m[1])
		}
	}
}

func TestCompareColorsAreInTheLegend(t *testing.T) {
	c, err := comparisonRead(filepath.Join(compareTestRoot, compareDir))
	if err != nil {
		t.Fatal(err)
	}
	named := func(list []compareColor, name string) bool {
		for _, l := range list {
			if l.name == name {
				return true
			}
		}
		return false
	}
	for _, p := range c.programs {
		if !named(compareLanguages, p.language) {
			t.Errorf("%s: the legend has no language %q", p.name, p.language)
		}
		if !named(compareLicenses, p.license) {
			t.Errorf("%s: the legend has no license %q", p.name, p.license)
		}
	}
}

func TestCompareReadPrograms(t *testing.T) {
	const program = "P | Example | https://example.org | Go | MIT |\n"
	for _, test := range []struct{ name, text, want string }{
		{"sourced", "y: sound\nrest -\ne sound | the manual | it plays", ""},
		{"dash and ? need no source", "sound -: a note\nq: picture", ""},
		{"rest sourced", "rest n\ne rest | the manual | the whole list", ""},
		{"answer without a source", "y: sound\nrest -", "no source for sound"},
		{"✗ without a source", "n: sound\nrest -", "no source for sound"},
		{"rest ✗ without a source", "rest n", "no source for sound picture"},
		{"column missing", "q: sound", "no answer for picture"},
		{"column unknown", "q: smell\nrest -", `no column is called "smell"`},
		{"column twice", "q: sound\nsound -: again\nrest -", "answered twice"},
		{"source for no column", "rest -\ne smell | the manual | it smells", "which is no column"},
		{"source without text", "rest -\ne sound | the manual", "a source needs"},
		{"nonsense", "sound yes", "cannot read"},
	} {
		c := &comparison{}
		if err := c.readColumns(compareLines("G | Group\nsound | Sound\npicture | Picture")); err != nil {
			t.Fatal(err)
		}
		err := c.readPrograms(compareLines(program + test.text))
		switch {
		case test.want == "" && err != nil:
			t.Errorf("%s: %v", test.name, err)
		case test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)):
			t.Errorf("%s: got %v, want %q", test.name, err, test.want)
		}
	}
}

func TestCompareLinks(t *testing.T) {
	const want = `<a href="https://example.org/?a=1&amp;b=2">one &amp; two</a> &lt;3`
	if got := compareLinks("[one & two](https://example.org/?a=1&b=2) <3"); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
