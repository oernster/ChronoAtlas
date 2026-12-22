package paint

import (
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"chronoatlas/internal/ui/layout"
	"chronoatlas/internal/ui/theme"
)

const signStroke = 6

type line = [][2]float64

// The outlines of the controls' signs.
var (
	calendar = []line{
		{{-27, -22}, {27, -22}, {27, 26}, {-27, 26}, {-27, -22}},
		{{-27, -6}, {27, -6}}, {{-13, -30}, {-13, -18}}, {{13, -30}, {13, -18}},
	}
	handle = line{{10, 10}, {28, 28}}
	two    = []line{
		{{-30, -24}, {-4, -24}, {-4, 24}, {-30, 24}, {-30, -24}},
		{{4, -24}, {30, -24}, {30, 24}, {4, 24}, {4, -24}},
	}
	ribbon = line{{-18, -28}, {18, -28}, {18, 28}, {0, 12}, {-18, 28}, {-18, -28}}
)

// navSign draws a control's sign in g, whose origin is the sign's centre.
func navSign(g canvas.Canvas, control int, marked bool) {
	switch control {
	case layout.NavYear:
		screens.Strokes(g, theme.Black, signStroke, calendar...)
	case layout.NavFind:
		const at, glass = -5, 23
		g.Ring(at, at, glass, signStroke, theme.Black)
		screens.Strokes(g, theme.Black, signStroke, handle)
	case layout.NavCompare:
		screens.Strokes(g, theme.Black, signStroke, two...)
	case layout.NavBookmarks:
		if marked {
			g.Polygon(ribbon, theme.Black)
		}
		screens.Strokes(g, theme.Black, signStroke, ribbon)
	}
}

// cross draws a cross about x, y, its arms reaching reach along each side.
func cross(c canvas.Canvas, x, y, reach float64) {
	const stroke = 9
	screens.Strokes(c, theme.Black, stroke, line{{x - reach, y - reach}, {x + reach, y + reach}}, line{{x + reach, y - reach}, {x - reach, y + reach}})
}
