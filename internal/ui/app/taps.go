package app

import (
	"context"
	"image"
	"slices"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"

	"chronoatlas/internal/application"
	"chronoatlas/internal/domain"
	"chronoatlas/internal/ui/layout"
	"chronoatlas/internal/ui/paint"
)

// tap answers a tap; gone reports that the run is over. A tap on nothing is
// ignored.
func (a *App) tap(ctx context.Context, at image.Point) (gone bool) {
	p := a.painter()
	if screens.MenuHit(p.Geometry().MenuControl, at) {
		return a.menu(ctx)
	}
	answered := false
	a.guard(func() { answered = a.answer(ctx, p, at) })
	if answered {
		a.draw(ctx)
	}
	return false
}

// drag moves the map (FR-009). One that starts anywhere else is a tap where it
// ends, made by a finger that slid.
func (a *App) drag(ctx context.Context, d surface.Drag) (gone bool) {
	p := a.painter()
	i, onPanel := a.panelAt(p, d.From)
	if a.over != onMap || !onPanel || a.covered(p, i, d.From) {
		return a.tap(ctx, d.To)
	}
	a.d.Desk.Drag(a.mapSize(p), d.By())
	a.draw(ctx)
	return false
}

// panelAt is the number of the map at a pixel.
func (a *App) panelAt(p Painter, at image.Point) (int, bool) {
	i := slices.IndexFunc(a.panels(p), func(pn layout.Panel) bool { return at.In(pn.Map) })
	return i, i >= 0
}

// covered reports whether map i's card or one of its buttons is at a pixel.
func (a *App) covered(p Painter, i int, at image.Point) bool {
	panels := a.panels(p)
	if _, card := a.d.Desk.Place(); card && at.In(panels[i].Card) {
		return true
	}
	return i == len(panels)-1 && mapButton(panels[i], at) >= 0
}

// mapButton is the button on the map in pn at a pixel; negative for none.
func mapButton(pn layout.Panel, at image.Point) int {
	for i := range layout.MapButtons {
		if at.In(pn.Button(i)) {
			return i
		}
	}
	return -1
}

// answer does what a tap asks; false when it was on nothing.
func (a *App) answer(ctx context.Context, p Painter, at image.Point) bool {
	comparing := a.over == onMap && a.d.Desk.Comparing()
	cells := p.NavCells(a.marked(), comparing)
	if i := slices.IndexFunc(cells, func(r image.Rectangle) bool { return screens.MenuHit(r, at) }); i >= 0 {
		a.navigate(i, comparing)
		return true
	}
	switch a.over {
	case onPad:
		return a.tapPad(p, at)
	case onFind:
		return a.tapFind(p, at)
	case onBookmarks:
		return a.tapBookmarks(p, at)
	case onHistory:
		_, years := a.d.Desk.PlaceList()
		if a.tapPages(p, at, screens.Pages(len(years), len(p.Geometry().Rows))) {
			return true
		}
		i, ok := a.row(p.Geometry().Rows, len(years), at)
		if ok {
			a.show(onMap)
			a.d.Desk.Visit(years[i])
		}
		return ok
	case onArticle:
		return a.tapPages(p, at, a.article.Laid.Pages())
	}
	return a.tapMap(ctx, p, at)
}

// show changes what is showing.
func (a *App) show(k kind) { a.over, a.page, a.note = k, 0, "" }

// navigate answers a control along the foot.
func (a *App) navigate(control int, comparing bool) {
	switch control {
	case layout.NavYear:
		a.show(onPad)
		a.pad = application.Pad{Title: application.YearTitle}
	case layout.NavFind:
		a.show(onFind)
		a.entered = ""
	case layout.NavCompare:
		if comparing {
			a.d.Desk.Alone()
			return
		}
		a.show(onPad)
		a.pad = application.Pad{Title: application.CompareTitle}
	case layout.NavBookmarks:
		a.show(onBookmarks)
	}
}

// tapPages answers the buttons that turn the pages of what is showing and go
// back from it to the map.
func (a *App) tapPages(p Painter, at image.Point, pages int) bool {
	g := p.Geometry().Reader
	switch {
	case at.In(g.StoryBack):
		a.show(onMap)
	case at.In(g.StoryPrev) && a.page > 0:
		a.page--
	case at.In(g.StoryNext) && a.page < pages-1:
		a.page++
	default:
		return false
	}
	return true
}

// row is the entry of n at a pixel, its page's rows in the places rows.
func (a *App) row(rows []image.Rectangle, n int, at image.Point) (int, bool) {
	from, to := screens.OnPage(n, len(rows), a.page)
	for i := from; i < to; i++ {
		if at.In(rows[i-from]) {
			return i, true
		}
	}
	return 0, false
}

