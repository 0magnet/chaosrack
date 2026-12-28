package canvasrack

import "testing"

type keptSettings map[string]string

func (k keptSettings) Load(key string) (string, bool) { v, ok := k[key]; return v, ok }
func (k keptSettings) Save(key, value string)         { k[key] = value }

// A link wins over the settings kept from the last visit, and an empty one
// leaves them.
func TestALinkIsSetOverTheKeptSettings(t *testing.T) {
	r, err := New(nil, keptSettings{settingsKey: `{"mode-select":"globe","syn-scal":"1"}`})
	if err != nil {
		t.Fatal(err)
	}
	model := func() string { return r.settingsNow()[r.rack.ModelControl()] }
	if _, err := r.LinkLoad("#"); err != nil || model() != "globe" {
		t.Fatalf("after no link the model is %q, err %v", model(), err)
	}
	skipped, err := r.LinkLoad("https://example.org/canvas/#lorenz&p.loop=3&yz=piano&yby=bell")
	if err != nil || len(skipped) > 0 {
		t.Fatalf("skipped %v, err %v", skipped, err)
	}
	cs, err := r.rack.Controls()
	if err != nil {
		t.Fatal(err)
	}
	now := map[string]string{}
	for _, c := range cs {
		now[c.ID] = c.Value
	}
	for id, want := range map[string]string{r.rack.ModelControl(): "lorenz", "lorenz-loop": "3", "syn-body": "bell"} {
		if now[id] != want {
			t.Errorf("%s is %q, not %q", id, now[id], want)
		}
	}
	if _, err := r.LinkLoad("#nosuchmodel"); err == nil {
		t.Error("a link to no model said nothing")
	}
	if model() != "lorenz" {
		t.Errorf("a link to no model left %q", model())
	}
}
