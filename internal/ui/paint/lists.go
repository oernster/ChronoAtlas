package paint

import (
	"image"
	"strings"

	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"chronoatlas/internal/application"
	"chronoatlas/internal/ui/layout"
	"chronoatlas/internal/ui/theme"
)

// Wording of the keys that enter no letter or digit.
var doingLabels = map[layout.Doing]string{layout.Space: "Space", layout.Delete: "Delete", layout.BCE: "BCE", layout.CE: "CE"}

// List draws a page of a list (FR-020, FR-030); note is said under its title.
func (p *Painter) List(l application.List, page int, note string, marked int) *image.RGBA {
	c := p.newFrame()
	c.Text(l.Title, layout.Margin, screens.StoryTitleY, screens.StoryTitlePx, true, theme.Black, canvas.Start)
	screens.Note(c, note, layout.Margin, screens.PagedUnderY, p.g.Reader.StoryBody.Dx(), canvas.Start)
	if l.Action != "" {
		labelled(c, p.g.Action, l.Action, layout.ReadPx)
	}
	p.rows(c, l, page, p.g.Rows)
	p.foot(c, marked, false)
	return c.Img
}

// rows draws a page of l in the places at, else what it says when it has none,
// and the buttons that turn its pages.
func (p *Painter) rows(c canvas.Canvas, l application.List, page int, at []image.Rectangle) {
	if len(l.Rows) == 0 {
		r := at[0]
		c.Text(text.FitWords(l.Empty, c.Fits(p.g.Reader.StoryBody.Dx(), layout.ReadPx, false)), r.Min.X, r.Min.Y+r.Dy()/2, layout.ReadPx, false, theme.Black, canvas.Start)
	}
	from, to := screens.OnPage(len(l.Rows), len(at), page)
	for i, row := range l.Rows[from:to] {
		p.row(c, at[i], row)
	}
	p.reader.PageBar(c, page, screens.Pages(len(l.Rows), len(at)), screens.BackLabel)
}

// RemoveBox is where the cross of the row in r is tapped.
func RemoveBox(r image.Rectangle) image.Rectangle {
	return image.Rect(r.Max.X-r.Dy(), r.Min.Y, r.Max.X, r.Max.Y)
}

func (p *Painter) row(c canvas.Canvas, r image.Rectangle, row application.Row) {
	const (
		side, sideTop = 90, 28
		wordsX        = 116
		nameDrop      = 62
		underDrop     = 122
		reach         = 20
		thin          = 2
	)
	if row.Hue != application.NoHue {
		swatch(c, screens.Rect(r.Min.X, r.Min.Y+sideTop, side, side), row.Hue)
	}
	x, right := r.Min.X+wordsX, r.Max.X
	if row.Removable {
		x = r.Min.X
		b := RemoveBox(r)
		right = b.Min.X
		cross(c, float64(b.Min.X+b.Dx()/2), float64(b.Min.Y+b.Dy()/2), reach)
	}
	c.Text(text.FitWords(row.Name, c.Fits(right-x, layout.ReadPx, true)), x, r.Min.Y+nameDrop, layout.ReadPx, true, theme.Black, canvas.Start)
	c.Text(text.FitWords(row.Under, c.Fits(right-x, layout.ReadPx, false)), x, r.Min.Y+underDrop, layout.ReadPx, false, theme.Black, canvas.Start)
	c.Fill(image.Rect(r.Min.X, r.Max.Y-thin, r.Max.X, r.Max.Y), theme.Black)
}

// typed draws what has been entered in r with a cursor after it.
func typed(c canvas.Canvas, r image.Rectangle, s string, px int) {
	const inset, cursor, rise = 28, 5, 20
	const drop = 0.36
	boxed(c, r, buttonWidth)
	x := c.Text(s, r.Min.X+inset, r.Min.Y+r.Dy()/2+int(drop*float64(px)), px, true, theme.Black, canvas.Start)
	if strings.HasSuffix(s, " ") {
		x = max(x, r.Min.X+inset+c.TextWidth(s, px, true))
	}
	c.Fill(image.Rect(x+cursor, r.Min.Y+rise, x+cursor+cursor, r.Max.Y-rise), theme.Black)
}

func keys(c canvas.Canvas, ks []layout.Key) {
	for _, k := range ks {
		label, px := strings.ToUpper(k.Types), layout.KeyPx
		if k.Does != layout.Typing {
			label, px = doingLabels[k.Does], layout.ReadPx
		}
		labelled(c, k.Box, label, px)
	}
}

// Find draws the search (FR-027, FR-028): the letters entered, a page of the
// states they find and the keyboard.
func (p *Painter) Find(entered string, l application.List, page int) *image.RGBA {
	c := p.newFrame()
	c.Text(l.Title, layout.Margin, screens.StoryTitleY, screens.StoryTitlePx, true, theme.Black, canvas.Start)
	typed(c, p.g.Typed, entered, layout.KeyPx)
	p.rows(c, l, page, p.g.Found)
	keys(c, p.g.Keys)
	p.foot(c, layout.NavFind, false)
	return c.Img
}

// Pad draws the number pad (FR-015, FR-024): what is wrong with the last year
// entered in place of what to do.
func (p *Painter) Pad(pad application.Pad, marked int) *image.RGBA {
	c := p.newFrame()
	mid := p.g.Width / 2
	c.Text(pad.Title, mid, screens.StoryTitleY, screens.StoryTitlePx, true, theme.Black, canvas.Middle)
	typed(c, p.g.Pad.Digits, pad.Digits, layout.DigitPx)
	keys(c, p.g.Pad.Keys)
	if pad.Note != "" {
		screens.Note(c, pad.Note, mid, p.g.Pad.NoteY, p.g.Reader.StoryBody.Dx(), canvas.Middle)
	} else {
		c.Text(application.PadHint, mid, p.g.Pad.NoteY, layout.ReadPx, false, theme.Black, canvas.Middle)
	}
	p.reader.PageBar(c, 0, 1, screens.BackLabel)
	p.foot(c, marked, false)
	return c.Img
}
