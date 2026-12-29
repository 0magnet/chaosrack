// The comparison page's table of the projects under a topic on GitHub, and the
// sources behind it. topic.txt has the form of programs.txt and a few lines more.

package uitool

import (
	"fmt"
	"html"
	"slices"
	"strings"
)

const (
	compareTopicURL          = "https://github.com/topics/strange-attractors"
	compareTopicEvidencePath = compareDir + "/topic-evidence.md"
	compareTopicEvidenceURL  = "https://github.com/0magnet/chaosrack/blob/main/" + compareTopicEvidencePath
)

// compareProjectFacts is what the table of the topic says of a project beside
// its answers. A count or a date is text, and "?" is unknown.
type compareProjectFacts struct{ live, flows, maps, stars, committed, summary string }

// compareUnlisted is a project that was found and has no row, and why.
type compareUnlisted struct{ name, url, group, reason string }

// compareTopicUnknown is the legend of "?" in this table, where most stand for
// what nobody looked for.
const compareTopicUnknown = "unknown: not looked for, or not settled"

// projectLine reads a line that only topic.txt has, and says whether it was one.
func (c *comparison) projectLine(line string) (bool, error) {
	f := compareFields(line, 6)
	switch f[0] {
	case "N":
		f = compareFields(line, 5)
		if f[4] == "" {
			return true, fmt.Errorf("%s has no row and no reason", f[1])
		}
		c.unlisted = append(c.unlisted, compareUnlisted{name: f[1], url: f[2], group: f[3], reason: f[4]})
	case "R", "W":
		if len(c.programs) == 0 {
			return true, fmt.Errorf("a line before the first project: %q", line)
		}
		facts := &c.programs[len(c.programs)-1].facts
		if f[0] == "W" {
			facts.summary = compareFields(line, 2)[1]
			break
		}
		facts.live, facts.flows, facts.maps, facts.stars, facts.committed = f[1], f[2], f[3], f[4], f[5]
	default:
		return false, nil
	}
	return true, nil
}

func (c *comparison) readOthers(lines []string) error {
	group := ""
	for _, line := range lines {
		f := compareFields(line, 2)
		switch {
		case f[1] == "":
			return fmt.Errorf("cannot read %q", line)
		case f[0] == "G":
			group = f[1]
		default:
			c.others = append(c.others, compareText{group: group, name: f[0], text: f[1]})
		}
	}
	return nil
}

// groupCounts is how many projects of a group have a row, and how many do not.
func (c *comparison) groupCounts(group string) (rows, unlisted int) {
	for _, p := range c.programs {
		if p.genre == group {
			rows++
		}
	}
	for _, u := range c.unlisted {
		if u.group == group {
			unlisted++
		}
	}
	return rows, unlisted
}

// writeTopic is the section of the page about the topic; c is what topic.txt holds.
func (c *comparison) writeTopic(b *strings.Builder) {
	first, firstUnlisted := c.groupCounts(c.programs[0].genre)
	fmt.Fprintf(b, `<h2 id="topic">2. Projects of the GitHub topic strange-attractors</h2><p class="small">On %s, <a href="%s">the topic</a> listed %d projects, chaosrack among them. %d have a row here, and <a href="#topic-unlisted">the other %d are named below the table</a> with the reason. After them come projects that do not carry the topic and are close to it. The older programs with attractors, such as Chaoscope, JWildfire, SoundVisualizer, DynamicalSystems.jl and TISEAN, stand in <a href="#s1">the first table</a>, and dysts and Meier's pages in <a href="#s2">the list of attractors</a>.</p>`+"\n",
		c.checked, compareTopicURL, first+firstUnlisted, first, firstUnlisted)
	fmt.Fprintf(b, `<p class="small">The answers come from each project's source and documents. None of the programs was run. A – means that a search for words, or the reading of the files named, found nothing. <a href="%s">The sources</a> say which. Stars and last commits are those of %s. Flows and maps are the named ones built in, as each project counts or lists them. Below the table are <a href="#topic-others">what others have that chaosrack does not</a> and the notes.</p>`+"\n",
		compareTopicEvidenceURL, c.checked)
	b.WriteString(`<div class="legend"><b>Cells</b>`)
	for _, code := range []string{answerYes, answerPartly, answerNo, answerNotFound, answerUnclear} {
		sign := compareSignOf(code)
		legend := sign.legend
		if code == answerUnclear {
			legend = compareTopicUnknown
		}
		fmt.Fprintf(b, ` <span class="%s">%s</span> %s`, sign.class, sign.sign, legend)
	}
	b.WriteString("</div>\n")
	notes := c.writeProjects(b)
	b.WriteString(`<h3 id="topic-unlisted">Without a row</h3><div class="wrap narrow"><table class="new"><tbody>` + "\n")
	for _, u := range c.unlisted {
		fmt.Fprintf(b, `<tr><th class="sw"><a href="%s">%s</a></th><td class="l">%s</td><td class="l t">%s</td></tr>`+"\n",
			html.EscapeString(u.url), html.EscapeString(u.name), html.EscapeString(u.group), html.EscapeString(u.reason))
	}
	b.WriteString("</tbody></table></div>\n")
	b.WriteString(`<h3 id="topic-others">What others have that chaosrack does not</h3><p class="small">Only things that were seen in a project's source or documents. The list of <a href="https://github.com/0magnet/chaosrack/blob/main/docs/ideas.md">ideas not built yet</a> has some of them.</p><div class="wrap narrow"><table class="new"><tbody>` + "\n")
	group := ""
	for _, o := range c.others {
		if o.group != group {
			group = o.group
			fmt.Fprintf(b, `<tr class="sec"><th class="sw">%s</th><td></td></tr>`+"\n", html.EscapeString(group))
		}
		fmt.Fprintf(b, `<tr><th class="sw">%s</th><td class="l t">%s</td></tr>`+"\n", html.EscapeString(o.name), compareLinks(o.text))
	}
	b.WriteString("</tbody></table></div>\n" + `<h3>Notes to the table of projects</h3><ol>` + "\n")
	for i, note := range notes {
		fmt.Fprintf(b, `<li id="t%d">%s</li>`+"\n", i+1, html.EscapeString(note))
	}
	b.WriteString("</ol>\n")
}

