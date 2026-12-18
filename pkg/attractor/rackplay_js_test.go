//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/json"
	"strings"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/racklink"
)

// playDoc is a document of the elements named, which also answers
// querySelectorAll with nothing.
func playDoc(t *testing.T, byID map[string]js.Value) {
	t.Helper()
	d := fakeDoc(byID)
	d.Set("querySelectorAll", js.FuncOf(func(js.Value, []js.Value) any {
		return js.Global().Get("Array").New()
	}))
	prev := dom.Swap(d)
	t.Cleanup(func() { dom.Swap(prev) })
}

// fakeSwitch is a checkbox that takes the events a switch is sent.
func fakeSwitch() js.Value {
	sw := js.Global().Get("Object").New()
	sw.Set("checked", false)
	sw.Set("dispatchEvent", js.FuncOf(func(js.Value, []js.Value) any { return true }))
	return sw
}

// playAsk is one call of the agent's to the page, through the link's Answer.
func playAsk(t *testing.T, op, args string) racklink.Response {
	t.Helper()
	req := `{"id":3,"op":"` + op + `"`
	if args != "" {
		req += `,"args":` + args
	}
	var r racklink.Response
	if err := json.Unmarshal(racklink.Answer(inPageRack{}, []byte(req+"}")), &r); err != nil {
		t.Fatal(err)
	}
	if r.ID != 3 {
		t.Fatalf("%s answered id %d", op, r.ID)
	}
	return r
}

func TestPageAnswersItsMeasures(t *testing.T) {
	playDoc(t, map[string]js.Value{})
	r := playAsk(t, racklink.OpMeasures, "")
	if r.Err != "" {
		t.Fatal(r.Err)
	}
	var m map[string]float64
	if err := json.Unmarshal(r.OK, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"camera/brightness", "camera/motion", "camera/x", "camera/y"} {
		if v, ok := m[k]; !ok || v < 0 || v > 1 {
			t.Fatalf("%s is %v in %v", k, v, m)
		}
	}
}

func TestPageAnswersItsModelControl(t *testing.T) {
	playDoc(t, map[string]js.Value{})
	r := playAsk(t, racklink.OpModelControl, "")
	var id string
	if err := json.Unmarshal(r.OK, &id); err != nil || r.Err != "" {
		t.Fatalf("%s %v %s", r.OK, err, r.Err)
	}
	if id == "" {
		t.Fatal("no model control")
	}
}

func TestPageRecordsATake(t *testing.T) {
	playDoc(t, map[string]js.Value{})
	if r := playAsk(t, racklink.OpRecordStart, ""); !strings.Contains(r.Err, "no Record module") {
		t.Fatalf("with no Record module, start said %q", r.Err)
	}
	sw := fakeSwitch()
	playDoc(t, map[string]js.Value{"rec-sw": sw})
	if r := playAsk(t, racklink.OpRecordStop, ""); r.Err == "" {
		t.Fatal("stop with no take running said nothing")
	}
	if r := playAsk(t, racklink.OpRecordStart, ""); r.Err != "" || !sw.Get("checked").Bool() {
		t.Fatalf("start: %q, switch %v", r.Err, sw.Get("checked"))
	}
	if r := playAsk(t, racklink.OpRecordStart, ""); r.Err == "" {
		t.Fatal("a second start said nothing")
	}
	r := playAsk(t, racklink.OpRecordStop, "")
	if r.Err != "" || sw.Get("checked").Bool() || !strings.Contains(string(r.OK), ".webm") {
		t.Fatalf("stop: %s %q, switch %v", r.OK, r.Err, sw.Get("checked"))
	}
}

// A link to a model this build does not have changes nothing and says so,
// before anything is reset.
func TestPageRefusesALinkToAnUnknownModel(t *testing.T) {
	playDoc(t, map[string]js.Value{})
	r := playAsk(t, racklink.OpLinkLoad, `{"link":"https://chaosrack.magnetosphere.net/#nosuchmodel&z=2"}`)
	if !strings.Contains(r.Err, `no model "nosuchmodel"`) {
		t.Fatalf("answered %s %q", r.OK, r.Err)
	}
}

func TestPageSaysWhichLinkKeysItReads(t *testing.T) {
	playDoc(t, map[string]js.Value{"bg-visual": js.Global().Get("Object").New()})
	for key, taken := range map[string]bool{"rot": true, "mx": true, "bd": true, "cp.a": true, "q": false, "nonsense": false, "p.nothing": false} {
		if got := linkKeyTaken(key); got != taken {
			t.Errorf("%s taken %v, want %v", key, got, taken)
		}
	}
}
