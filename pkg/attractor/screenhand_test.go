package attractor

import (
	"math"
	"testing"
)

// A drag on the Video bay's screen turns the model there about that picture's own axes,
// and one that begins at its rim rolls it, whatever the Video Cube has on its faces.
func TestAHandOnTheTVTurnsTheModelAsShown(t *testing.T) {
	outer := TurnOf([3]float64{0.4, 2.5, -0.3})
	for _, racked := range []bool{true, false} {
		for _, shows := range []int{VideoCubeSame, VideoCubeWindow, VideoCubeCameras} {
			for _, rim := range []bool{false, true} {
				v := InsideView{Angles: [3]float64{20, 150, -40}, Size: 100, ByRack: racked}
				const wide, high = float64(InsideWide), InsideHigh + 20.
				x, y, want := wide/2+1, high/2-1, TurnOf([3]float64{0, 0.3, 0})
				box := [4]float64{0, 10, InsideWide, InsideHigh}
				if shows == VideoCubeCameras {
					y = high / 4 // the second camera's
					box = [4]float64{InsideWide / 3., 10, InsideWide / 3., InsideHigh / 2.}
				}
				if rim {
					x, y = box[0]+box[2]/2, box[1]+5
				}
				var hand TVHand
				if !hand.Begin(v, shows, VideoSolid{}, x, y, wide, high) {
					t.Fatal("the picture is not there")
				}
				face := 0
				if shows == VideoCubeCameras {
					face = 1
				}
				seen := func(v InsideView) Turn {
					return tvSight(shows, VideoSolid{}, face, outer).After(v.Turn("globe", outer))
				}
				was := seen(v)
				toX, toY := x+15, y
				if rim {
					r := box[1] + box[3]/2 - y
					toX, toY = x+r*math.Sin(0.3), box[1]+box[3]/2-r*math.Cos(0.3)
					want = TurnOf([3]float64{0, 0, -0.3})
				}
				v.Angles = hand.Turned(v, "globe", outer, shows, VideoSolid{}, toX, toY)
				p := [3]float64{0.1, 0.6, -0.2}
				if got, want := seen(v).Of(p), want.Of(was.Of(p)); !insideNear(got, want) {
					t.Errorf("by the rack %v, faces %d, rim %v: it is at %v, want %v", racked, shows, rim, got, want)
				}
			}
		}
	}
	var hand TVHand
	if hand.Begin(InsideView{}, VideoCubeSame, VideoSolid{}, InsideWide/2, 5, InsideWide, InsideHigh+20) {
		t.Error("the dark above the picture takes the hand")
	}
}

func TestAHandOnAMonitor(t *testing.T) {
	var m MonitorHand
	// A scene 1000 by 500 of which the right half is seen, on a screen 250 by 300.
	part, size := [4]float64{500, 0, 500, 500}, [2]float64{1000, 500}
	if x, y, ok := m.Begin(125, 150, 250, 300, part, size); !ok || x != 750 || y != 250 {
		t.Errorf("the middle is at %v, %v", x, y)
	}
	if x, y := m.Moved(135, 150); x != 750+10*screenHandGain || y != 250 {
		t.Errorf("ten on is at %v, %v", x, y)
	}
	if _, _, ok := m.Begin(125, 10, 250, 300, part, size); ok {
		t.Error("the dark above the picture takes the hand")
	}
	if _, _, ok := m.Begin(125, 150, 0, 300, part, size); ok {
		t.Error("a screen of no width takes the hand")
	}
}

func TestWhatAMonitorTurns(t *testing.T) {
	for _, c := range []struct {
		shown, inside, layer string
		want                 ScreenTurns
	}{
		{"globe", "", InsideLayerOuter, ScreenTurnsModel},
		{"video", "", InsideLayerOuter, ScreenTurnsNothing},
		{"video", "globe", InsideLayerOuter, ScreenTurnsInside},
		{"video", "spectrogram", InsideLayerInner, ScreenTurnsNothing},
		{"videocube", "globe", InsideLayerOuter, ScreenTurnsModel},
		{"videocube", "globe", InsideLayerInner, ScreenTurnsInside},
		{"videocube", "spectrogram", InsideLayerInner, ScreenTurnsNothing},
		{"terminal", "", InsideLayerOuter, ScreenTurnsNothing},
		{"", "", InsideLayerOuter, ScreenTurnsNothing},
	} {
		if got := MonitorTurns(c.shown, c.inside, c.layer); got != c.want {
			t.Errorf("%+v turns %v", c, got)
		}
	}
	if TVTurns("") != ScreenTurnsNothing || TVTurns("spectrogram") != ScreenTurnsNothing || TVTurns("globe") != ScreenTurnsInside {
		t.Error("the TV turns the wrong thing")
	}
}
