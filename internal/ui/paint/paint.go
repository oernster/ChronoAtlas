// Package paint draws the atlas's frames in one layout: the map with its card
// and its timeline, two maps compared, the lists, the search, the number pad
// and the article; the menu, About and Licence come through the shared
// screens. It places what the application worded; it words nothing itself but
// its own buttons.
package paint

import (
	"image"
	"slices"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"chronoatlas/internal/domain"
	"chronoatlas/internal/ui/layout"
	"chronoatlas/internal/ui/theme"
)

// menuButtons are the menu's buttons in their places; Close is named by
// menuLabels.
var menuButtons = []string{
	layout.MenuAbout: screens.AboutLabel, layout.MenuLicence: screens.LicenceLabel,
	layout.MenuBack: screens.BackLabel,
}

const (
	compareLabel = "Compare"
	aloneLabel   = "One map"
)

// navLabels name the controls along the foot.
var navLabels = []string{
	layout.NavYear: "Year", layout.NavFind: "Find", layout.NavCompare: compareLabel, layout.NavBookmarks: "Bookmarks",
}

// Painter draws frames in one layout's geometry.
type Painter struct {
	g       layout.Geometry
	fonts   *canvas.Fonts
	screens *screens.Painter
	reader  *screens.Painter
	about   screens.About
	atlas   *domain.Atlas
	icon    image.Image // the app's icon at the size it is drawn; nil for none
}

// New is a painter drawing atlas in g with fonts, for the app about describes.
func New(g layout.Geometry, fonts *canvas.Fonts, about screens.About, atlas *domain.Atlas) *Painter {
	return &Painter{
		g: g, fonts: fonts, about: about, atlas: atlas, icon: iconIn(fonts, about.Mark, g.Mark.Size()),
		screens: screens.NewPainter(g.Geometry, fonts), reader: screens.NewPainter(g.Reader, fonts),
	}
}

// iconIn is icon scaled once to fill size as far as its shape lets it, in the
// middle: scaling the artwork again for every frame would slow each map.
func iconIn(fonts *canvas.Fonts, icon image.Image, size image.Point) image.Image {
	if icon == nil {
		return nil
	}
	is := canvas.Inside(icon.Bounds().Size(), size)
	c := canvas.New(fonts, size.X, size.Y)
	c.Picture(icon, screens.Rect((size.X-is.X)/2, (size.Y-is.Y)/2, is.X, is.Y))
	return c.Img
}

// Has reports whether every style an article is drawn in has a letter for r.
func Has(fonts *canvas.Fonts) func(rune) bool {
	return func(r rune) bool { return fonts.Has(r, canvas.Sans, canvas.SansBold, canvas.SerifItalic) }
}

// Geometry is the layout taps on this painter's frames are read against.
func (p *Painter) Geometry() layout.Geometry { return p.g }

// Shared is where the shared screens' parts sit.
func (p *Painter) Shared() screens.Geometry { return p.g.Geometry }

// Menu draws the corner menu (FR-033).
func (p *Painter) Menu() *image.RGBA {
	labels := slices.Insert(slices.Clone(menuButtons[:layout.MenuClose]), layout.MenuClose, screens.CloseLabel(p.about.Title), menuButtons[layout.MenuBack])
	return p.screens.Menu(labels)
}

// About draws the About screen.
func (p *Painter) About(a screens.About) *image.RGBA { return p.screens.About(a) }

// Choices draws a list of choices. The atlas shows none; the shared screens'
// drawer offers it all the same.
func (p *Painter) Choices(title string, labels []string, marked int) *image.RGBA {
	return p.screens.Choices(title, labels, marked)
}

// Story and Licence draw a page of the licence, whose Back goes back to the
// menu.
func (p *Painter) Story(v story.View, page int) *image.RGBA {
	return p.screens.Story(v, page, screens.BackLabel)
}

func (p *Painter) Licence(v story.View, page int) *image.RGBA { return p.Story(v, page) }

// StoryPages is how many pages the licence takes.
func (p *Painter) StoryPages(v story.View) int { return p.screens.StoryPages(v) }

// Message draws a screen that says something in words, with the menu's
// button.
func (p *Painter) Message(title, detail string) *image.RGBA {
	return p.screens.Fault(title, detail, p.g.MenuControl)
}

// Lay splits an article into this layout's pages.
func (p *Painter) Lay(v story.View) screens.StoryLayout { return p.reader.LayStory(v) }

// Article draws a page of an article laid out by Lay (FR-021).
func (p *Painter) Article(r reading.Reading, l screens.StoryLayout, page int) *image.RGBA {
	c := reader.Page(p.reader, p.g.Reader, p.fonts, r, l, page, "")
	p.foot(c, screens.NoControl, false)
	return c.Img
}

func (p *Painter) newFrame() canvas.Canvas { return canvas.NewWhite(p.fonts, p.g.Width, p.g.Height) }

const (
	ruleWidth = 3
	cardWidth = 5
)

// controls are the controls along the foot of every screen; Compare leads
// back to one map while two are showing.
func (p *Painter) controls(comparing bool) screens.Foot {
	labels := navLabels
	if comparing {
		labels = slices.Clone(labels)
		labels[layout.NavCompare] = aloneLabel
	}
	return screens.Foot{Labels: labels, Sign: navSign, Left: layout.Margin, Top: p.g.NavY, Menu: p.g.MenuControl}
}

// NavCells are where a tap on each control along the foot counts, with the one
// at marked in bold.
func (p *Painter) NavCells(marked int, comparing bool) []image.Rectangle {
	return p.screens.FootCells(p.controls(comparing), marked)
}

// foot draws the controls along the foot and the menu's button.
func (p *Painter) foot(c canvas.Canvas, marked int, comparing bool) {
	c.Fill(image.Rect(0, p.g.NavRule, p.g.Width, p.g.NavRule+ruleWidth), theme.Black)
	p.screens.Foot(c, p.controls(comparing), marked)
}
