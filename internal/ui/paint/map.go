package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"

	"chronoatlas/internal/application"
	"chronoatlas/internal/domain"
	"chronoatlas/internal/ui/layout"
	"chronoatlas/internal/ui/plot"
	"chronoatlas/internal/ui/theme"
)

// Widths of the map's lines (FR-001, FR-016).
const (
	coastWidth  = 2
	borderWidth = 3
	chosenWidth = 11
)

// nearest is how far a corner lies from the last one drawn, counted along
// both sides, before it is drawn too: closer ones change nothing that shows.
const nearest = 1

// shape is rings as f draws them with its corner at origin, those out of
// view left out.
func (p *Painter) shape(rings []int, f domain.Frame, origin image.Point) plot.Shape {
	view := f.Box()
	var out plot.Shape
	for _, n := range rings {
		r := p.atlas.Rings[n]
		if !view.Meets(r.Box) {
			continue
		}
		line := make(plot.Line, 0, len(r.Corners))
		for _, c := range r.Corners {
			x, y := f.Corner(c)
			d := plot.Dot{X: float32(x) + float32(origin.X), Y: float32(y) + float32(origin.Y)}
			if len(line) > 0 && line[len(line)-1].Near(d, nearest) {
				continue
			}
			line = append(line, d)
		}
		out = append(out, line)
	}
	return out
}

// chart draws the map of m in pn: the land, the states with the largest at
// the back, the lakes, the names, then the mark of the place tapped
// (FR-001 to FR-004, FR-016). It writes no name in keep.
func (p *Painter) chart(c canvas.Canvas, pn layout.Panel, m application.Map, keep []image.Rectangle) {
	coasts := [][]int{p.atlas.Land, p.atlas.Lakes}
	shapes := make([]plot.Shape, len(coasts)+len(m.Records))
	plot.Together(len(shapes), func(i int) {
		rings := coasts
		if i >= len(coasts) {
			shapes[i] = p.shape(p.atlas.Records[m.Records[i-len(coasts)]].Rings, m.Frame, pn.Map.Min)
			return
		}
		shapes[i] = p.shape(rings[i], m.Frame, pn.Map.Min)
	})
	land, lakes, states := shapes[0], shapes[1], shapes[len(coasts):]

	bands := plot.Bands(c.Img, pn.Map)
	widest := make([][]plot.Run, len(bands))
	room := nameRoom(pn)
	plot.Together(len(bands), func(i int) {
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
		p.mark(c, pn, m)
	}
}

// mark draws the mark of the place tapped, when it is in view.
func (p *Painter) mark(c canvas.Canvas, pn layout.Panel, m application.Map) {
	const outer, edge, dot = 24, 8, 6
	x, y := m.Frame.Pixel(m.Card.Place)
	at := image.Pt(int(x), int(y)).Add(pn.Map.Min)
	if !at.In(pn.Map.Inset(outer)) {
		return
	}
	c.Disc(float64(at.X), float64(at.Y), outer, theme.Black)
	c.Disc(float64(at.X), float64(at.Y), outer-edge, theme.White)
	c.Disc(float64(at.X), float64(at.Y), dot, theme.Black)
}
