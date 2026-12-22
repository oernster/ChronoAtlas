// Package app is the atlas's run loop: it draws the map and the screens over
// it in the layout the tablet is held in, answers taps and drags and has the
// articles asked for fetched beside it.
package app

import (
	"context"
	"fmt"
	"image"
	"time"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"chronoatlas/internal/application"
	"chronoatlas/internal/ui/layout"
)

// InternalFault titles the screen that says the app itself failed.
const InternalFault = "ChronoAtlas hit a problem"

// DragLeast is how far a finger moves before it drags the map rather than
// tapping it (FR-009).
const DragLeast = 40

// Painter draws the atlas's frames in one layout.
type Painter interface {
	screens.Drawer
	Geometry() layout.Geometry
	Message(title, detail string) *image.RGBA

	Maps(maps []application.Map, closer, further bool) *image.RGBA
	NavCells(marked int, comparing bool) []image.Rectangle

	List(l application.List, page int, note string, marked int) *image.RGBA
	Find(entered string, l application.List, page int) *image.RGBA
	Pad(p application.Pad, marked int) *image.RGBA

	Lay(v story.View) screens.StoryLayout
	Article(r reading.Reading, l screens.StoryLayout, page int) *image.RGBA
}

// Painters are the painters for both layouts (FR-034).
type Painters struct{ Landscape, Portrait Painter }

// For is the painter for layout l.
func (p Painters) For(l surface.Layout) Painter {
	if l == surface.Portrait {
		return p.Portrait
	}
	return p.Landscape
}

// Screen is the tablet's screen, which tells a drag from a tap.
type Screen interface {
	screens.Screen
	// Drags are the moves of at least least pixels, from when it is first
	// asked for.
	Drags(least int) <-chan surface.Drag
}

// Deps are the collaborators the composition root hands over.
type Deps struct {
	Desk  *application.Desk
	Stock reading.Stock
	// Has reports whether the font has a letter.
	Has      func(rune) bool
	Log      application.Logger
	Painters Painters
	Screen   Screen
	// After waits; time.After in production.
	After func(time.Duration) <-chan time.Time
	// Awake keeps the tablet from sleeping until release is called.
	Awake func() (release func())
	Info  screens.Info
}

// kind is what is showing.
type kind int

const (
	onMap kind = iota
	onPad
	onFind
	onBookmarks
	onHistory
	onArticle
)

// App runs one session. Only the run loop's goroutine touches it; the work
// beside the loop answers through channels.
type App struct {
	d     Deps
	drags <-chan surface.Drag
	// over is the screen showing, page the page of it, note a line said on it
	// until the next tap.
	over kind
	page int
	note string
	// pad is the year being entered; entered the letters of the search.
	pad     application.Pad
	entered string

	pictures *reader.Loader
	article  reader.Article
	fetcher  *reader.Fetcher
}

// New builds the run loop.
func New(d Deps) *App {
	read := func(ctx context.Context, w reader.Want) (image.Image, error) {
		return d.Stock.Pictures.Picture(ctx, w.Link)
	}
	return &App{d: d, drags: d.Screen.Drags(DragLeast), pictures: reader.NewLoader(read, d.Awake, d.Log), fetcher: reader.NewFetcher(d.Stock, d.Awake, d.Log)}
}

// Run shows the atlas until ctx ends, the window closes or the menu closes it.
func (a *App) Run(ctx context.Context) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	a.draw(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.d.Screen.Closed():
			return
		case <-a.d.Screen.Turns():
			a.draw(ctx)
		case f := <-a.fetcher.Fetched():
			a.tookArticle(ctx, f)
		case b := <-a.pictures.Loaded():
			a.tookPictures(ctx, b)
		case d := <-a.drags:
			if a.drag(ctx, d) {
				return
			}
		case p := <-a.d.Screen.Taps():
			if a.tap(ctx, p) {
				return
			}
		}
	}
}

// draw shows what is showing in the layout the screen is in.
func (a *App) draw(ctx context.Context) {
	a.guard(func() {
		p := a.painter()
		var frame *image.RGBA
		switch a.over {
		case onPad:
			frame = p.Pad(a.pad, a.marked())
		case onFind:
			l, _ := a.d.Desk.FindList(a.entered)
			a.hold(len(l.Rows), len(p.Geometry().Found))
			frame = p.Find(a.entered, l, a.page)
		case onBookmarks, onHistory:
			l := a.list()
			a.hold(len(l.Rows), len(p.Geometry().Rows))
			frame = p.List(l, a.page, a.note, a.marked())
		case onArticle:
			a.page = a.article.Turn(ctx, a.pictures, nil, p.Shared().Layout, p.Lay, a.page)
			frame = p.Article(a.article.Reading, a.article.Laid, a.page)
		default:
			closer, further := a.d.Desk.Zooms()
			frame = p.Maps(a.noted(a.d.Desk.Maps(a.mapSize(p))), closer, further)
		}
		a.session().Show(frame)
	})
}

// list is the list showing.
func (a *App) list() application.List {
	if a.over == onBookmarks {
		return a.d.Desk.BookmarkList()
	}
	l, _ := a.d.Desk.PlaceList()
	return l
}

// hold keeps the page showing within n entries at per a page.
func (a *App) hold(n, per int) { a.page = min(a.page, screens.Pages(n, per)-1) }

// marked is the control along the foot that led to what is showing.
func (a *App) marked() int {
	switch {
	case a.over == onFind:
		return layout.NavFind
	case a.over == onBookmarks:
		return layout.NavBookmarks
	case a.over == onPad && a.pad.Title == application.CompareTitle:
		return layout.NavCompare
	case a.over == onPad:
		return layout.NavYear
	}
	return screens.NoControl
}

// panels are the places of the maps showing.
func (a *App) panels(p Painter) []layout.Panel {
	maps := 1
	if a.d.Desk.Comparing() {
		maps = len(p.Geometry().Pair)
	}
	return p.Geometry().Panels(maps)
}

// mapSize is the size of each map showing.
func (a *App) mapSize(p Painter) image.Point { return a.panels(p)[0].Map.Size() }

// painter is the painter for the layout the screen is in now.
func (a *App) painter() Painter { return a.d.Painters.For(a.d.Screen.Layout()) }

// session runs the shared screens on this app's screen.
func (a *App) session() screens.Session {
	return screens.Session{
		Screen: a.d.Screen, Drawer: func() screens.Drawer { return a.painter() },
		After: a.d.After, Guard: a.guard, Log: a.d.Log,
	}
}

// guard runs work, turning a panic into a log line and a screen that says so.
func (a *App) guard(work func()) {
	defer func() {
		if p := recover(); p != nil {
			a.fault(fmt.Sprint(p))
		}
	}()
	work()
}

func (a *App) fault(detail string) {
	a.d.Log.Printf("panic: %s", detail)
	a.session().Show(a.painter().Message(InternalFault, detail))
}
