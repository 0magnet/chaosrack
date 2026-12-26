package rackhost

import (
	"math"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// shapeRack is a rack with link's Custom model, drawn once.
func shapeRack(t *testing.T, link string) *Offline {
	t.Helper()
	o, err := NewOffline(30)
	if err != nil {
		t.Fatal(err)
	}
	if _, skipped, _, err := o.LinkLoad(link, false); err != nil || len(skipped) > 0 {
		t.Fatalf("%s: skipped %v, %v", link, skipped, err)
	}
	framesFor(t, o, 0.1)
	return o
}

// A shape comes in a link, holds still, and is framed once: a new equation is
// another shape, and a knob is not.
func TestCustomShapeInALink(t *testing.T) {
	const torus = "custom&csh=1&cua=0&cub=3&cnl=10&eq=(R%2Br*cos(v))*cos(u);(R%2Br*cos(v))*sin(u);r*sin(v)&cp.R=2&cp.r=0.5"
	o := shapeRack(t, torus)
	r := o.r
	if r.custom.Kind() != attractor.CustomShape || r.value(attractor.CustomKindID) != "3" || r.value("custom-u-to") != "3" ||
		r.value("custom-net-lines") != "10" || r.value("custom-R") != "2" {
		t.Fatalf("kind %s, u to %s, lines %s, R %s", r.value(attractor.CustomKindID), r.value("custom-u-to"), r.value("custom-net-lines"), r.value("custom-R"))
	}
	if v := r.number("custom-v-to"); math.Abs(v-2*math.Pi) > 1e-6 {
		t.Errorf("v goes to %g by itself", v)
	}
	far, first := 0.0, r.scene.fig.Points
	for _, p := range first {
		far = max(far, math.Hypot(p[0], p[1]))
	}
	if math.Abs(far-2.5) > 1e-3 || r.scene.fig.Kind != attractor.FigureLines {
		t.Errorf("the torus reaches %g", far)
	}
	scale, mid := viewOf(o)
	framesFor(t, o, 0.5)
	if &first[0] != &r.scene.fig.Points[0] {
		t.Error("it is drawn again while nothing changes")
	}
	for id, v := range map[string]string{"custom-r": "1.5", "custom-u-to": "6.28", "custom-net-lines": "30"} {
		n := len(r.scene.fig.Points)
		set(t, r, id, v)
		framesFor(t, o, 0.1)
		if now, at := viewOf(o); now != scale || at != mid {
			t.Errorf("%s moved the view", id)
		}
		if id == "custom-net-lines" && len(r.scene.fig.Points) == n {
			t.Error("lines draws no more of them")
		}
	}
	set(t, r, "custom-eq-0", "9*cos(u)")
	framesFor(t, o, 0.1)
	if now, _ := viewOf(o); now == scale {
		t.Error("another equation is not framed anew")
	}
	set(t, r, "custom-eq-0", "x*u")
	if _, err := r.customFigure(); err == nil || !strings.Contains(err.Error(), "no x in a shape") {
		t.Errorf("x in a shape: %v", err)
	}
}

// KIND and the head's switches are one setting, and a link from before there
// were shapes has u and v for its constants.
func TestCustomKindSelector(t *testing.T) {
	o := shapeRack(t, "custom&eq=u*(y-x);v*x-y-x*z;x*y-2.7*z&cp.u=10&cp.v=28&cdt=0.005&crk=1")
	r := o.r
	if r.value("custom-u") != "10" || r.value("custom-v") != "28" || r.custom.Kind() != attractor.CustomFlow {
		t.Errorf("u %s and v %s in kind %d", r.value("custom-u"), r.value("custom-v"), r.custom.Kind())
	}
	stands := func(kind, iter, surf string) {
		t.Helper()
		if k, i, s := r.value(attractor.CustomKindID), r.value("model-sw-0"), r.value("model-sw-1"); k != kind || i != iter || s != surf {
			t.Errorf("kind %s, iter %s, surf %s, want %s, %s, %s", k, i, s, kind, iter, surf)
		}
	}
	set(t, r, attractor.CustomKindID, "1")
	stands("1", "1", "0")
	set(t, r, "model-sw-1", "1")
	stands("2", "0", "1")
	set(t, r, attractor.CustomKindID, "3")
	stands("3", "0", "0")
	set(t, r, "model-sw-0", "1")
	stands("1", "1", "0")
	set(t, r, "model-sw-0", "0")
	stands("0", "0", "0")
}

// Turned by hand, KIND brings the new kind's example with its constants, and finds
// what was typed again.
func TestCustomKindBringsItsOwnText(t *testing.T) {
	o, err := NewOffline(30)
	if err != nil {
		t.Fatal(err)
	}
	r := o.r
	set(t, r, r.selector, "custom")
	framesFor(t, o, 0.2)
	flow := r.value("custom-eq-0")
	for _, kind := range []string{"1", "2", "3"} {
		set(t, r, attractor.CustomKindID, kind)
		framesFor(t, o, 0.2)
		if len(r.scene.fig.Points) < 1000 || r.value("custom-eq-0") != r.custom.Equation(0) || r.value("custom-eq-0") == flow {
			t.Errorf("kind %s draws %d points of %q", kind, len(r.scene.fig.Points), r.value("custom-eq-0"))
		}
	}
	if a, v := r.value("custom-R"), r.value("custom-r"); a != "1" || v != "0.35" {
		t.Errorf("R is %s and r %s", a, v)
	}
	set(t, r, "custom-r", "0.5")
	set(t, r, "custom-eq-2", "r*sin(v)")
	set(t, r, "model-sw-0", "1")
	if a := r.value("custom-a"); a != "-1.4" {
		t.Errorf("a is %s", a)
	}
	set(t, r, "model-sw-1", "1") // the surface's own a
	if a := r.value("custom-a"); a != "1" {
		t.Errorf("a is %s", a)
	}
	set(t, r, attractor.CustomKindID, "3")
	framesFor(t, o, 0.1)
	if eq, v := r.value("custom-eq-2"), r.value("custom-r"); eq != "r*sin(v)" || v != "0.5" {
		t.Errorf("the shape typed is %q with r %s", eq, v)
	}
	set(t, r, attractor.CustomKindID, "0")
	framesFor(t, o, 0.1)
	if v, rho := r.value("custom-eq-0"), r.value("custom-rho"); v != flow || rho != "28" {
		t.Errorf("the flow is %q with rho %s", v, rho)
	}
}
