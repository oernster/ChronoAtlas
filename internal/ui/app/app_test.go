package app

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"

	"chronoatlas/internal/application"
	"chronoatlas/internal/domain"
	"chronoatlas/internal/ui/layout"
	"chronoatlas/internal/ui/paint"
)

const ashCard = "card Ash: 100 CE to 1500 CE"

// FR-007 to FR-010: the buttons on the map and a finger drawn over it.
func TestTheMapMoves(t *testing.T) {
	t.Parallel()
	r := opened(t)
	button := func(i int) { r.tap(geo.Single.Button(i)) }
	button(layout.Further) // grey on the whole world
	button(layout.Closer)
	r.sees("map 1279 CE", "at 0 12", "further true")
	from := geo.Single.Map.Min.Add(image.Pt(400, 400))
	r.screen.Drag(surface.Drag{From: from, To: from.Add(image.Pt(-90, 0))})
	r.sees("map 1279 CE", "at 10 12")
	button(layout.World)
	r.sees("map 1279 CE", "at 0 12", "further false")
	r.place(geo.Single, 10, 10)
	r.sees(ashCard)
	button(layout.Closer)
	r.sees("at 10 10", ashCard)
}

// A finger that slides on a button, a card or a list still taps it.
func TestASlidingFingerTaps(t *testing.T) {
	t.Parallel()
	r := opened(t)
	slide := func(at image.Rectangle) {
		to := at.Min.Add(at.Size().Div(2))
		r.screen.Drag(surface.Drag{From: to.Add(image.Pt(-41, 0)), To: to})
	}
	slide(geo.Single.Button(layout.Closer))
	r.sees("further true")
	r.control(layout.NavYear)
	r.sees("pad")
	slide(geo.Pad.Keys[0].Box)
	r.sees(`"1"`)
	r.tap(geo.Reader.StoryBack)
	r.sees("map")
	r.control(layout.NavCompare)
	r.key(geo.Pad.Keys, "3", layout.Typing)
	r.key(geo.Pad.Keys, "0", layout.Typing)
	r.key(geo.Pad.Keys, "0", layout.Typing)
	r.key(geo.Pad.Keys, "", layout.CE)
	r.sees("map 300 CE", "beside 1279 CE")
	r.tap(geo.Pair[1].Button(layout.World))
	r.sees("further false")
	r.place(geo.Pair[0], 10, 10)
	r.sees(ashCard)
	slide(geo.Pair[0].CardParts().Close)
	r.sees("beside 1279 CE, 2 states at 0 12; closer")
	slide(geo.MenuControl)
	r.sees("menu")
	r.tap(geo.Menu[layout.MenuClose])
	testkit.Stopped(t, r.done)
}

// FR-012 to FR-015, FR-035: the arrows, the timeline and the number pad.
func TestGoingToAnotherYear(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.tap(geo.Single.Later)
	r.sees("map 1301 CE, 1 states")
	r.tap(geo.Single.Earlier)
	r.sees("map 200 CE, 2 states")
	r.screen.Tap(image.Pt(geo.Timeline.X(1500), geo.Timeline.Top+1))
	r.sees("map 1500 CE, 1 states")
	r.control(layout.NavYear)
	r.sees("pad " + application.YearTitle)
	r.key(geo.Pad.Keys, "5", layout.Typing)
	r.key(geo.Pad.Keys, "9", layout.Typing)
	r.key(geo.Pad.Keys, "", layout.Delete)
	r.key(geo.Pad.Keys, "0", layout.Typing)
	r.key(geo.Pad.Keys, "0", layout.Typing)
	r.key(geo.Pad.Keys, "0", layout.Typing)
	r.sees(`"5000"`)
	r.key(geo.Pad.Keys, "", layout.BCE)
	r.sees(`"": ` + application.NoteHeld())
	r.key(geo.Pad.Keys, "3", layout.Typing)
	r.key(geo.Pad.Keys, "2", layout.Typing)
	r.key(geo.Pad.Keys, "3", layout.Typing)
	r.key(geo.Pad.Keys, "", layout.BCE)
	r.sees("map 323 BCE, 0 states")
}

// FR-006, FR-016 to FR-020: the card, its list and the ways to close it.
func TestAPlace(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.tap(geo.Largest.Rows[0])
	r.sees(ashCard)
	parts := geo.Single.CardParts()
	r.tap(parts.Swatch) // nothing there
	r.tap(parts.Close)
	r.sees("map 1279 CE, 2 states at 0 12; closer")
	r.tap(geo.Largest.Rows[len(geo.Largest.Rows)-1]) // no state in that row
	r.place(geo.Single, 10, 10)
	r.sees(ashCard)
	r.place(geo.Single, -100, 0) // the sea
	r.sees("map 1279 CE, 2 states at 0 12; closer")
	r.place(geo.Single, 0, -20)
	r.sees("card " + application.NothingRecorded + ": in 1279 CE")
	r.tap(parts.Read) // there is no such button on it
	r.tap(parts.History)
	r.sees("list "+application.PlaceTitle, "1 rows")
	r.tap(geo.Reader.StoryBack)
	r.sees("map", application.NothingRecorded)
	r.place(geo.Single, 10, 10)
	r.sees(ashCard)
	r.tap(parts.History)
	r.sees("3 rows")
	r.tap(geo.Rows[1])
	r.sees("map 100 CE", ashCard)
}

