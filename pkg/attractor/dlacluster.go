package attractor

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/dla"
)

// Clusters of specks that wander until they stick (pkg/dla).
var modelDLACluster = mathModel("dla", "DLA Cluster", soundFigureOf(newDLACluster), modelColors(3, 8), ModelOpening{Pose: [3]float64{20, 25, 0}, Links: true, Flat: "dla-dim"},
	modelDial("dla-seed", "seed", 0, dla.Seeds, []string{"dot", "line", "ring", "in"}),
	modelKnob("dla-grow", "grow", 8000, 10, dla.CountMax, 10),
	unswept(modelKnob("dla-feed", "feed", 0, 0, 1, 0.01)),
	modelKnob("dla-stick", "stick", 1, 0.1, 1, 0.01),
	modelKnob("dla-wind", "wind", 0, -1, 1, 0.01),
	modelKnob("dla-chance", "chance", 1, 1, 99, 1),
	modelDial("dla-color", "color", 0, []string{"time", "arm", "flow"}, nil),
	modelDial("dla-dim", "dim", 0, flatOrSolid, nil),
).reads("specks", "dimension")

// dlaCluster is one at a panel's knobs.
type dlaCluster struct {
	*dla.Growth
	*beamOnly
}

func newDLACluster() dlaCluster { return dlaCluster{dla.NewGrowth(), &beamOnly{}} }

func (c dlaCluster) Set(id string, v float32) bool {
	switch id {
	case "dla-seed":
		c.Of.Seed = min(max(knobInt(float64(v)), 0), len(dla.Seeds)-1)
	case "dla-grow":
		c.Grow = knobInt(float64(v))
	case "dla-feed":
		c.Feed = knobSteps(v)
	case "dla-stick":
		c.Of.Stick = knobSteps(v)
	case "dla-wind":
		c.Of.Wind = knobSteps(v)
	case "dla-chance":
		c.Of.Throw = knobInt(float64(v))
	case "dla-color":
		c.Color = knobInt(float64(v))
	case "dla-dim":
		c.Of.Space = v > 0.5
	default:
		return false
	}
	return true
}

func (c dlaCluster) Hear(signals [4][]float32, rate int) {
	c.Growth.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (c dlaCluster) FigureNext(dt float64) Figure { return c.figureNext(c, dt) }

// SeenFrom is the side it is seen from, for the far side of one in space to be dim.
func (c dlaCluster) SeenFrom(v beampath.View) { c.View = v }

// ReadoutTexts are how many specks there are, and the cluster's dimension.
func (c dlaCluster) ReadoutTexts() []string {
	return []string{strconv.Itoa(c.Count()), dimensionText(c.Dimension())}
}
