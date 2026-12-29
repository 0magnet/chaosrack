// Subcommand compare: write the page that compares chaosrack with other
// software, and the list of sources behind its answers.
//
//	chaosrack uitool compare            # rewrite docs/compare.html and the lists of sources
//	chaosrack uitool compare --check    # exit 1 if one is out of date, changing nothing
//
// Everything it says stands in the text files of docs/compare, each with a note
// of its form at the top. comparepage.go writes the page from them.

package uitool

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	compareDir          = "docs/compare"
	comparePagePath     = "docs/compare.html"
	lookPath            = "docs/look.css" // the look every page of docs/ shares
	compareEvidencePath = compareDir + "/evidence.md"
)

// The answers a cell can hold, as programs.txt spells them.
const (
	answerYes      = "y"
	answerPartly   = "p"
	answerBuild    = "b"
	answerAddon    = "x"
	answerPaid     = "d"
	answerNo       = "n"
	answerNotFound = "-"
	answerUnclear  = "q"
)

type compareColumn struct {
	id, name   string
	groupFirst bool
}

type compareColumnGroup struct {
	name string
	size int
}

type compareAnswer struct{ code, note string }

type compareSource struct {
	columns     []string
	where, says string
}

type compareProgram struct {
	genre, name, url        string
	language, license, mark string
	answers                 map[string]compareAnswer
	sources                 []compareSource
	restColumns             []string // the columns its `rest` line answers
	facts                   compareProjectFacts
}

// compareSystem is an attractor or a map, and the programs that ship it.
type compareSystem struct {
	group, name string
	programs    []string
}

// compareSystemProgram has as flows and maps how many it has in all, or nothing.
type compareSystemProgram struct{ name, flows, maps, note string }

type compareNovelty struct{ name, url, what, like string }

type compareText struct{ group, name, text string }

// comparison is everything the page says.
type comparison struct {
	checked        string
	style          string
	columns        []compareColumn
	columnGroups   []compareColumnGroup
	programs       []*compareProgram
	systemPrograms []compareSystemProgram
	systems        []compareSystem
	novelties      []compareNovelty
	outside        []compareText
	unlisted       []compareUnlisted
	others         []compareText
	topic          *comparison // the projects of a topic on GitHub (comparetopic.go)
}

func runCompare() {
	pages, err := comparePages(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "compare:", err)
		os.Exit(1)
	}
	stale := 0
	for _, path := range slices.Sorted(maps.Keys(pages)) {
		if got, err := os.ReadFile(path); err == nil && string(got) == pages[path] { //nolint:gosec // a path this command composed
			continue
		}
		stale++
		if *readmeCheck {
			fmt.Fprintln(os.Stderr, "compare: out of date:", path)
			continue
		}
		if err := pageWrite(path, pages[path]); err != nil {
			fmt.Fprintln(os.Stderr, "compare:", err)
			os.Exit(1)
		}
		fmt.Println("compare: wrote", path)
	}
	switch {
	case stale == 0:
		fmt.Printf("compare: %d pages up to date\n", len(pages))
	case *readmeCheck:
		fmt.Fprintln(os.Stderr, "compare: run `go run . uitool compare`")
		os.Exit(1)
	}
}

// comparePages is what the command writes, by path, from the texts under root.
func comparePages(root string) (map[string]string, error) {
	c, err := comparisonRead(filepath.Join(root, compareDir))
	if err != nil {
		return nil, err
	}
	return map[string]string{
		comparePagePath:          c.page(),
		compareEvidencePath:      c.evidence(),
		compareTopicEvidencePath: c.topic.topicEvidence(),
	}, nil
}

