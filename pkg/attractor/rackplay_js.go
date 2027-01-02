//go:build js && wasm && !canvasonly

package attractor

import (
	"errors"
	"maps"
	"slices"
	"strings"

	sg "github.com/0magnet/audioprism-go/pkg/spectrogram"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/racklink"
)

// What the page offers an agent over the rack link (racklink.PagePlayer,
// pkg/rackmcp): the measures, the model's control, a permalink, a take.
var _ racklink.PagePlayer = inPageRack{}

// Measures is what the page hears and sees now, by the names a native
// rack's have (attractor.SoundMeasuresAdd). The sound is the rack's bus,
// left out while it has nothing.
func (inPageRack) Measures() map[string]float64 {
	out := map[string]float64{}
	if src := aud.activeAudioSource(); src.Ready() {
		l, r := make([]float32, sg.FFTSize), make([]float32, sg.FFTSize)
		src.TimeDomainStereo(l, r)
		sr := 24000
		if src.SampleRate() > 0 {
			sr = src.SampleRate()
		}
		SoundMeasuresAdd(out, l, r, sr)
	}
	CameraMeasuresAdd(out, cam.measures())
	tpanel.recent.MeasuresAdd(out)
	son.measuresAdd(out)
	return out
}

// ModelControl is the control that chooses the model: the model bay's
// selector, as a native rack has it, else the page's own mode-select.
func (inPageRack) ModelControl() string {
	for _, c := range rackControls() {
		if c.IsSelect && strings.HasPrefix(c.ID, "bay-") && strings.HasSuffix(c.ID, "-sel-all") {
			return c.ID
		}
	}
	return "mode-select"
}

// LinkLoad sets the page as a permalink says, the way the patch bank and
// the Presets put a stored view back (recallSerializedState), without the
// reload a link pasted into the address bar makes. Like that reload, every
// control the link does not carry goes back to its default, and reset names
// each one that moved. With merge only the link's keys are set. A key the
// page reads is applied and one it does not is skipped.
func (inPageRack) LinkLoad(link string, merge bool) (applied, skipped, reset []string, err error) {
	if i := strings.IndexByte(link, '#'); i >= 0 {
		link = link[i+1:]
	}
	link = strings.TrimPrefix(migrateHash("#"+link), "#")
	parts := strings.Split(link, "&")
	if parts[0] == "" || strings.Contains(parts[0], "=") {
		// No model: the keys are for the one on show.
		link = run.selectedMode + "&" + link
		if !opening.off {
			link += "&" + LinkOpening + "=1"
		}
		parts = append([]string{run.selectedMode}, parts...)
	}
	if gone, refused := recallRefusedMode(link, knownMode); refused {
		return nil, nil, nil, errors.New("the page has no model \"" + gone + "\"; nothing was changed")
	}
	before, mixBefore := controlValuesNow(), mixLinkValue()
	recallLink(link, !merge)
	applied = append(applied, "model="+parts[0])
	carried := map[string]bool{}
	for _, p := range parts[1:] {
		if p == "" {
			continue
		}
		k, _, _ := strings.Cut(p, "=")
		carried[k] = true
		if linkKeyTaken(k) {
			applied = append(applied, strings.Replace(p, "="+EffectLinkRemembered, "=", 1))
		} else {
			skipped = append(skipped, p+" (the page does not read this key)")
		}
	}
	if merge {
		return applied, skipped, []string{}, nil // what moved, moved with the model
	}
	return applied, skipped, linkResetOf(before, mixBefore, carried, parts[0]), nil
}

// controlValuesNow is every rack control's value by its id.
func controlValuesNow() map[string]string {
	out := map[string]string{}
	for _, c := range rackControls() {
		if el := dom.Doc.Call("getElementById", c.ID); el.Truthy() {
			out[c.ID] = controlValueOf(el)
		}
	}
	return out
}

// linkResetOf names the controls that moved from before without the link
// carrying them, sorted, and the Mixer's pins when they moved so.
func linkResetOf(before map[string]string, mixBefore string, carried map[string]bool, model string) []string {
	reset := []string{}
	keyOf := map[string]string{}
	effectSaid := slices.ContainsFunc(slices.Collect(maps.Keys(carried)), func(k string) bool { return effectSwitchKeys[k] != "" || effectLeadKeys[k] != "" })
	for _, c := range rackControls() {
		keyOf[c.ID] = c.PermaKey
	}
	after, sel := controlValuesNow(), (inPageRack{}).ModelControl()
	for id, v := range after {
		was, ok := before[id]
		if !ok || was == v || effectSaid && (EffectLead(id) || EffectName(id)) {
			continue
		}
		if k := keyOf[id]; (k != "" && carried[k]) || carried["p."+strings.TrimPrefix(id, model+"-")] || id == "mode-select" || id == sel || (id == "auto-rotate" && carried["rot"]) {
			continue
		}
		reset = append(reset, id)
	}
	slices.Sort(reset)
	if mixLinkValue() != mixBefore && !carried[LinkMixer] {
		reset = append(reset, "the Mixer's pins")
	}
	return reset
}

// linkKeyTaken reports whether applyStateFrom does something with a key.
func linkKeyTaken(key string) bool {
	switch key {
	case "rot", "drag", LinkVideoChannels, LinkVideoPassed, LinkInput, LinkCubeCamera, "pl", "station", "bk", "eq", "ar", "fr", "sk", LinkMixer, LinkOpening, LinkInsideOpening, LinkRadio, LinkMIDI, LinkLoop:
		return true
	case "q", "am":
		return false // read and ignored, from links of before
	}
	if isCustomLinkKey(key) || strings.HasPrefix(key, "vm.") || strings.HasPrefix(key, "m.") || slices.Contains(modelOutKeys, key) {
		return true
	}
	if suffix, ok := strings.CutPrefix(key, "p."); ok {
		return dom.Doc.Call("getElementById", run.selectedMode+"-"+suffix).Truthy() ||
			dom.Doc.Call("getElementById", suffix).Truthy()
	}
	for _, c := range slices.Concat(builtControls, insides.own.ctls) {
		if c.permaKey == key {
			return true
		}
	}
	for _, c := range permaCtls {
		if c.key == key {
			return dom.Doc.Call("getElementById", c.id).Truthy()
		}
	}
	return false
}

// RecordStart presses the Record module's RECORD.
func (inPageRack) RecordStart() error {
	if !dom.Doc.Call("getElementById", "rec-sw").Truthy() {
		return errors.New("the page has no Record module")
	}
	if checkedOn("rec-sw") {
		return errors.New("a take is already running")
	}
	setSwitch("rec-sw", true)
	return nil
}

// RecordStop presses STOP. The page's recorder finishes the take and the
// tab downloads it, as it does when STOP is clicked; nothing is sent back.
func (inPageRack) RecordStop() (string, error) {
	if !checkedOn("rec-sw") {
		return "", errors.New("no take is running")
	}
	ext := "webm"
	if recWantsGIF() {
		ext = "gif"
	}
	setSwitch("rec-sw", false)
	return "downloaded by the tab as chaosrack_<date>_<time>." + ext, nil
}
