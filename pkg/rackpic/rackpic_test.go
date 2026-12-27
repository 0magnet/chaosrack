package rackpic

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestAPatchChangesOnlyWhatItNames(t *testing.T) {
	p, err := ParsePicture(`{"gen":3,"w":100,"h":50,"items":[{"x":0,"y":0,"w":10,"h":10,"b":255},null,{"x":5,"y":5,"w":1,"h":1,"t":"a","f":1}],"ctls":{"k":[1,2,3,4]}}`)
	if err != nil {
		t.Fatal(err)
	}
	d, err := ParsePatch(`{"gen":3,"items":{"1":{"x":1,"y":1,"w":2,"h":2,"t":"new","f":16711680},"2":null,"4":{"x":9,"y":9,"w":1,"h":1,"b":0}}}`)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Apply(d) {
		t.Fatal("a patch with items changed nothing")
	}
	if p.Items[0] == nil || *p.Items[0].Fill != 255 {
		t.Error("an item the patch did not name was touched")
	}
	if p.Items[1] == nil || p.Items[1].Text != "new" {
		t.Error("a named item was not replaced")
	}
	if p.Items[2] != nil {
		t.Error("an item the patch took away is still there")
	}
	// Black is a fill like any other, and an element new since the
	// picture extends it.
	if len(p.Items) != 5 || p.Items[4] == nil || p.Items[4].Fill == nil || *p.Items[4].Fill != 0 {
		t.Errorf("the new element is %+v", p.Items)
	}
}

func TestAWholePictureInAPatchReplacesIt(t *testing.T) {
	p := &Picture{Gen: 1, Items: []*Item{{}}}
	d, err := ParsePatch(`{"full":{"gen":2,"w":1,"h":1,"items":[]}}`)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Apply(d) || p.Gen != 2 || len(p.Items) != 0 {
		t.Errorf("after a full patch: %+v", p)
	}
}

func TestThePageSaysWhatWentWrong(t *testing.T) {
	if _, err := ParsePicture(`{"err":"the page has no rack panel"}`); err == nil {
		t.Error("an error from the page parsed as a picture")
	}
	if err := ParseAct(`{"err":"the panel changed; try again"}`); err == nil {
		t.Error("an error from the page parsed as done")
	}
}

// The script is stamped with its own version, so a page holding an older one
// replaces it.
func TestTheScriptCarriesItsVersion(t *testing.T) {
	if strings.Contains(Script(), "__RACKPIC_VERSION__") || !strings.Contains(Script(), `var V = "`+version(script)+`"`) {
		t.Error("the script was not stamped")
	}
}

// A page that stopped drawing says so, and a fresh one says nothing.
func TestAPictureOfAPageThatStoppedDrawingSaysItIsStale(t *testing.T) {
	cases := []struct {
		json  string
		stale bool
		says  string
	}{
		{`{"w":1,"h":1,"px":"AAAA","vis":"visible","age":0.016}`, false, ""},
		{`{"w":1,"h":1,"px":"AAAA"}`, false, ""},
		{`{"w":1,"h":1,"px":"AAAA","vis":"visible","age":4.2}`, true, "4.2 s ago"},
		{`{"w":1,"h":1,"px":"AAAA","vis":"hidden","age":12}`, true, "tab is hidden"},
	}
	for _, c := range cases {
		var m Image
		if err := json.Unmarshal([]byte(c.json), &m); err != nil {
			t.Fatal(err)
		}
		got := m.Stale()
		if (got != "") != c.stale || !strings.Contains(got, c.says) {
			t.Errorf("%s: Stale() = %q, want stale %v saying %q", c.json, got, c.stale, c.says)
		}
	}
}

// A page that is drawing, only slowly, is not called paused; one whose last
// frame is far older than its recent frames are long still is.
func TestAPictureOfASlowPageSaysItIsSlowNotPaused(t *testing.T) {
	cases := []struct {
		age, ms float64
		says    string
	}{
		{0.6, 255, "drawing slowly"},
		{0.9, 300, "drawing slowly"},
		{4.2, 255, "not drawing"},
		{0.8, 17, "not drawing"},
		{0.8, 0, "not drawing"},
	}
	for _, c := range cases {
		m := Image{Visibility: "visible", FrameAge: c.age, FrameMS: c.ms}
		if got := m.Stale(); !strings.Contains(got, c.says) {
			t.Errorf("age %g, frames %g ms: Stale() = %q, want it saying %q", c.age, c.ms, got, c.says)
		}
	}
}

// The panel's painter reads the page by a collector of its own, so the one a
// cable asks keeps its place in the page's changes.
func TestPaintScriptIsACollectorOfItsOwn(t *testing.T) {
	s := PaintScript()
	if strings.Contains(s, "window.__rackpic") || !strings.Contains(s, "window.__rackpaint = R") {
		t.Error("the painter's collector is the cable's")
	}
	if strings.Contains(s, "__RACKPIC_USE__") || strings.Contains(Script(), `"paint" === "paint"`) {
		t.Error("the collectors do not know which they are")
	}
}

// A look that follows an attribute the collector does not watch goes stale
// without a word, as the lit LEDs of the rings did (data-lit).
func TestCollectorWatchesTheStylesheet(t *testing.T) {
	css, err := os.ReadFile("../attractor/panel.css")
	if err != nil {
		t.Fatal(err)
	}
	watched := regexp.MustCompile(`(?s)var WATCHED = \[(.*?)\]`).FindStringSubmatch(Script())
	if watched == nil {
		t.Fatal("the collector has no WATCHED")
	}
	seen := 0
	for _, m := range regexp.MustCompile(`\[([a-z-]+)[~^$*|]?(?:=|\])`).FindAllStringSubmatch(string(css), -1) {
		// data-gl is the page's WebGL layer's own, which no other front end has.
		seen++
		if m[1] != "data-gl" && !strings.Contains(watched[1], `"`+m[1]+`"`) {
			t.Errorf("panel.css styles by [%s], which the collector does not watch", m[1])
		}
	}
	if seen < 10 {
		t.Errorf("found only %d attributes in panel.css", seen)
	}
}
