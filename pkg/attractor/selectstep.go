package attractor

// The values that the + 0 − buttons of a selector set it to: not positions of
// its list, but which way to turn it. A rack without the page reads them off the
// buttons (rackhost, matrixpic.go).
const (
	SelectNext     = "@next"
	SelectHome     = "@home"  // its default
	SelectFirst    = "@first" // the first under its heading
	SelectPrevious = "@previous"
	SelectPage     = "@page" // no position: the next page of the model bank
)
