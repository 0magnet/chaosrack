package scene

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// Playlist is a set of scenes as a link gives it: where each scene is, how
// long each plays and crosses into the next, and how the picture crosses.
type Playlist struct {
	URLs []string
	// Each is the seconds each scene plays, fades included, 0 for its own
	// loop or track. Crossfade is the seconds each crosses into the next.
	Each, Crossfade float64
	Transition      scenekit.Transition
}

// PlaylistParse reads a playlist from a link's values: scenes is a list of
// URLs separated by commas, and each, crossfade and transition are as
// render's flags take them. An empty value takes render's default.
func PlaylistParse(scenes, each, crossfade, transition string) (Playlist, error) {
	var pl Playlist
	for u := range strings.SplitSeq(scenes, ",") {
		if u = strings.TrimSpace(u); u != "" {
			pl.URLs = append(pl.URLs, u)
		}
	}
	seconds := func(name, v string, def float64) (float64, error) {
		if v = strings.TrimSpace(v); v == "" {
			return def, nil
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 || math.IsInf(f, 0) || math.IsNaN(f) {
			return 0, fmt.Errorf("%s=%q is not a number of seconds", name, v)
		}
		return f, nil
	}
	var err error
	if pl.Each, err = seconds("each", each, 0); err != nil {
		return Playlist{}, err
	}
	if pl.Crossfade, err = seconds("crossfade", crossfade, SetCrossfadeDefault); err != nil {
		return Playlist{}, err
	}
	if strings.TrimSpace(transition) != "" {
		if pl.Transition, err = TransitionParse(transition); err != nil {
			return Playlist{}, err
		}
	}
	return pl, nil
}

// SetTransitionStep is the first step of tr, the picture's crossing from
// one scene of a set to the next, its defaults filled in. Two scenes share
// no numbers to morph, so a morph dissolves.
func SetTransitionStep(tr scenekit.Transition) (TransitionStep, error) {
	if tr.Kind == scenekit.TransitionMorph {
		tr.Kind = scenekit.TransitionDissolve
	}
	full, err := TransitionOf(&tr)
	if err != nil {
		return TransitionStep{}, err
	}
	return TransitionStepOf(full)
}

// ControlParse reads a scene control's setting as render's --control
// takes it, name=value, where value is a number or one of a choice's
// options. controls are the scene's own, from its plan.
func ControlParse(controls []scenekit.Control, spec string) (name string, v float64, err error) {
	name, val, ok := strings.Cut(spec, "=")
	if !ok {
		return "", 0, fmt.Errorf("control %q is not name=value", spec)
	}
	name, val = strings.TrimSpace(name), strings.TrimSpace(val)
	for _, c := range controls {
		if c.Name == name && c.Type == scenekit.ControlChoice {
			if i := slices.Index(c.Options, val); i >= 0 {
				return name, float64(i), nil
			}
		}
	}
	v, err = strconv.ParseFloat(val, 64)
	if err != nil {
		return name, 0, fmt.Errorf("control %s: %q is not a number or one of its choices", name, val)
	}
	return name, v, nil
}
