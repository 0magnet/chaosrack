package attractor

import (
	"strings"
	"testing"
)

// The rack is not always the whole page. On magnetosphere.net it is the
// backdrop of a store whose sections are plain anchors, and it used to
// overwrite the fragment with its own state a moment after boot — so every
// shared link to #about landed on the globe, and the section never appeared
// because the CSS that reveals it keys on :target.
//
// This is the rule that decides whether the address bar is ours to write.
func TestIsAppHashTellsAPermalinkFromAnAnchor(t *testing.T) {
	for _, c := range []struct {
		hash string
		want bool
		why  string
	}{
		// Ours: a mode token and at least one key=value pair.
		{"#lorenz&ry=0.1", true, "a plain permalink"},
		{"lorenz&ry=0.1", true, "the same without the leading #"},
		{"#globe&ry=0.1&rx=2", true, "several parameters"},
		{"#terminal&x=1", true, "a mode that is not a model"},

		// Not ours: somebody else's anchor.
		{"#about", false, "a store section"},
		{"#links", false, "a store section"},
		{"#policy", false, "a store section"},
		{"#home", false, "a store section"},
		{"#cat-resistor", false, "a category anchor, hyphen and all"},
		{"", false, "no fragment at all"},
		{"#", false, "an empty fragment"},

		// The boundary. A bare model name is the rack's own link to a model at
		// its defaults, which it writes itself; a bare word that is no model is
		// somebody else's.
		{"#lorenz", true, "a model at its defaults, as the rack writes it"},
		{"#waterfall", true, "the same for an audio model"},
		{"#lorenzo", false, "a word that is no model"},
	} {
		if got := isAppHash(c.hash); got != c.want {
			t.Errorf("isAppHash(%q) = %v, want %v — %s", c.hash, got, c.want, c.why)
		}
	}
}

// A link to a model that was folded into another opens that model, set to be
// it, and keeps everything else it carried.
func TestALinkToAFoldedModelOpensWhatItIsNow(t *testing.T) {
	for in, want := range map[string]string{
		"#cube":                     "#polyhedron&p.p=4&p.q=3",
		"#icosahedron&rot=1,2,3":    "#polyhedron&p.p=3&p.q=5&rot=1,2,3",
		"#dodecahedron&p.poly-op=2": "#polyhedron&p.p=5&p.q=3&p.op=2",
		"#sphere&p.slices=24&p.stacks=9&p.r=2&ar=0": "#globe&p.lat=0&p.lon=24&ar=0",
		"#lorenz&p.s=10": "#lorenz&p.s=10",
		// The tube was solid when links did not say what it looks like.
		"#soundtube&yz=tri":             "#soundtube&yz=tri&p.look=1",
		"soundtube&op=1&p.win=8":        "soundtube&op=1&p.win=8&p.look=1",
		"#soundtube&yz=tri&p.look=0":    "#soundtube&yz=tri&p.look=0",
		"#soundtube&p.soundtube-look=0": "#soundtube&p.soundtube-look=0",
		"#soundtube":                    "#soundtube",
		"#about":                        "#about",
		// The wobbulator was a model, with FX on as it opened.
		"#fvf":                         "#spectrogram&fvx=1",
		"fvf":                          "spectrogram&fvx=1",
		"#fvf&fvx=0&ar=1":              "#spectrogram&fvx=0&ar=1",
		"#fvf&fvw=2&fvm=1&bd=takens":   "#spectrogram&fvw=2&fvm=1&bd=takens&fvx=1",
		"#fvf&p.gain=2&p.mix=0.5&op=1": "#spectrogram&p.fvf-gain=2&p.fvf-mix=0.5&op=1&fvx=1",
		"#fvf&m.fmin=L~1~0.4&z=2":      "#spectrogram&m.fvf-fmin=L~1~0.4&z=2&fvx=1",
		"#fvf&p.fvf-duty=0.3":          "#spectrogram&p.fvf-duty=0.3&fvx=1",
		"":                             "",
	} {
		if got := migrateHash(in); got != want {
			t.Errorf("migrateHash(%q) = %q, want %q", in, got, want)
		}
	}
	// Every folded model lands on a model that exists.
	for from, to := range foldedModes {
		if m, _, _ := strings.Cut(to, "&"); !knownMode(m) {
			t.Errorf("%s folds into %q, which is not a model", from, m)
		}
		if knownMode(from) {
			t.Errorf("%s is folded but still a model of its own", from)
		}
	}
}

// A link is text anybody can write, and ParseFloat reads "NaN" and "Inf" as
// numbers with no error. Either one in a pose reached the model matrix and
// left a blank scene.
func TestLinkFloatRefusesWhatIsNotAFiniteNumber(t *testing.T) {
	for _, s := range []string{"NaN", "nan", "Inf", "+Inf", "-inf", "Infinity", "1e999", "", "abc", "1,5"} {
		if v, ok := linkFloat(s); ok {
			t.Errorf("linkFloat(%q) = %v, taken as a number", s, v)
		}
	}
	for s, want := range map[string]float64{"1.5": 1.5, "-0.25": -0.25, "1e3": 1000, "0": 0} {
		if v, ok := linkFloat(s); !ok || v != want {
			t.Errorf("linkFloat(%q) = %v, %v; want %v", s, v, ok, want)
		}
	}
}

// A link's text is what was escaped, a plus among it, and a link cut inside
// an escape is read as it is written.
func TestLinkTextUnescape(t *testing.T) {
	for in, want := range map[string]string{
		"10*(y-x)": "10*(y-x)", "a+b": "a+b", "a%2Bb%3Bc": "a+b;c", "My%20Pad": "My Pad",
		"y%2": "y%2", "50%": "50%", "%zz": "%zz",
	} {
		if got := LinkTextUnescape(in); got != want {
			t.Errorf("%q read as %q, want %q", in, got, want)
		}
	}
}

// A link that gives a pose holds it, unless it says what auto-rotate is.
func TestALinkWithAPoseHoldsItStill(t *testing.T) {
	for link, want := range map[string]bool{
		"#harmony&rot=20,30,0":         true,
		"#harmony&rot=0,0,0&lw=2":      true,
		"#harmony&ar=1&rot=20,30,0":    false,
		"#harmony&rot=20,30,0&ar=0":    false, // ar=0 itself does it
		"#harmony":                     false,
		"#harmony&rot=20,30":           false,
		"#harmony&rot=NaN,0,0":         false,
		"#harmony&p.harmony-rot=1,2,3": false,
	} {
		if got := LinkPoseStill(link); got != want {
			t.Errorf("LinkPoseStill(%q) = %v, want %v", link, got, want)
		}
	}
}
