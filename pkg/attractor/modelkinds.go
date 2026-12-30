package attractor

import (
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// modelsOfEquations are the flows and the maps, wherever they stand in the
// selector: those written out one by one, then the published ones.
var modelsOfEquations = slices.Concat(modelFlows, namedFlowModels(), modelMaps, namedMapModels())

// modelSetKeys are the keys of a published set, which one position of the
// MODEL knob stands for, and of Sprott's A to S ("sprott").
func modelSetKeys(set string) (keys []string) {
	if set == "sprott" {
		for l := 'a'; l <= 's'; l++ {
			keys = append(keys, "sprott"+string(l))
		}
		return keys
	}
	for _, f := range dynamics.NamedFlows {
		if f.Set == set {
			keys = append(keys, f.Key)
		}
	}
	for _, m := range dynamics.NamedMaps {
		if m.Set == set {
			keys = append(keys, m.Key)
		}
	}
	return keys
}

// modelsPicked are the models listed names, in that order: a word is a model's
// key, or a + and the key of a set for all of the set.
func modelsPicked(listed string) (out []Model) {
	for _, word := range strings.Fields(listed) {
		keys := []string{word}
		if set, all := strings.CutPrefix(word, "+"); all {
			keys = modelSetKeys(set)
		}
		for _, key := range keys {
			if i := slices.IndexFunc(modelsOfEquations, func(m Model) bool { return m.Key == key }); i >= 0 {
				out = append(out, modelsOfEquations[i])
			}
		}
	}
	return out
}

// The flows and the maps by kind, which were two categories of 254 and 94
// models. modelkinds_test.go holds every one of them to one kind.
var (
	// The ones with a name of their own, and the one you type in yourself.
	modelsClassic = modelsPicked(`lorenz rossler chen lu +near lorenzmod2 shimizumorioka burkeshaw chenlee
		newtonleipnik dadras aizawa thomas halvorsen threescroll dequanli wangsun simone bouali xingyun deng custom`)
	// Found by trying equations out, those with no usual point of rest last.
	modelsSprott = modelsPicked(`sprott sprottmorph +sprott +vb +sl +short +m +le +ce +es +se +ne +ie wei +hidden`)
	// One equation for how fast an acceleration changes.
	modelsJerk = modelsPicked(`sprottjerk arneodo genesiotesi malasoma moorespiegel windmi +circuit +hj +nh`)
	modelsFour = modelsPicked(`hyperrossler hyperxu hyperlu +hyper hyperjerk +hyperjerks lorenz96 henonheiles`)
	// What someone built, or could, of parts.
	modelsCircuit = modelsPicked(`chua muthuswamychua colpitts pikovskyrabinovich anishchenko matsumoto cellneural squid +memristor`)
	modelsPhysics = modelsPicked(`duffing +driven lorenz84 rucklidge rabinovich rikitake gissinger stretchtwistfold
		stokesdrop gyro blochfeedback injectedlaser laserfeedback`)
	modelsLife = modelsPicked(`hindmarshrose neuronsadapting calcium +life finance`)
	modelsMaps = append(modelsPicked(`henon ikeda clifford dejong mira tinkerbell hopalong standardmap
		+onemap +bend +sine +fold +keep bifurcation poincare`), modelSymmetricIcon, modelSymmetricQuilt)
	// Figures made of themselves: thrown by dice, grown line by line, colored
	// by how long a number stays, and the solids of such a rule.
	modelsFractal = slices.Concat([]Model{modelPointFractal}, modelsPicked("flame"), []Model{
		modelFractalCurve, modelFractalTree, modelCirclePacking, modelDLACluster,
		modelKleinianGroups, modelMandelbrotLoop, modelEscape, modelBuddhabrot, modelLyapunovMap, modelKnobMap,
		modelMandelbulb, modelMandelbox, modelQuaternionJulia,
	})
)
