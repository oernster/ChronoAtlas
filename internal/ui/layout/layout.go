// Package layout is where everything sits on the atlas's screens, in pixels, in
// each layout: the map of LAYOUT-MOCKUP.svg and PORTRAIT-MOCKUP.svg, the two
// maps compared, the lists, the search and the number pad. It draws nothing.
package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/domain"
)

// The corner menu's buttons, top to bottom (FR-033).
const (
	MenuAbout = iota
	MenuLicence
	MenuClose
	MenuBack
	MenuButtons
)

// The controls along the foot, left to right.
const (
	NavYear = iota
	NavFind
	NavCompare
	NavBookmarks
	NavControls
)

// The buttons on the map, top to bottom.
const (
	Closer = iota
	Further
	World
	MapButtons
)

// Margin is the empty edge at each side of every screen.
const Margin = 40

// Type sizes in pixels (NFR-LEGIBLE-001): only names on the map, the years
// under the timeline, the tagline, the World button and the credits are smaller
// than ReadPx.
const (
	ReadPx    = 52
	TitlePx   = 60
	AppPx     = 76
	SignPx    = 76
	DigitPx   = 88
	WorldPx   = 32
	StopPx    = 36
	TagPx     = 32
	CreditPx  = 32
	NameLeast = 30
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// Panel is one map's place with its year over it, the arrows either side of
// that and its card. A Tall card's two buttons stand one above the other.
type Panel struct {
	Map            image.Rectangle
	Year           image.Point // the middle of the baseline
	YearPx         int
	Earlier, Later image.Rectangle
	Card           image.Rectangle
	Tall           bool
}

// The arrows' boxes and the buttons on the map.
const (
	arrowW, arrowH = 140, 104
	mapButton      = 116
	mapButtonStep  = 126
	mapButtonsTop  = 24
	mapButtonsEdge = 140
	// NamesClear is the width at a map's right kept clear of names for its
	// buttons.
	NamesClear = 160
)

// Button is the place of the button numbered i on the map in p.
func (p Panel) Button(i int) image.Rectangle {
	return rect(p.Map.Max.X-mapButtonsEdge, p.Map.Min.Y+mapButtonsTop+i*mapButtonStep, mapButton, mapButton)
}

// arrows places p's arrows, their middles apart pixels either side of its
// year.
func (p Panel) arrows(apart, top int) Panel {
	p.Earlier = rect(p.Year.X-apart-arrowW/2, top, arrowW, arrowH)
	p.Later = rect(p.Year.X+apart-arrowW/2, top, arrowW, arrowH)
	return p
}

// Card is where a card's parts sit.
type Card struct {
	Swatch, Close, Read, History image.Rectangle
	// Name and Under are the ends of the baselines of its two lines; no name
	// runs past NameRight, no second line past UnderRight.
	Name, Under           image.Point
	NameRight, UnderRight int
}

// CardParts are the parts of p's card.
func (p Panel) CardParts() Card {
	const (
		pad         = 30
		swatchTop   = 34
		swatch      = 60
		textX       = 116
		nameY       = 86
		underY      = 158
		cross       = 100
		tallTop     = 196
		tallStep    = 132
		tallHeight  = 110
		wideTop     = 188
		wideHeight  = 92
		readWidth   = 470
		betweenWide = 20
	)
	r := p.Card
	c := Card{
		Swatch: rect(r.Min.X+pad, r.Min.Y+swatchTop, swatch, swatch),
		Close:  rect(r.Max.X-cross, r.Min.Y, cross, cross),
		Name:   r.Min.Add(image.Pt(textX, nameY)), Under: r.Min.Add(image.Pt(textX, underY)),
		NameRight: r.Max.X - cross, UnderRight: r.Max.X - pad,
	}
	if p.Tall {
		c.Read = rect(r.Min.X+pad, r.Min.Y+tallTop, r.Dx()-pad-pad, tallHeight)
		c.History = c.Read.Add(image.Pt(0, tallStep))
		return c
	}
	c.Read = rect(r.Min.X+pad, r.Min.Y+wideTop, readWidth, wideHeight)
	c.History = image.Rect(c.Read.Max.X+betweenWide, c.Read.Min.Y, r.Max.X-pad, c.Read.Max.Y)
	return c
}

// Timeline is the line of years: Axis from its first year to its last, its
// top edge at Top.
type Timeline struct {
	Top, Left, Right int
}

const (
	timelineH    = 124
	timelineSide = 110
	// AxisDrop is from a timeline's top to its line.
	AxisDrop = 48
)

// Hit reports whether a tap at p is on the timeline.
func (t Timeline) Hit(p image.Point) bool { return p.Y >= t.Top && p.Y < t.Top+timelineH }

// X is where year y stands on the line.
func (t Timeline) X(y domain.Year) int { return t.Left + int(y.Along()*float64(t.Right-t.Left)) }

// stopReach is how near a stop a tap counts as on it: a finger is wider than
// a year.
const stopReach = 14

// Year is the year at x (FR-014), else the stop beside it.
func (t Timeline) Year(x int) domain.Year {
	for _, s := range domain.Stops {
		if off := x - t.X(s); max(off, -off) <= stopReach {
			return s
		}
	}
	return domain.YearAlong(float64(x-t.Left) / float64(t.Right-t.Left))
}

// Largest is the list of the largest states under a portrait map (FR-006).
type Largest struct {
	TitleY int
	Rows   []image.Rectangle
}

// Geometry is one layout. The embedded one is the shared screens'; Reader the
// shared story page as the article and the lists use it.
type Geometry struct {
	screens.Geometry
	Reader screens.Geometry

	// Mark is the app's icon at the top left; Name, Tag and Count are the
	// middles of the baselines of the app's name, of its tagline and of the
	// number of states.
	Mark             image.Rectangle
	Name, Tag, Count image.Point
	// Single is the one map; Pair the two compared (FR-024).
	Single   Panel
	Pair     [2]Panel
	Timeline Timeline
	Largest  Largest // no rows in landscape
	// Credits are the baselines of the map's credit; one for both lines when
	// they fit side by side.
	Credits     []int
	PairCredits []int

	NavRule     int
	NavY        int
	MenuControl image.Rectangle

	// Action is the button over a list's rows; Rows a list's; Found the
	// search's over its Keys.
	Action      image.Rectangle
	Rows, Found []image.Rectangle
	Typed       image.Rectangle
	Keys        []keys.Key
	Pad         Pad
}

// Panels are the maps' places when count are showing.
func (g Geometry) Panels(count int) []Panel {
	if count == len(g.Pair) {
		return g.Pair[:]
	}
	return []Panel{g.Single}
}

// For is the geometry of layout l.
func For(l surface.Layout) Geometry {
	if l == surface.Portrait {
		return Portrait
	}
	return Landscape
}

const (
	appBaseline = 64
	tagBaseline = 110
	countY      = 90
	menuBars    = 64
	navDrop     = 37
	creditStep  = 42
	pairHeader  = 124
	pairYearY   = 98
	pairYearPx  = 88
	pairApart   = 350
	pairArrow   = 10
)

// base fills in what both layouts share: navRule is the rule over the
// controls, barTop the top of the buttons that turn pages.
func base(l surface.Layout, navRule, barTop int) Geometry {
	g := Geometry{Geometry: screens.For(l, MenuButtons), NavRule: navRule, NavY: navRule + navDrop}
	g.Name = image.Pt(g.Width/2, appBaseline)
	g.Tag = image.Pt(g.Width/2, tagBaseline)
	g.MenuControl = rect(g.Width-Margin-menuBars, g.NavY, menuBars, screens.FootHeight)
	g.Reader = g.Paged(Margin, barTop, 0)
	g.lists()
	return g
}

func (g *Geometry) timeline(top int) {
	g.Timeline = Timeline{Top: top, Left: timelineSide, Right: g.Width - timelineSide}
}
