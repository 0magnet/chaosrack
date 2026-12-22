//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// linkDocumentJS is a document of the elements added to it, which hold a
// value and take events as a browser's do: a range input keeps to its range,
// and a select to its options.
const linkDocumentJS = `
const els = new Map();
const add = (id, tag) => {
  const e = new EventTarget();
  e.id = id; e.tagName = tag;
  e.getAttribute = () => null;
  els.set(id, e);
  return e;
};
return {
  els,
  getElementById: (id) => els.get(id) || null,
  querySelector: () => null,
  querySelectorAll: () => [],
  input(id, value, checked) {
    const e = add(id, "INPUT");
    e.value = value; e.checked = checked;
    return e;
  },
  range(id, lo, hi, value) {
    const e = add(id, "INPUT");
    let v = value;
    Object.defineProperty(e, "value", {
      get: () => String(v),
      set: (s) => { const n = Number(s); v = Number.isFinite(n) ? Math.min(hi, Math.max(lo, n)) : (lo + hi) / 2; },
    });
    return e;
  },
  select(id, options, at) {
    const e = add(id, "SELECT");
    e.options = options.map((value) => ({value}));
    e.selectedIndex = at;
    Object.defineProperty(e, "value", {
      get: () => e.selectedIndex < 0 ? "" : options[e.selectedIndex],
      set: (s) => { e.selectedIndex = options.indexOf(String(s)); },
    });
    return e;
  },
};`

// linkDocument puts a document of linkDocumentJS's in for the test.
func linkDocument(t *testing.T) js.Value {
	t.Helper()
	d := js.Global().Get("Function").New(linkDocumentJS).Invoke()
	was := dom.Swap(d)
	place := js.Global().Get("location")
	js.Global().Set("location", map[string]any{"search": "", "hash": ""})
	t.Cleanup(func() { dom.Swap(was); js.Global().Set("location", place) })
	return d
}

// linkSelect is a selector of the panel's registry, linked under key.
func linkSelect(t *testing.T, d js.Value, id, key string, options []any, def string) *Control {
	t.Helper()
	was := builtControls
	t.Cleanup(func() { builtControls = was })
	c := &Control{sel: d.Call("select", id, options, 0), selDef: def, permaKey: key}
	builtControls = append(builtControls[:len(builtControls):len(builtControls)], c)
	return c
}

// A saved synth preset may have any name, and a link carries it whole: a
// space in it was lost, and an & ended it and set another control. A link
// written before names were escaped is read too.
func TestALinkCarriesASavedPresetsName(t *testing.T) {
	names := []any{"piano", "user:My Pad", "user:A&rx=1", "user:50%", "user:a+b", "user:%41", "user:Ünï"}
	c := linkSelect(t, linkDocument(t), "syn-preset", "yz", names, "piano")
	pe := &permalinkState{hashPinnedSpin: map[string]string{}}
	for _, name := range names[1:] {
		c.sel.Set("value", name)
		link := pe.serializeState()
		c.sel.Set("value", "piano")
		pe.applyStateFrom("#" + link)
		if got := c.sel.Get("value").String(); got != name || len(pe.hashPinnedSpin) > 0 {
			t.Errorf("%s restored %q from %s, pinning %v", name, got, link, pe.hashPinnedSpin)
		}
	}
	for link, want := range map[string]string{
		"yz=user:My%20Pad": "user:My Pad", "yz=user:My Pad": "user:My Pad",
		"yz=user:50%": "user:50%", "yz=user:a+b": "user:a+b", "yz=user:%41": "user:%41",
	} {
		c.sel.Set("value", "piano")
		pe.applyStateFrom("#lorenz&" + link)
		if got := c.sel.Get("value").String(); got != want {
			t.Errorf("%s restored %q, want %q", link, got, want)
		}
	}
}