func comparisonRead(dir string) (*comparison, error) {
	c := &comparison{topic: &comparison{}}
	for _, part := range []struct {
		file string
		read func(lines []string) error
	}{
		{"columns.txt", c.readColumns},
		{"programs.txt", c.readPrograms},
		{"attractors.txt", c.readSystems},
		{"new-features.txt", c.readNovelties},
		{"outside.txt", c.readOutside},
		{"topic-columns.txt", c.topic.readColumns},
		{"topic.txt", c.topic.readPrograms},
		{"topic-others.txt", c.topic.readOthers},
	} {
		text, err := os.ReadFile(filepath.Join(dir, part.file)) //nolint:gosec // the repository's own files
		if err != nil {
			return nil, err
		}
		if err := part.read(compareLines(string(text))); err != nil {
			return nil, fmt.Errorf("%s: %w", part.file, err)
		}
	}
	look, err := os.ReadFile(filepath.Join(dir, "..", filepath.Base(lookPath))) //nolint:gosec // the repository's own file
	if err != nil {
		return nil, err
	}
	style, err := os.ReadFile(filepath.Join(dir, "page.css")) //nolint:gosec // the repository's own file
	if err != nil {
		return nil, err
	}
	c.style = string(look) + string(style)
	return c, nil
}

// compareLines are the lines of a text without its comments and empty lines.
func compareLines(text string) []string {
	var out []string
	for line := range strings.SplitSeq(text, "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, line)
		}
	}
	return out
}

// compareFields splits a line at its bars into want fields, the last of which
// may hold bars of its own. A field that is missing is empty.
func compareFields(line string, want int) []string {
	out := make([]string, want)
	for i, field := range strings.SplitN(line, "|", want) {
		out[i] = strings.TrimSpace(field)
	}
	return out
}

func (c *comparison) readColumns(lines []string) error {
	first := false
	for _, line := range lines {
		f := compareFields(line, 2)
		if f[0] == "G" {
			c.columnGroups = append(c.columnGroups, compareColumnGroup{name: f[1]})
			first = true
			continue
		}
		if len(c.columnGroups) == 0 {
			return fmt.Errorf("a column before the first group: %q", line)
		}
		c.columns = append(c.columns, compareColumn{id: f[0], name: f[1], groupFirst: first})
		c.columnGroups[len(c.columnGroups)-1].size++
		first = false
	}
	return nil
}

func (c *comparison) columnKnown(id string) bool {
	return slices.ContainsFunc(c.columns, func(col compareColumn) bool { return col.id == id })
}

var (
	comparePlainLine = regexp.MustCompile(`^([ypbxdnq-]): (.+)$`)
	compareNoteLine  = regexp.MustCompile(`^([a-z0-9_]+) ([ypbxdnq-]): (.+)$`)
	compareRestLine  = regexp.MustCompile(`^rest ([n-])$`)
)

func (c *comparison) readPrograms(lines []string) error {
	genre, rest := "", ""
	for _, line := range lines {
		f := compareFields(line, 6)
		switch f[0] {
		case "checked":
			c.checked = f[1]
			continue
		case "G":
			genre = f[1]
			continue
		case "P":
			if err := c.programFinish(rest); err != nil {
				return err
			}
			rest = ""
			c.programs = append(c.programs, &compareProgram{genre: genre, name: f[1], url: f[2],
				language: f[3], license: f[4], mark: f[5], answers: map[string]compareAnswer{}})
			continue
		}
		if read, err := c.projectLine(line); err != nil {
			return err
		} else if read {
			continue
		}
		if len(c.programs) == 0 {
			return fmt.Errorf("a line before the first program: %q", line)
		}
		p := c.programs[len(c.programs)-1]
		if m := compareRestLine.FindStringSubmatch(line); m != nil {
			rest = m[1]
			continue
		}
		if err := c.programLine(p, line); err != nil {
			return fmt.Errorf("%s: %w", p.name, err)
		}
	}
	return c.programFinish(rest)
}

