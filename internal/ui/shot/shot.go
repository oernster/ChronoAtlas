// Package shot draws the atlas's screens as the tablet shows them, one of each
// in both layouts. They are the pictures in the README and on the project
// site, written by cmd/screenshot; they are also how a change to a screen is
// looked at.
package shot

import (
	"image"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/paint"
)

// Shot is one picture and the file name it is saved under.
type Shot struct {
	Name  string
	Image *image.RGBA
}

// nowhere keeps no state.
type nowhere struct{}

func (nowhere) Read() (application.State, error) { return application.State{}, nil }
func (nowhere) Write(application.State) error    { return nil }

// The places and years shown.
var (
	rome   = geography.Place{Lon: 12.5, Lat: 41.9}
	mexico = geography.Place{Lon: -99.1, Lat: 19.4}
)

const (
	empire     = 117
	romeZoom   = 2
	revolution = 1914 // nothing is recorded in Mexico from 1913 to 1919
	firstEra   = 1
	secondEra  = 500
	sought     = "fran"
)

// Draw draws the screens over atlas.
func Draw(atlas *domain.Atlas, about screens.About, log application.Logger) ([]Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	var out []Shot
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		p := paint.New(g, fonts, about, atlas)
		size := g.Single.Map.Size()
		d := application.Open(atlas, nowhere{}, log)
		add := func(name string, img *image.RGBA) {
			out = append(out, Shot{"inkepoch-" + name + "-" + string(g.Layout) + ".png", img})
		}
		maps := func(name string, size image.Point) {
			closer, further := d.Zooms()
			add(name, p.Maps(d.Maps(size), closer, further))
		}
		maps("world", size)

		d.Go(empire)
		whole := domain.World.On(domain.WholeWorld, size.X, size.Y)
		x, y := whole.Pixel(rome)
		d.Tap(0, size, image.Pt(int(x), int(y)))
		for range romeZoom {
			d.Zoom(size, 1)
		}
		maps("place", size)
		history, _ := d.PlaceList()
		add("history", p.List(history, 0, "", screens.NoControl))
		note := d.Keep(size)
		add("bookmarks", p.List(d.BookmarkList(), 0, note, layout.NavBookmarks))

		d.World()
		d.Go(revolution)
		x, y = whole.Pixel(mexico)
		d.Tap(0, size, image.Pt(int(x), int(y)))
		maps("unrecorded", size)
		d.ShowBookmark(0)
		x, y = d.Maps(size)[0].Frame.Pixel(rome)
		d.Tap(0, size, image.Pt(int(x), int(y)))

		pair := g.Pair[0].Map.Size()
		d.Go(firstEra)
		d.Compare(secondEra)
		maps("compare-card", pair)
		d.Close()
		maps("compare", pair)

		found, _ := d.FindList(sought)
		add("find", p.Find(sought, found, 0))
		add("pad", p.Pad(application.Pad{Title: application.YearTitle}.Typed("3").Typed("2"), layout.NavYear))
	}
	return out, nil
}
