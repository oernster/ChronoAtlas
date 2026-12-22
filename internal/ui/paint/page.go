package paint

import (
	"image"
	"image/color"
	"slices"
	"strings"

	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"chronoatlas/internal/application"
	"chronoatlas/internal/domain"
	"chronoatlas/internal/ui/layout"
	"chronoatlas/internal/ui/theme"
)

// Wording of the map page's own buttons.
const (
	appName      = "ChronoAtlas"
	closerLabel  = "+"
	furtherLabel = "\u2212"
	worldLabel   = "World"
	readLabel    = "Read about it"
	historyLabel = "This place over time"
	largestTitle = "Largest on this map"
)

// Credits are what About says the atlas ships from others (FR-033).
var Credits = []screens.Credit{
	{Project: "Borders: Cliopatria, the Seshat project's world map", Terms: "CC BY 4.0, simplified; creativecommons.org/licenses/by/4.0"},
	{Project: "Coasts: Natural Earth", Terms: "Public domain"},
}

// Maps draws the map page: one map with its card, its timeline and in portrait
// its largest states; else two compared (FR-001 to FR-006, FR-011, FR-014,
// FR-024). closer and further say whether + and − lead anywhere.
func (p *Painter) Maps(maps []application.Map, closer, further bool) *image.RGBA {
	c := p.newFrame()
	panels := p.g.Panels(len(maps))
	for i, m := range maps {
		p.panel(c, panels[i], m)
	}
	p.mapButtons(c, panels[len(panels)-1], closer, further)
	credits := p.g.PairCredits
	alone := len(maps) == 1
	if alone {
		m := maps[0]
		if p.icon != nil {
			c.Picture(p.icon, p.g.Mark)
		}
		c.StyledText(appName, p.g.Name.X, p.g.Name.Y, layout.AppPx, canvas.SerifBold, theme.Black, canvas.Middle)
		c.Text(application.Count(m), p.g.Count.X, p.g.Count.Y, layout.ReadPx, false, theme.Black, canvas.Middle)
		p.timeline(c, m.Year)
		if m.Card == nil {
			p.largest(c, m)
		}
		credits = p.g.Credits
	}
	p.credits(c, credits)
	p.foot(c, screens.NoControl, !alone)
	return c.Img
}

// panel draws a map in its place with its year, its arrows and its card.
func (p *Painter) panel(c canvas.Canvas, pn layout.Panel, m application.Map) {
	keep := []image.Rectangle{}
	if m.Card != nil {
		keep = append(keep, pn.Card)
	}
	p.chart(c, pn, m, keep)
	c.Panel(pn.Map, 0, ruleWidth, nil, theme.Black)
	c.Text(m.Year.String(), pn.Year.X, pn.Year.Y, pn.YearPx, true, theme.Black, canvas.Middle)
	arrow(c, pn.Earlier, -1, m.Earlier)
	arrow(c, pn.Later, 1, m.Later)
	if m.Card != nil {
		p.card(c, pn, *m.Card)
	}
}

func inkOf(leads bool) color.Color {
	if leads {
		return theme.Black
	}
	return theme.Idle
}

// arrow draws an arrow's box, pointing left for -1 and right for 1; grey when
// it leads nowhere (FR-013).
func arrow(c canvas.Canvas, r image.Rectangle, points float64, leads bool) {
	const tip, back, half = 30, 22, 36
	c.Panel(r, 0, buttonWidth, theme.White, inkOf(leads))
	x, y := float64(r.Min.X+r.Dx()/2), float64(r.Min.Y+r.Dy()/2)
	c.Polygon([][2]float64{{x + points*tip, y}, {x - points*back, y - half}, {x - points*back, y + half}}, inkOf(leads))
}

func (p *Painter) mapButtons(c canvas.Canvas, pn layout.Panel, closer, further bool) {
	for i, b := range []struct {
		label string
		px    int
		drop  int
		leads bool
	}{
		layout.Closer:  {closerLabel, layout.SignPx, 84, closer},
		layout.Further: {furtherLabel, layout.SignPx, 84, further},
		layout.World:   {worldLabel, layout.WorldPx, 70, true},
	} {
		r := pn.Button(i)
		c.Panel(r, 0, buttonWidth, theme.White, inkOf(b.leads))
		c.Text(b.label, r.Min.X+r.Dx()/2, r.Min.Y+b.drop, b.px, true, inkOf(b.leads), canvas.Middle)
	}
}