func (a *App) tapPad(p Painter, at image.Point) bool {
	k, on := keys.Pressed(p.Geometry().Pad.Keys, at)
	if !on {
		return a.tapPages(p, at, 1)
	}
	era := domain.CE
	switch k.Does {
	case keys.Typing:
		a.pad = a.pad.Typed(k.Types)
		return true
	case keys.Delete:
		a.pad = a.pad.Deleted()
		return true
	case layout.BCE:
		era = domain.BCE
	}
	var done bool
	if a.pad, done = a.d.Desk.Enter(a.pad, era); done {
		a.show(onMap)
	}
	return true
}

func (a *App) tapFind(p Painter, at image.Point) bool {
	_, found := a.d.Desk.FindList(a.entered)
	places := p.Geometry().Found
	if a.tapPages(p, at, screens.Pages(len(found), len(places))) {
		return true
	}
	if i, ok := a.row(places, len(found), at); ok {
		a.show(onMap)
		a.d.Desk.ShowState(found[i], p.Geometry().Single.Map.Size())
		return true
	}
	k, on := keys.Pressed(p.Geometry().Keys, at)
	if on {
		a.entered, a.page = application.Entered(a.entered, k.Types, k.Does == keys.Delete), 0
	}
	return on
}

func (a *App) tapBookmarks(p Painter, at image.Point) bool {
	g, desk := p.Geometry(), a.d.Desk
	n := len(desk.Bookmarks())
	if a.tapPages(p, at, screens.Pages(n, len(g.Rows))) {
		return true
	}
	if at.In(g.Action) {
		a.page, a.note = 0, desk.Keep(g.Single.Map.Size())
		return true
	}
	i, ok := a.row(g.Rows, n, at)
	switch {
	case !ok:
	case at.In(paint.RemoveBox(g.Rows[i%len(g.Rows)])):
		a.note = desk.Drop(i)
	default:
		a.show(onMap)
		desk.ShowBookmark(i)
	}
	return ok
}

// tapMap answers a tap on the map page.
func (a *App) tapMap(ctx context.Context, p Painter, at image.Point) bool {
	g, desk, size := p.Geometry(), a.d.Desk, a.mapSize(p)
	panels := a.panels(p)
	_, card := desk.Place()
	for i, pn := range panels {
		switch {
		case card && at.In(pn.Card):
			return a.tapCard(ctx, i, size, pn.CardParts(), at)
		case at.In(pn.Earlier):
			return desk.Step(i, size, domain.Earlier)
		case at.In(pn.Later):
			return desk.Step(i, size, domain.Later)
		}
	}
	switch mapButton(panels[len(panels)-1], at) {
	case layout.Closer:
		return desk.Zoom(size, 1)
	case layout.Further:
		return desk.Zoom(size, -1)
	case layout.World:
		desk.World()
		return true
	}
	if i, on := a.panelAt(p, at); on {
		desk.Tap(i, size, at.Sub(panels[i].Map.Min))
		a.fetcher.Forget()
		return true
	}
	if desk.Comparing() {
		return false
	}
	if g.Timeline.Hit(at) {
		desk.Go(g.Timeline.Year(at.X))
		return true
	}
	if card {
		return false
	}
	records := desk.Maps(size)[0].Records
	for i, r := range g.Largest.Rows[:min(len(records), len(g.Largest.Rows))] {
		if at.In(r) {
			desk.Pick(records[i])
			return true
		}
	}
	return false
}

// tapCard answers a tap on the card of map i.
func (a *App) tapCard(ctx context.Context, i int, size image.Point, parts layout.Card, at image.Point) bool {
	switch {
	case at.In(parts.Close):
		a.d.Desk.Close()
		a.fetcher.Forget()
	case at.In(parts.History):
		a.show(onHistory)
	case at.In(parts.Read):
		card := a.d.Desk.Maps(size)[i].Card
		if !card.Recorded {
			return false
		}
		a.read(ctx, a.d.Desk.Topic(card.Record))
	default:
		return false
	}
	return true
}

// menu shows the corner menu and does what was chosen (FR-033). A drag made
// over it is not one of the map's.
func (a *App) menu(ctx context.Context) (gone bool) {
	c, _ := a.session().MenuWith(ctx, a.d.Info, layout.MenuAbout, layout.MenuLicence, nil, nil)
	select {
	case <-a.drags:
	default:
	}
	switch c {
	case screens.Gone:
		return true
	case layout.MenuClose:
		a.d.Log.Printf("closed from the menu")
		return true
	}
	a.draw(ctx)
	return false
}
