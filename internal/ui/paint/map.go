package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/plot"

	"inkepoch/internal/application"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/theme"
)

// Widths of the map's lines (FR-001, FR-016).
const (
	coastWidth  = 2
	borderWidth = 3
	chosenWidth = 11
)

// chart draws the map of m in pn: the land, the states with the largest at
// the back, the lakes, the names, then the mark of the place tapped
// (FR-001 to FR-004, FR-016). It writes no name in keep.
func (p *Painter) chart(c canvas.Canvas, pn layout.Panel, m application.Map, keep []image.Rectangle) {
	coasts := [][]int{p.atlas.Land, p.atlas.Lakes}
	shapes := make([]plot.Shape, len(coasts)+len(m.Records))
	canvas.Together(len(shapes), func(i int) {
		if i >= len(coasts) {
			shapes[i] = plot.Trace(p.atlas.Rings, p.atlas.Records[m.Records[i-len(coasts)]].Rings, m.Frame, pn.Map.Min)
			return
		}
		shapes[i] = plot.Trace(p.atlas.Rings, coasts[i], m.Frame, pn.Map.Min)
	})
	land, lakes, states := shapes[0], shapes[1], shapes[len(coasts):]

	bands := plot.Bands(c.Img, pn.Map)
	widest := make([][]plot.Run, len(bands))
	room := nameRoom(pn)
	canvas.Together(len(bands), func(i int) {
		b := bands[i]
		b.Fill(land, theme.Land, image.Rectangle{})
		b.Outline(land, coastWidth)
		b.Paint(theme.Coast)
		widest[i] = make([]plot.Run, len(states))
		for j, s := range states {
			widest[i][j] = b.Fill(s, theme.Hue(p.atlas.States[p.atlas.Records[m.Records[j]].State].Hue), room)
			b.Outline(s, borderWidth)
		}
		b.Paint(theme.Black)
		b.Fill(lakes, theme.White, image.Rectangle{})
		b.Outline(lakes, coastWidth)
		b.Paint(theme.Coast)
		for j, s := range states {
			if m.Card != nil && m.Card.Recorded && m.Card.Record == m.Records[j] {
				b.Outline(s, chosenWidth)
			}
		}
		b.Paint(theme.Black)
	})
	p.names(c, pn, m, widest, keep)
	if m.Card != nil {
		plot.Mark(c, m.Card.Place, m.Frame, pn.Map)
	}
}