// writeProjects is the table itself. It returns the notes its cells point to.
func (c *comparison) writeProjects(b *strings.Builder) (notes []string) {
	b.WriteString(`<div class="wrap one topic"><table><thead><tr class="groups"><th class="sw"></th><th colspan="3"></th><th class="g" colspan="2">Built in</th><th class="g" colspan="2">On GitHub</th>`)
	for _, g := range c.columnGroups {
		fmt.Fprintf(b, `<th class="g" colspan="%d">%s</th>`, g.size, html.EscapeString(g.name))
	}
	b.WriteString(`</tr><tr class="names"><th class="sw">Project</th><th class="l">What it is</th><th><div>Language</div></th><th><div>License</div></th><th class="g"><div>Flows</div></th><th><div>Maps</div></th><th class="g"><div>Stars</div></th><th><div>Last commit</div></th>`)
	for _, col := range c.columns {
		fmt.Fprintf(b, `<th%s><div>%s</div></th>`, compareGroupClass(col), html.EscapeString(col.name))
	}
	b.WriteString("</tr></thead><tbody>\n")
	group := ""
	for i, p := range c.programs {
		if p.genre != group {
			group = p.genre
			rows, _ := c.groupCounts(group)
			fmt.Fprintf(b, `<tr class="sec"><th class="sw">%s: %d</th><td colspan="%d"></td></tr>`+"\n", html.EscapeString(group), rows, len(c.columns)+7)
		}
		row := "<tr>"
		if i == 0 {
			row = `<tr class="me">`
		}
		owner, name, ok := strings.Cut(p.name, "/")
		if !ok {
			owner, name = "", p.name
		}
		fmt.Fprintf(b, `%s<th class="sw"><a href="%s">%s</a>`, row, html.EscapeString(p.url), html.EscapeString(name))
		if owner != "" {
			fmt.Fprintf(b, `<br><span class="small">%s</span>`, html.EscapeString(owner))
		}
		fmt.Fprintf(b, `</th><td class="l t">%s`, html.EscapeString(p.facts.summary))
		if p.facts.live != "" {
			fmt.Fprintf(b, ` <a href="%s">Open its page</a>`, html.EscapeString(p.facts.live))
		}
		fmt.Fprintf(b, `</td><td class="l">%s</td><td class="l w">%s</td><td class="g w">%s</td><td class="w">%s</td><td class="g">%s</td><td>%s</td>`,
			html.EscapeString(p.language), html.EscapeString(p.license), p.facts.flows, p.facts.maps, p.facts.stars, p.facts.committed)
		for _, col := range c.columns {
			answer := p.answers[col.id]
			sign := compareSignOf(answer.code)
			fmt.Fprintf(b, `<td%s><span class="%s">%s</span>`, compareGroupClass(col), sign.class, sign.sign)
			if answer.note != "" {
				number := slices.Index(notes, answer.note) + 1
				if number == 0 {
					notes = append(notes, answer.note)
					number = len(notes)
				}
				fmt.Fprintf(b, `<sup><a href="#t%d">%d</a></sup>`, number, number)
			}
			b.WriteString("</td>")
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("</tbody></table></div>\n")
	return notes
}

// topicEvidence is topic-evidence.md: for each project, the source of every answer.
func (c *comparison) topicEvidence() string {
	var b strings.Builder
	b.WriteString("<!-- generated by `uitool compare` from topic.txt, do not edit by hand -->\n\n# Sources of the table of the GitHub topic strange-attractors\n\n" +
		"The answers of [the second table of the comparison page](https://chaosrack.magnetosphere.net/docs/compare.html#topic), checked on " + c.checked + ". " +
		"A file is named as it is called in the project's repository, a number after a colon is a line of it. " +
		"A – rests on a search for words in the source, or on the files named alone, and its line says which. It does not say that the program lacks the thing. " +
		"Columns that were not looked for or not settled are listed as unknown. None of the programs was run. Mistakes can be reported as [an issue](" + compareIssuesURL + ").\n")
	c.writeSources(&b)
	return b.String()
}

// heading is what a project's list of sources says first, and nothing for a
// program of the first table.
func (f compareProjectFacts) heading(url string) string {
	if f.summary == "" {
		return ""
	}
	return fmt.Sprintf("%s [Its repository or page](%s).\n\n", strings.TrimSuffix(f.summary, ".")+".", url)
}
