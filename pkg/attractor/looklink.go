package attractor

import (
	"slices"
	"strings"
)

// A look is the rack's link without what is not the look's. To bring one, the link of
// the rack as it is now and the look's are compared, and only what differs is set: the
// rest of the rack plays on untouched.

// LookPart is which half of a look a link key belongs to.
type LookPart int

const (
	// LookPartPicture is the model's, its knobs' and the colors'.
	LookPartPicture LookPart = iota
	// LookPartSound is the sound sources', the Synth's, the Mixer's and the effects'.
	LookPartSound
	// LookPartRack is the panel's, the meters' and the clock's: no look changes it.
	LookPartRack
)

// The keys that no descriptor places, a space between two. The rest are the picture's.
const (
	lookSoundKeys = "ov ol mb mc rp gso rhl yol ysp mx station radio midi loop rlp rsh ms mr tml mv mdc mac msw"
	lookRackKeys  = "ivh inp hb rm vm in me mta cq ctg dc dh dp ld lft wfn wr ww mt"
	// What plays goes on under a look that says nothing of it.
	lookKeptKeys = "station radio midi loop"
)

// lookKeyParts are the parts of the keys that are known by name.
var lookKeyParts = func() map[string]LookPart {
	out := map[string]LookPart{}
	for i := range rackModules {
		m := &rackModules[i]
		part := lookSectionPart(m.Section)
		if m.Section == secInside {
			part = LookPartPicture // the Video's, in the last bay for the room there
		}
		for d := range m.Controls {
			if d.PermaKey != "" {
				out[d.PermaKey] = part
			}
		}
		for _, s := range m.Switches {
			if s.LinkKey != "" {
				out[s.LinkKey] = part
			}
		}
	}
	for k := range strings.FieldsSeq(lookSoundKeys) {
		out[k] = LookPartSound
	}
	for k := range strings.FieldsSeq(lookRackKeys) {
		out[k] = LookPartRack
	}
	return out
}()

func lookSectionPart(section string) LookPart {
	switch section {
	case secGen, secMod, secEffects:
		return LookPartSound
	case secConsole, secLooks, secRoom:
		return LookPartRack
	}
	return LookPartPicture
}

// LookPartOf is the part of a look that link key belongs to.
func LookPartOf(key string) LookPart {
	if part, ok := lookKeyParts[key]; ok {
		return part
	}
	// A parameter or a route is its control's, by its id whole.
	for _, kind := range []string{"p.", "m."} {
		if id, ok := strings.CutPrefix(key, kind); ok {
			if m := lookControlModule(id); m != nil {
				return lookSectionPart(m.Section)
			}
			return LookPartPicture
		}
	}
	if lookGeneratorKey(key) {
		return LookPartSound
	}
	return LookPartPicture
}

// lookGeneratorKey reports whether key is one of the generators' (g1f), of the scopes'
// inputs (si1a) or of the scopes' settings (s2v), which are made as the page is built.
func lookGeneratorKey(key string) bool {
	digit := func(at int) bool { return len(key) == at+2 && key[at] >= '1' && key[at] <= '4' }
	return strings.HasPrefix(key, "si") && digit(2) || (key != "" && (key[0] == 'g' || key[0] == 's')) && digit(1)
}

func lookControlModule(id string) *RackModule {
	for i := range rackModules {
		if rackModules[i].control(id) != nil {
			return &rackModules[i]
		}
	}
	return nil
}

// linkParts is a link's model, and its keys with their values in order.
func linkParts(link string) (model string, parts [][2]string) {
	fields := strings.Split(strings.TrimPrefix(link, "#"), "&")
	for _, f := range fields[1:] {
		if k, v, ok := strings.Cut(f, "="); ok && k != "" {
			parts = append(parts, [2]string{k, v})
		}
	}
	return fields[0], parts
}

func linkJoin(model string, parts [][2]string) string {
	var b strings.Builder
	b.WriteString(model)
	for _, p := range parts {
		b.WriteString("&" + p[0] + "=" + p[1])
	}
	return b.String()
}

// LookOf is link without what is not a look's.
func LookOf(link string) string {
	model, parts := linkParts(link)
	return linkJoin(model, slices.DeleteFunc(parts, func(p [2]string) bool { return LookPartOf(p[0]) == LookPartRack }))
}

// LookModel is the model of a look.
func LookModel(look string) string { model, _ := linkParts(look); return model }

// lookWhole reports whether key is one that a link settles by leaving it out too, so
// that a link laid over the rack has to have it however it is.
func lookWhole(key string) bool {
	switch key {
	case "rot", "eq", LinkCubeCamera, "ivx", "ivy", "ivz", LinkInsideOpening, LinkGridCells, LinkGridFocus, LinkMutateSheet, LinkGridShared, LinkGridFocusOld:
		return true
	}
	return isCustomLinkKey(key)
}

// lookNothing is a part of a link that says nothing (a pose older links had). A link of
// a model alone opens it in its opening view, which not every look has.
var lookNothing = [2]string{"q", "0"}

// LookChange is what brings one part of the rack, whose link is now, to look: a link to
// lay over it, and the keys to put back to their defaults because the look says nothing
// of them. settled is that there is nothing to do. For the picture the rack has to have
// the look's model already.
func LookChange(now, look string, part LookPart) (link string, gone []string, settled bool) {
	model, have := linkParts(insideLink(now))
	_, want := linkParts(insideLink(look))
	held := make(map[string]string, len(have))
	for _, p := range have {
		held[p[0]] = p[1]
	}
	settled = true
	var out [][2]string
	named := map[string]bool{}
	for _, p := range want {
		if p[0] == LinkOpening || named[p[0]] || LookPartOf(p[0]) != part {
			continue
		}
		named[p[0]] = true
		v, had := held[p[0]]
		same := had && v == p[1]
		// A pose comes back in fewer digits than it was written with.
		if !same && p[0] != "rot" {
			settled = false
		}
		if !same || lookWhole(p[0]) {
			out = append(out, p)
		}
	}
	for _, p := range have {
		k := p[0]
		if k == LinkOpening || named[k] || LookPartOf(k) != part || LookKept(k) {
			continue
		}
		gone, settled = append(gone, k), false
	}
	if part == LookPartPicture {
		opens := LinkOpens(look)
		settled = settled && opens == LinkOpens(now)
		if opens {
			out = append(out, [2]string{LinkOpening, "1"})
		} else {
			out = append(out, lookNothing)
		}
	}
	return linkJoin(model, out), gone, settled
}

// LookKept reports whether what link key carries goes on under a look that says nothing of
// it.
func LookKept(key string) bool { return slices.Contains(strings.Fields(lookKeptKeys), key) }

// lookHomedModels are the models whose knobs work on any model too, in modules of their
// own: the section's plane, the Turtle's weight, the water and the spectrogram.
var lookHomedModels = []string{"poincare", "turtle", "water", "spectrogram"}

// LookParams are the parameters that a look of model settles: the model's own, and those
// of the modules that work on any model.
func LookParams(model string) (out []string) {
	for _, m := range append([]string{model}, lookHomedModels...) {
		for _, p := range modelKnobsAll(m) {
			if !slices.Contains(out, p.ID) {
				out = append(out, p.ID)
			}
		}
	}
	return out
}

// LookParamKey is the link key of parameter id with model on.
func LookParamKey(model, id string) string { return "p." + strings.TrimPrefix(id, model+"-") }