// swatch draws a state's colour.
func swatch(c canvas.Canvas, r image.Rectangle, hue int) {
	c.Panel(r, 0, ruleWidth, theme.Hue(hue), theme.Black)
}

// card draws the card of the place tapped (FR-016, FR-017).
func (p *Painter) card(c canvas.Canvas, pn layout.Panel, card application.Card) {
	const crossUp, reach = 6, 22
	at := pn.CardParts()
	boxed(c, pn.Card, cardWidth)
	name, under := at.Name, at.Under
	if card.Recorded {
		swatch(c, at.Swatch, p.atlas.States[p.atlas.Records[card.Record].State].Hue)
		labelled(c, at.Read, readLabel, layout.ReadPx)
	} else {
		name.X, under.X = at.Swatch.Min.X, at.Swatch.Min.X
	}
	c.Text(text.FitWords(card.Name, c.Fits(at.NameRight-name.X, layout.TitlePx, true)), name.X, name.Y, layout.TitlePx, true, theme.Black, canvas.Start)
	c.Text(text.FitWords(card.Under, c.Fits(at.UnderRight-under.X, layout.ReadPx, false)), under.X, under.Y, layout.ReadPx, false, theme.Black, canvas.Start)
	labelled(c, at.History, historyLabel, layout.ReadPx)
	mid := at.Close.Min.Add(at.Close.Size().Div(2))
	cross(c, float64(mid.X), float64(mid.Y+crossUp), reach)
}

// largest lists the largest states on the map under it (FR-006).
func (p *Painter) largest(c canvas.Canvas, m application.Map) {
	const side, nameX, nameDrop = 58, 80, 48
	rows := p.g.Largest.Rows
	if len(rows) == 0 {
		return
	}
	c.Text(largestTitle, layout.Margin, p.g.Largest.TitleY, layout.TitlePx, true, theme.Black, canvas.Start)
	for i, record := range m.Records[:min(len(m.Records), len(rows))] {
		r, st := rows[i], p.atlas.States[p.atlas.Records[record].State]
		swatch(c, screens.Rect(r.Min.X, r.Min.Y, side, side), st.Hue)
		c.Text(text.FitWords(st.Name, c.Fits(r.Dx()-nameX, layout.ReadPx, false)), r.Min.X+nameX, r.Min.Y+nameDrop, layout.ReadPx, false, theme.Black, canvas.Start)
	}
}

// timeline draws the line of years with a tick for each year a state starts
// in, the stops named and a marker over the year shown (FR-014).
func (p *Painter) timeline(c canvas.Canvas, y domain.Year) {
	const (
		axisWidth              = 6
		tickTop, tickH, tickW  = 34, 14, 2
		stopTop, stopH, stopW  = 30, 36, 5
		labelDrop              = 104
		tipDrop, markH, markW2 = 42, 46, 26
	)
	t := p.g.Timeline
	upright := func(year domain.Year, top, h, w int) {
		c.Fill(screens.Rect(t.X(year)-w/2, t.Top+top, w, h), theme.Black)
	}
	c.Fill(screens.Rect(t.Left, t.Top+layout.AxisDrop-axisWidth/2, t.Right-t.Left, axisWidth), theme.Black)
	for _, from := range p.starts() {
		upright(from, tickTop, tickH, tickW)
	}
	for _, s := range domain.Stops {
		upright(s, stopTop, stopH, stopW)
		c.Text(domain.StopLabel(s), t.X(s), t.Top+labelDrop, layout.StopPx, false, theme.Black, canvas.Middle)
	}
	x, tip := float64(t.X(y)), float64(t.Top+tipDrop)
	marker := [][2]float64{{x, tip}, {x - markW2, tip - markH}, {x + markW2, tip - markH}}
	c.Polygon(marker, theme.Marker)
	screens.Strokes(c, theme.Black, ruleWidth, append(marker, marker[0]))
}

// starts are the years a record starts in, each once.
func (p *Painter) starts() []domain.Year {
	var out []domain.Year
	for _, r := range p.atlas.Records {
		out = append(out, r.From)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// credits writes the map's credit on the baselines at ys: both lines on one
// when there is one (FR-011).
func (p *Painter) credits(c canvas.Canvas, ys []int) {
	said := application.MapCredits
	if len(ys) == 1 {
		said = []string{strings.Join(said, " ")}
	}
	for i, y := range ys {
		c.Text(said[i], p.g.Width/2, y, layout.CreditPx, false, theme.Black, canvas.Middle)
	}
}