// FR-024 to FR-026: two years side by side.
func TestComparing(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.control(layout.NavCompare)
	r.sees("pad " + application.CompareTitle)
	year := func(digits string) {
		for _, d := range digits {
			r.key(geo.Pad.Keys, string(d), layout.Typing)
		}
		r.key(geo.Pad.Keys, "", layout.CE)
	}
	year("1279")
	r.sees(application.NoteSame(1279))
	year("150")
	r.sees("map 150 CE, 1 states", "beside 1279 CE, 2 states")
	r.tap(geo.Pair[1].Later)
	r.sees("map 150 CE", "beside 1301 CE")
	r.tap(geo.Pair[0].Earlier)
	r.sees("map 3400 BCE, 0 states", "beside 1301 CE")
	r.screen.Tap(image.Pt(geo.Width/2, geo.PairCredits[0])) // nothing there
	r.tap(geo.Pair[1].Button(layout.Closer))
	r.sees("closer true, further true")
	r.control(layout.NavCompare)
	r.sees("map 1301 CE", "at 0 12; closer")
}

// FR-027 to FR-029: a state found by its letters.
func TestFinding(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.control(layout.NavFind)
	r.sees(`find "" 0, 0 rows`)
	r.key(geo.Keys, "z", layout.Typing)
	r.sees(`find "z" 0, 0 rows`)
	r.key(geo.Keys, "", layout.Delete)
	r.key(geo.Keys, "b", layout.Typing)
	r.key(geo.Keys, "", layout.Space)
	r.key(geo.Keys, "", layout.Delete)
	r.sees(`find "b" 0, 1 rows`)
	r.screen.Tap(image.Pt(1, 1)) // nothing there
	r.tap(geo.Found[0])
	r.sees("map 200 CE", "at 45 5", "card Birch Kingdom: 200 CE to 1300 CE")
}

// FR-030 to FR-032: a map kept is there after a restart, as is the last one
// shown; one that cannot be saved is said to be.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.control(layout.NavBookmarks)
	r.sees("list "+application.BookmarksTitle, "0 rows")
	r.tap(geo.Action)
	r.sees("1 rows: " + application.NoteKept)
	r.tap(geo.Reader.StoryBack)
	r.sees("map")
	r.tap(geo.Single.Later)
	r.sees("map 1301 CE")
	r.menu(layout.MenuClose)
	testkit.Stopped(t, r.done)

	again := newRig(t)
	again.store = r.store
	again.start()
	again.sees("map 1301 CE")
	again.control(layout.NavBookmarks)
	again.sees("1 rows")
	again.tap(geo.Rows[1]) // no row there
	again.tap(geo.Rows[0])
	again.sees("map 1279 CE")
	again.store.err = testkit.ErrDown
	again.control(layout.NavBookmarks)
	again.tap(paint.RemoveBox(geo.Rows[0]))
	again.sees("1 rows: " + application.NoteNotKept)
	again.store.err = nil
	again.tap(paint.RemoveBox(geo.Rows[0]))
	again.sees("0 rows: ")
}

// A list longer than a page is turned, stops at each end and stays within the
// layout the tablet is turned to.
func TestAListsPages(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for i := range len(geo.Rows) + 1 {
		r.store.Bookmarks = append(r.store.Bookmarks, application.Bookmark{Year: domain.Year(i + 1), View: domain.WholeWorld, Name: "Ash"})
	}
	r.start()
	r.sees("map")
	r.control(layout.NavBookmarks)
	r.sees("list Bookmarks 0")
	r.tap(geo.Reader.StoryPrev)
	r.tap(geo.Reader.StoryNext)
	r.sees("list Bookmarks 1")
	r.tap(geo.Reader.StoryNext)
	r.tap(paint.RemoveBox(geo.Rows[0]))
	r.sees("list Bookmarks 0", "10 rows")
}

// FR-034: whatever is showing is drawn for the way the tablet is turned and
// answers taps there.
func TestTurning(t *testing.T) {
	t.Parallel()
	r := opened(t)
	turned := func(l surface.Layout, parts ...string) {
		t.Helper()
		r.screen.Turn(t, l)
		if f := r.sees(parts...); f.Layout != l {
			t.Errorf("%v was not drawn turned", parts)
		}
	}
	wide := layout.Landscape
	r.place(geo.Single, 10, 10)
	r.sees(ashCard)
	turned(surface.Landscape, "map 1279 CE", "at 0 12", ashCard)
	r.tap(wide.Single.CardParts().History)
	r.sees("list " + application.PlaceTitle)
	turned(surface.Portrait, "list "+application.PlaceTitle)
	r.control(layout.NavYear)
	r.sees("pad")
	turned(surface.Landscape, "pad")
	r.key(wide.Pad.Keys, "7", layout.Typing)
	r.sees(`"7"`)
	turned(surface.Portrait, `"7"`)
	r.control(layout.NavFind)
	r.sees("find")
	turned(surface.Landscape, "find")
	r.key(wide.Keys, "a", layout.Typing)
	r.sees(`find "a" 0, 1 rows`)
	r.tap(wide.Reader.StoryBack)
	r.sees("map")
}

// FR-033: the corner menu; a drag made over it is not one of the map's.
func TestTheMenu(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.menu(layout.MenuAbout)
	r.sees("about")
	r.tap(geo.AboutBack)
	r.sees("menu")
	r.tap(geo.Menu[layout.MenuBack])
	r.sees("map 1279 CE")
	r.tap(geo.MenuControl)
	r.sees("menu")
	r.screen.Close()
	testkit.Stopped(t, r.done)
}
