package uitool

import (
	"path/filepath"
	"strings"
	"testing"
)

func compareTestTopic(t *testing.T) (first, topic *comparison) {
	t.Helper()
	c, err := comparisonRead(filepath.Join(compareTestRoot, compareDir))
	if err != nil {
		t.Fatal(err)
	}
	return c, c.topic
}

// The topic listed 73 projects on the day it was read, and 28 more were looked at.
func TestCompareTopicNamesEveryProject(t *testing.T) {
	first, topic := compareTestTopic(t)
	groups := map[string]map[string]bool{}
	count := func(group, name string) {
		if groups[group] == nil {
			groups[group] = map[string]bool{}
		}
		if groups[group][name] {
			t.Errorf("%s stands twice under %q", name, group)
		}
		groups[group][name] = true
	}
	for i, p := range topic.programs {
		count(p.genre, p.name)
		f := p.facts
		if f.summary == "" || f.flows == "" || f.maps == "" || f.stars == "" || f.committed == "" {
			t.Errorf("%s: a fact is missing: %+v", p.name, f)
		}
		if i == 0 && p.name != "chaosrack" {
			t.Errorf("the first row is %s", p.name)
		}
	}
	for _, u := range topic.unlisted {
		count(u.group, u.name)
	}
	for group, want := range map[string]int{"The topic": 73, "Beyond the topic": 28} {
		if got := len(groups[group]); got != want {
			t.Errorf("%d projects under %q, want %d", got, group, want)
		}
	}
	if len(groups) != 2 {
		t.Errorf("%d groups, want 2", len(groups))
	}
	own, listed := topic.programs[0].facts, first.systemPrograms[0]
	if own.flows != listed.flows || own.maps != listed.maps {
		t.Errorf("chaosrack has %s and %s in one table, %s and %s in the other", own.flows, own.maps, listed.flows, listed.maps)
	}
}

// One project's license asks that AI does not summarize it: it is named and no more.
func TestCompareTopicSaysNothingOfTheUnreadProject(t *testing.T) {
	const name, reason = "lele394/Strange-Attractors-Python-Simple-Visualizer", "not read: its license asks AI not to"
	_, topic := compareTestTopic(t)
	found := false
	for _, u := range topic.unlisted {
		if u.name == name {
			found = true
			if u.reason != reason {
				t.Errorf("the page says %q of it, want %q", u.reason, reason)
			}
		}
	}
	if !found {
		t.Error("it is not named")
	}
	if strings.Contains(topic.topicEvidence(), "lele394") {
		t.Error("the sources speak of it")
	}
}
