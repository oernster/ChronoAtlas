package paint

import (
	"image"
	"slices"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/plot"

	"inkepoch/internal/application"
	"inkepoch/internal/ui/layout"
)

// The names on a map (FR-004).
const (
	nameEdge   = 4 // kept clear of the map's top and foot
	nameInset  = 10
	namePx     = 36
	namePairPx = 34
)

// nameRoom is where the middle of a name can go in pn: clear of its edges and
// its buttons.
func nameRoom(pn layout.Panel) image.Rectangle {
	return image.Rect(pn.Map.Min.X+nameInset, pn.Map.Min.Y+namePx, pn.Map.Max.X-layout.NamesClear-nameInset, pn.Map.Max.Y-nameInset)
}

// names writes the states' names on the map in pn, the largest state first,
// each where its state is widest: at the full size, else the least; not at all
// where it would touch another, a button or keep.
func (p *Painter) names(c canvas.Canvas, pn layout.Panel, m application.Map, widest [][]plot.Run, keep []image.Rectangle) {
	full := namePx
	if pn.Map.Dx() < layout.Landscape.Width {
		full = namePairPx
	}
	n := plot.Names{
		Canvas: c, Sizes: []int{full, layout.NameLeast}, Taken: slices.Clone(keep),
		Room: image.Rect(pn.Map.Min.X, pn.Map.Min.Y+nameEdge, pn.Map.Max.X-layout.NamesClear, pn.Map.Max.Y-nameEdge),
	}
	for j, record := range m.Records {
		var span plot.Run
		for _, band := range widest {
			if band[j].Width() > span.Width() {
				span = band[j]
			}
		}
		n.Write(p.atlas.States[p.atlas.Records[record].State].Name, span)
	}
}
