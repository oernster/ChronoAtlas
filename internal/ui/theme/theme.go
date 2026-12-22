// Package theme is where the atlas's colours live: the shared module's, with
// the greys of the map. Only pure hues are used beside them, since a muted
// shade reads as grey on the panel (NFR-COLOUR-001).
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"

	"chronoatlas/internal/domain"
)

// The page's ground and its ink, the timeline's marker and the greys: land
// with nothing recorded, the line of a coast and a button that does nothing.
var (
	White  = shared.White
	Black  = shared.Black
	Marker = shared.Red

	Land  = color.RGBA{0xdd, 0xdd, 0xdd, 0xff}
	Coast = color.RGBA{0x88, 0x88, 0x88, 0xff}
	Idle  = color.RGBA{0xaa, 0xaa, 0xaa, 0xff}
)

var hues = [domain.Hues]color.RGBA{shared.Red, shared.Orange, shared.Yellow, shared.Green, shared.Cyan, shared.Blue, shared.Purple}

// Hue is the colour of number i that states are filled with (FR-003).
func Hue(i int) color.RGBA { return hues[i] }
