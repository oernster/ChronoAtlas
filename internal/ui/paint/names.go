package paint

import (
	"cmp"
	"image"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/ui/canvas"

	"chronoatlas/internal/application"
	"chronoatlas/internal/ui/layout"
	"chronoatlas/internal/ui/plot"
	"chronoatlas/internal/ui/theme"
)

// How a name fits its state (FR-004): it may run past the widest part of the
// state by so much and no further, so a small state's name still reads as its
// own.
const (
	nameSpill   = 2.6
	nameOver    = 150
	nameLine    = 1.15 // from one line to the next, of the size
	nameRise    = 0.95 // from a line's top to its baseline
	nameSide    = 6    // kept clear either side
	nameEdge    = 4    // kept clear of the map's top and foot
	nameInset   = 10
	nameHalo    = 4 // the white round a letter
	namePx      = 36
	namePairPx  = 34
	fewestWords = 1
)

// nameRoom is where the middle of a name can go in pn: clear of its edges and
// its buttons.
func nameRoom(pn layout.Panel) image.Rectangle {
	return image.Rect(pn.Map.Min.X+nameInset, pn.Map.Min.Y+namePx, pn.Map.Max.X-layout.NamesClear-nameInset, pn.Map.Max.Y-nameInset)
}

// lines are the ways to write a name: on one line, then on two parted at any
// word.
func lines(name string) [][]string {
	out := [][]string{{name}}
	words := strings.Fields(name)
	for i := fewestWords; i < len(words); i++ {
		out = append(out, []string{strings.Join(words[:i], " "), strings.Join(words[i:], " ")})
	}
	return out
}

// names writes the states' names on the map in pn, the largest state first,
// each where its state is widest: at the full size, else the least; on one
// line, else the two that need least width; not at all where it would touch
// another, a button or keep.
func (p *Painter) names(c canvas.Canvas, pn layout.Panel, m application.Map, widest [][]plot.Run, keep []image.Rectangle) {
	taken := slices.Clone(keep)
	allowed := image.Rect(pn.Map.Min.X, pn.Map.Min.Y+nameEdge, pn.Map.Max.X-layout.NamesClear, pn.Map.Max.Y-nameEdge)
	full := namePx
	if pn.Map.Dx() < layout.Landscape.Width {
		full = namePairPx
	}
	for j, record := range m.Records {
		var span plot.Run
		for _, band := range widest {
			if band[j].Width() > span.Width() {
				span = band[j]
			}
		}
		if span.Width() == 0 {
			continue
		}
		name := p.atlas.States[p.atlas.Records[record].State].Name
		for _, px := range []int{full, layout.NameLeast} {
			if box, written, ok := fits(c, name, px, span, allowed, taken); ok {
				taken = append(taken, box)
				for i, l := range written {
					halo(c, l, (span.From+span.To)/2, box.Min.Y+int(float64(px)*(nameRise+nameLine*float64(i))), px)
				}
				break
			}
		}
	}
}

// fits is the first way to write name at px about the middle of span that lies
// within allowed and off everything taken.
func fits(c canvas.Canvas, name string, px int, span plot.Run, allowed image.Rectangle, taken []image.Rectangle) (image.Rectangle, []string, bool) {
	type way struct {
		lines []string
		width int
	}
	var ways []way
	for _, l := range lines(name) {
		w := 0
		for _, s := range l {
			w = max(w, c.StyledWidth(s, px, canvas.SansBold))
		}
		ways = append(ways, way{l, w})
	}
	slices.SortStableFunc(ways, func(a, b way) int {
		return cmp.Or(cmp.Compare(len(a.lines), len(b.lines)), cmp.Compare(a.width, b.width))
	})
	mid := (span.From + span.To) / 2
	for _, w := range ways {
		if float64(w.width) > float64(span.Width())*nameSpill || w.width > span.Width()+nameOver {
			continue
		}
		tall := int(math.Ceil(float64(len(w.lines)*px) * nameLine))
		box := image.Rect(mid-w.width/2-nameSide, span.Y-tall/2, mid+(w.width+1)/2+nameSide, span.Y+(tall+1)/2)
		if box.In(allowed) && !slices.ContainsFunc(taken, box.Overlaps) {
			return box, w.lines, true
		}
	}
	return image.Rectangle{}, nil, false
}

// halo writes s about x in black with a white edge, so it reads on any
// colour (NFR-COLOUR-002).
func halo(c canvas.Canvas, s string, x, y, px int) {
	const around = 8
	for i := range around {
		dy, dx := math.Sincos(2 * math.Pi * float64(i) / around)
		c.StyledText(s, x+int(math.Round(nameHalo*dx)), y+int(math.Round(nameHalo*dy)), px, canvas.SansBold, theme.White, canvas.Middle)
	}
	c.StyledText(s, x, y, px, canvas.SansBold, theme.Black, canvas.Middle)
}
