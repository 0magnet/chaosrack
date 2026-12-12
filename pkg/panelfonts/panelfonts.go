// Package panelfonts holds the panel's typefaces, as the page serves them
// (WOFF2), for the page and for the front ends that draw the panel
// themselves. All are under the SIL Open Font License 1.1 (OFL.txt).
package panelfonts

import _ "embed" // for the //go:embed directives below

// DSEG7 is DSEG7 Classic Bold, the LED displays' seven segments.
//
//go:embed dseg7.woff2
var DSEG7 []byte

// B612Regular is B612 Mono, the panel's body text.
//
//go:embed b612-400.woff2
var B612Regular []byte

// B612Bold is B612 Mono Bold.
//
//go:embed b612-700.woff2
var B612Bold []byte

// ChakraPetch is Chakra Petch SemiBold, the modules' titles and the cells'
// labels: Google Fonts' Latin subset (U+0000-00FF, the arrows and the
// general punctuation), which holds every letter the panel prints.
//
//go:embed chakra-600.woff2
var ChakraPetch []byte

// ChakraPetchBold is Chakra Petch Bold, the knobs' caps and the trio
// lamps, in the same subset.
//
//go:embed chakra-700.woff2
var ChakraPetchBold []byte
