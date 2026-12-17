package rackmcp

import (
	"bytes"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/rackhost"
)

func offlineForTest(t *testing.T) {
	t.Helper()
	old := OfflineNew
	OfflineNew = func(fps int) (OfflineRack, error) {
		o, err := rackhost.NewOffline(fps)
		if err != nil {
			return nil, err
		}
		return o, nil
	}
	t.Cleanup(func() { OfflineNew = old })
}

// passageArgs is a second of Lorenz with a drum phrase and a route, at a
// small size.
func passageArgs(seed uint64) map[string]any {
	return map[string]any{
		"model": "lorenz", "tempo": 174, "notes": drumPhrase(), "seed": seed, "duration_ms": 1400,
		"frames": 8, "width": 160, "height": 90, "fps": 30,
		"routes":   map[string]any{"lorenz-r": "st~1,1,1,1,1,1,1,1~0.5"},
		"controls": []any{map[string]any{"id": "camera-zoom", "value": 14, "at_ms": 500}},
	}
}

// contentBytes is every picture and text of a tool's answer.
func contentBytes(t *testing.T, res *mcp.CallToolResult) []byte {
	t.Helper()
	if res.IsError {
		t.Fatalf("the tool failed: %v", res.Content[0].(*mcp.TextContent).Text)
	}
	var b bytes.Buffer
	for _, c := range res.Content {
		switch c := c.(type) {
		case *mcp.ImageContent:
			b.Write(c.Data)
		case *mcp.TextContent:
			b.WriteString(c.Text)
		}
	}
	return b.Bytes()
}

// The same seed and input render the same, to the byte.
func TestRenderPassageIsTheSameEachTime(t *testing.T) {
	offlineForTest(t)
	cs, _ := connect(t)
	a := contentBytes(t, call(t, cs, "render_passage", passageArgs(7)))
	b := contentBytes(t, call(t, cs, "render_passage", passageArgs(7)))
	if !bytes.Equal(a, b) {
		t.Fatal("two renders of the same passage differ")
	}
	rep := reportRead(t, call(t, cs, "render_passage", passageArgs(7)))
	if rep.rep["clock"] != "render" || len(rep.rep["frames"].([]any)) != 8 || len(rep.pics) != 2 {
		t.Fatalf("report %v pictures %v", rep.rep, rep.pics)
	}
	cmp := rep.rep["critic"].(map[string]any)["agreement"].(map[string]any)
	if num(cmp["missing"]) != 0 || abs(num(cmp["heard_late_max_ms"])) > 5 {
		t.Errorf("sent against heard in a render: %v", cmp)
	}
	if c := rep.rep["controls"].([]any)[0].(map[string]any); c["err"] != nil || num(c["at"]) < 0.5 || num(c["at"]) > 0.54 {
		t.Errorf("the control turned %v", c)
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func TestComparePassagesSideBySide(t *testing.T) {
	offlineForTest(t)
	cs, _ := connect(t)
	b := passageArgs(1)
	b["model"], b["name"] = "thomas", "thomas"
	delete(b, "routes")
	rep := reportRead(t, call(t, cs, "compare_passages", map[string]any{"variants": []any{passageArgs(1), b}}))
	if len(rep.pics) != 2 || rep.pics[0][0] != 1600 || rep.pics[1] != [2]int{1600, 600} {
		t.Errorf("pictures %v", rep.pics)
	}
	vs := rep.rep["variants"].([]any)
	if len(vs) != 2 || vs[0].(map[string]any)["name"] != "A" || vs[1].(map[string]any)["name"] != "thomas" {
		t.Errorf("variants %v", vs)
	}
	if got := toolErr(t, cs, "compare_passages", map[string]any{"variants": []any{passageArgs(1)}}); !strings.Contains(got, "2 or 3") {
		t.Errorf("one variant: %q", got)
	}
}

func TestRenderingIsNativeOnly(t *testing.T) {
	offlineForTest(t)
	cs := connectPage(t, &playPage{})
	for tool, args := range map[string]map[string]any{
		"render_passage":   {},
		"compare_passages": {"variants": []any{map[string]any{}, map[string]any{}}},
	} {
		if got := toolErr(t, cs, tool, args); !strings.Contains(got, "native rack only") || !strings.Contains(got, "chaosrack mcp") {
			t.Errorf("%s on a page: %q", tool, got)
		}
	}
}