// programLine reads a line of answers or a source of p.
func (c *comparison) programLine(p *compareProgram, line string) error {
	if source, ok := strings.CutPrefix(line, "e "); ok {
		f := compareFields(source, 3)
		if f[2] == "" {
			return fmt.Errorf("a source needs its columns, a place and what it says: %q", line)
		}
		p.sources = append(p.sources, compareSource{columns: strings.Fields(f[0]), where: f[1], says: f[2]})
		return nil
	}
	ids, code, note := "", "", ""
	if m := compareNoteLine.FindStringSubmatch(line); m != nil {
		ids, code, note = m[1], m[2], m[3]
	} else if m := comparePlainLine.FindStringSubmatch(line); m != nil {
		code, ids = m[1], m[2]
	} else {
		return fmt.Errorf("cannot read %q", line)
	}
	for id := range strings.FieldsSeq(ids) {
		if !c.columnKnown(id) {
			return fmt.Errorf("no column is called %q", id)
		}
		if _, twice := p.answers[id]; twice {
			return fmt.Errorf("%s is answered twice", id)
		}
		p.answers[id] = compareAnswer{code, note}
	}
	return nil
}

// programFinish gives the last program read its rest answers, and fails when an
// answer has no source.
func (c *comparison) programFinish(rest string) error {
	if len(c.programs) == 0 {
		return nil
	}
	p := c.programs[len(c.programs)-1]
	for _, col := range c.columns {
		if _, answered := p.answers[col.id]; answered {
			continue
		}
		if rest == "" {
			return fmt.Errorf("%s: no answer for %s", p.name, col.id)
		}
		p.answers[col.id] = compareAnswer{code: rest}
		p.restColumns = append(p.restColumns, col.id)
	}
	sourced := map[string]bool{}
	for _, source := range p.sources {
		for _, id := range source.columns {
			switch {
			case id == "rest":
				for _, restID := range p.restColumns {
					sourced[restID] = true
				}
			case id != "license" && !c.columnKnown(id):
				return fmt.Errorf("%s: a source for %q, which is no column", p.name, id)
			}
			sourced[id] = true
		}
	}
	var missing []string
	for _, col := range c.columns {
		if code := p.answers[col.id].code; code != answerNotFound && code != answerUnclear && !sourced[col.id] {
			missing = append(missing, col.id)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%s: no source for %s", p.name, strings.Join(missing, " "))
	}
	return nil
}

func (c *comparison) readSystems(lines []string) error {
	group := ""
	for _, line := range lines {
		f := compareFields(line, 3)
		switch f[0] {
		case "P":
			f = compareFields(line, 5)
			c.systemPrograms = append(c.systemPrograms, compareSystemProgram{name: f[1], flows: f[2], maps: f[3], note: f[4]})
			continue
		case "G":
			group = f[1]
			continue
		}
		system := compareSystem{group: group, name: f[0]}
		for name := range strings.SplitSeq(f[1], ";") {
			name = strings.TrimSpace(name)
			if !slices.ContainsFunc(c.systemPrograms, func(p compareSystemProgram) bool { return p.name == name }) {
				return fmt.Errorf("%s: no program is called %q", system.name, name)
			}
			system.programs = append(system.programs, name)
		}
		c.systems = append(c.systems, system)
	}
	return nil
}

func (c *comparison) readNovelties(lines []string) error {
	for _, line := range lines {
		f := compareFields(line, 2)
		if !strings.Contains(line, "|") {
			c.novelties = append(c.novelties, compareNovelty{name: line})
			continue
		}
		if len(c.novelties) == 0 {
			return fmt.Errorf("a line before the first name: %q", line)
		}
		n := &c.novelties[len(c.novelties)-1]
		switch f[0] {
		case "link":
			n.url = f[1]
		case "what":
			n.what = f[1]
		case "like":
			n.like = f[1]
		default:
			return fmt.Errorf("%s: cannot read %q", n.name, line)
		}
	}
	for _, n := range c.novelties {
		if n.what == "" || n.like == "" {
			return fmt.Errorf("%s needs a `what` and a `like` line", n.name)
		}
	}
	return nil
}

func (c *comparison) readOutside(lines []string) error {
	for _, line := range lines {
		f := compareFields(line, 2)
		if f[1] == "" {
			return fmt.Errorf("cannot read %q", line)
		}
		c.outside = append(c.outside, compareText{name: f[0], text: f[1]})
	}
	return nil
}
