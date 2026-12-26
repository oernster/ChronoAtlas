package app

import (
	"context"
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/paint"
	world "inkepoch/testkit"
)

var geo = layout.Portrait

// drawn is the real painter's geometry and measures, its frames naming what
// was drawn in place of the drawing.
type drawn struct{ *paint.Painter }

func (p drawn) frame(format string, args ...any) *image.RGBA {
	return testkit.Frame(p.Geometry().Width, p.Geometry().Height, format, args...)
}

func (p drawn) Maps(maps []application.Map, closer, further bool) *image.RGBA {
	var said []string
	for _, m := range maps {
		s := fmt.Sprintf("%s, %d states at %.0f %.0f", m.Year, len(m.Records), m.Frame.Middle.Lon, m.Frame.Middle.Lat)
		if m.Card != nil {
			s += fmt.Sprintf(", card %s: %s", m.Card.Name, m.Card.Under)
		}
		said = append(said, s)
	}
	return p.frame("map %s; closer %v, further %v", strings.Join(said, " beside "), closer, further)
}

func (p drawn) List(l application.List, page int, note string, _ int) *image.RGBA {
	return p.frame("list %s %d, %d rows: %s", l.Title, page, len(l.Rows), note)
}

func (p drawn) Find(entered string, l application.List, page int) *image.RGBA {
	return p.frame("find %q %d, %d rows", entered, page, len(l.Rows))
}

func (p drawn) Pad(pad application.Pad, _ int) *image.RGBA {
	return p.frame("pad %s %q: %s", pad.Title, pad.Digits, pad.Note)
}

func (p drawn) Article(r reading.Reading, l screens.StoryLayout, page int) *image.RGBA {
	held := 0
	for _, b := range r.View.Body {
		if b.Picture != nil {
			held++
		}
	}
	return p.frame("article %s %d/%d, %d pictures", r.Topic.Title, page, l.Pages(), held)
}

func (p drawn) Message(title, detail string) *image.RGBA {
	return p.frame("message %s: %s", title, detail)
}
func (p drawn) Menu() *image.RGBA                   { return p.frame("menu") }
func (p drawn) About(screens.About) *image.RGBA     { return p.frame("about") }
func (p drawn) Licence(story.View, int) *image.RGBA { return p.frame("licence") }

// store keeps the state.
type store struct {
	application.State
	err  error
	boom bool
}

func (s *store) Read() (application.State, error) { return s.State, nil }

func (s *store) Write(st application.State) error {
	if s.boom {
		panic("store bug")
	}
	if s.err == nil {
		s.State = st
	}
	return s.err
}

// rig is an app over the made-up world and the tablet it runs on.
type rig struct {
	t      *testing.T
	screen *testkit.Screen
	lib    *testkit.Library
	web    *testkit.Web
	store  *store
	holds  testkit.Holds
	log    *testkit.Log
	done   chan struct{}
}

func newRig(t *testing.T) *rig {
	return &rig{t: t, screen: testkit.NewScreen(surface.Portrait), lib: testkit.NewLibrary(), web: testkit.NewWeb(),
		store: &store{}, log: &testkit.Log{}, done: make(chan struct{})}
}

// start runs the app until the test ends.
func (r *rig) start() {
	r.t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		r.t.Fatal(err)
	}
	atlas := world.World()
	painter := func(g layout.Geometry) Painter { return drawn{paint.New(g, fonts, screens.About{}, atlas)} }
	ctx, cancel := context.WithCancel(context.Background())
	a := New(Deps{
		Desk:  application.Open(atlas, r.store, r.log),
		Stock: reading.Stock{Source: r.web, Library: r.lib, Pictures: r.web, Log: r.log},
		Has:   paint.Has(fonts), Log: r.log,
		Painters: Painters{Landscape: painter(layout.Landscape), Portrait: painter(layout.Portrait)},
		Screen:   r.screen, After: time.After, Awake: r.holds.Hold,
	})
	go func() {
		defer close(r.done)
		a.Run(ctx)
	}()
	r.t.Cleanup(func() { cancel(); testkit.Stopped(r.t, r.done) })
}

// opened is the app running, its first map shown.
func opened(t *testing.T) *rig {
	r := newRig(t)
	r.start()
	r.sees("map 1279 CE, 2 states")
	return r
}

func (r *rig) sees(parts ...string) testkit.Shown {
	r.t.Helper()
	return r.screen.Sees(r.t, parts...)
}

func (r *rig) tap(at image.Rectangle) { r.screen.TapIn(at) }

// control taps a control along the foot.
func (r *rig) control(i int) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		r.t.Fatal(err)
	}
	r.tap(paint.New(geo, fonts, screens.About{}, nil).NavCells(screens.NoControl, false)[i])
}

func (r *rig) menu(button int) {
	r.t.Helper()
	r.tap(geo.MenuControl)
	r.sees("menu")
	r.tap(geo.Menu[button])
}

// place taps a place on the whole world's map in pn.
func (r *rig) place(pn layout.Panel, lon, lat float64) {
	x, y := domain.World.On(domain.WholeWorld, pn.Map.Dx(), pn.Map.Dy()).Pixel(geography.Place{Lon: lon, Lat: lat})
	r.screen.Tap(image.Pt(int(x), int(y)).Add(pn.Map.Min))
}

// key taps the key that types s, else the one that does what does says.
func (r *rig) key(board []keys.Key, s string, does keys.Doing) {
	r.t.Helper()
	for _, k := range board {
		if k.Types == s && k.Does == does {
			r.tap(k.Box)
			return
		}
	}
	r.t.Fatalf("no key types %q or does %d", s, does)
}
