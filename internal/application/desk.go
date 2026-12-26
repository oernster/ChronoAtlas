// Package application is what the atlas does: the maps on the desk and every
// way the reader changes them, the lists and the words the pages show. It
// reaches the disk only through the port below.
package application

import (
	"fmt"
	"image"
	"slices"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/geography"

	"inkepoch/internal/domain"
)

// Logger is where failures go.
type Logger = logging.Logger

// FirstYear is the map shown the first time the atlas opens (FR-032).
const FirstYear domain.Year = 1279

// Bookmark is a kept map: its year, its view and the largest state on it
// (FR-030).
type Bookmark struct {
	Year domain.Year
	View geography.View
	Name string
}

// shows reports whether b is the map of o.
func (b Bookmark) shows(o Bookmark) bool { return b.Year == o.Year && b.View == o.View }

// State is what the atlas remembers when it is closed.
type State struct {
	Year      domain.Year
	View      geography.View
	Bookmarks []Bookmark
}

// Store keeps the state.
type Store interface {
	// Read is the state kept; the zero one when there is none.
	Read() (State, error)
	Write(State) error
}

// Desk is what is showing: one map, else two years of one view side by side.
// Only the run loop uses it.
type Desk struct {
	Atlas *domain.Atlas
	store Store
	log   Logger

	years []domain.Year
	// own is the place in years of the one shown before comparing.
	own  int
	view geography.View
	// place is the spot tapped, none while no card is showing.
	place *geography.Place
	marks []Bookmark
}

// Open is the desk as it was left (FR-032). A state that cannot be read is
// logged and starts afresh.
func Open(a *domain.Atlas, store Store, log Logger) *Desk {
	st, err := store.Read()
	if err != nil {
		log.Printf("the last map: %v", err)
	}
	d := &Desk{Atlas: a, store: store, log: log, years: []domain.Year{FirstYear}, view: domain.WholeWorld}
	if st.Year.Held() {
		d.years[0], d.view = st.Year, domain.World.Usable(st.View)
	}
	for _, b := range st.Bookmarks {
		if b.Year.Held() {
			b.View = domain.World.Usable(b.View)
			d.marks = append(d.marks, b)
		}
	}
	return d
}

// save keeps the desk as it is, logging a failure.
func (d *Desk) save() error {
	err := d.store.Write(State{Year: d.years[d.own], View: d.view, Bookmarks: d.marks})
	if err != nil {
		d.log.Printf("keeping the map: %v", err)
	}
	return err
}

// Map is one map worked out for drawing: Records are those on it, the
// largest first; Earlier and Later say whether its arrows lead anywhere. Card
// is that of the place tapped; none when nothing is.
type Map struct {
	Year           domain.Year
	Frame          geography.Frame
	Records        []int
	Earlier, Later bool
	Card           *Card
}

// Card is what is known of the place tapped in one year. Record is the one
// holding it, only when Recorded. Under is its second line: the years the
// state is recorded, else what is being done about its article.
type Card struct {
	Place    geography.Place
	Recorded bool
	Record   int
	Name     string
	Under    string
}

// Comparing reports whether two maps are showing.
func (d *Desk) Comparing() bool { return len(d.years) > 1 }

// Zooms reports whether the map can be drawn closer and further out.
func (d *Desk) Zooms() (closer, further bool) {
	return d.view.Zoom < domain.World.MostZoom, d.view.Zoom > 0
}

// Maps are the maps showing, each of size (FR-001, FR-024).
func (d *Desk) Maps(size image.Point) []Map {
	f := d.frame(size)
	out := make([]Map, len(d.years))
	for i, y := range d.years {
		m := Map{Year: y, Frame: f, Records: d.Atlas.In(y, f.Box())}
		_, m.Earlier = d.step(i, f, domain.Earlier)
		_, m.Later = d.step(i, f, domain.Later)
		if d.place != nil {
			m.Card = d.card(*d.place, y)
		}
		out[i] = m
	}
	return out
}

func (d *Desk) frame(size image.Point) geography.Frame {
	return domain.World.On(d.view, size.X, size.Y)
}

func (d *Desk) card(p geography.Place, y domain.Year) *Card {
	i, ok := d.Atlas.At(p, y)
	if !ok {
		return &Card{Place: p, Name: NothingRecorded, Under: fmt.Sprintf(inYear, y)}
	}
	r := d.Atlas.Records[i]
	return &Card{Place: p, Recorded: true, Record: i, Name: d.Atlas.States[r.State].Name, Under: Years(d.Atlas.StateSpan(r.State))}
}

// Topic is the title of the article about the state of a record: the one the
// source names, else the state's own name.
func (d *Desk) Topic(record int) string {
	r := d.Atlas.Records[record]
	if r.Article != "" {
		return r.Article
	}
	return d.Atlas.States[r.State].Name
}

// step is the year map i's arrow leads to. While comparing, the earlier map
// stays the earlier: neither arrow reaches the other map's year.
func (d *Desk) step(i int, f geography.Frame, dir domain.Direction) (domain.Year, bool) {
	y, ok := d.Atlas.Change(d.years[i], f.Box(), dir)
	if !ok || (i+1 < len(d.years) && y >= d.years[i+1]) || (i > 0 && y <= d.years[i-1]) {
		return d.years[i], false
	}
	return y, true
}

// Step moves map i to the nearest change in a direction (FR-012, FR-025);
// false when there is none (FR-013).
func (d *Desk) Step(i int, size image.Point, dir domain.Direction) bool {
	y, ok := d.step(i, d.frame(size), dir)
	if ok {
		d.years[i] = y
		_ = d.save()
	}
	return ok
}

// Go shows the map of y, keeping the view (FR-014, FR-015).
func (d *Desk) Go(y domain.Year) {
	d.years, d.own = []domain.Year{y}, 0
	_ = d.save()
}

// Compare shows y beside the year showing; false when it is the same year
// (FR-024, FR-026).
func (d *Desk) Compare(y domain.Year) bool {
	was := d.years[d.own]
	if y == was {
		return false
	}
	d.years = []domain.Year{min(y, was), max(y, was)}
	d.own = slices.Index(d.years, was)
	return true
}

// Alone goes back from two maps to the one shown before.
func (d *Desk) Alone() { d.Go(d.years[d.own]) }

// Zoom draws the maps at twice their scale, else half (FR-007): about the
// place tapped, else the middle. It is false past a limit (FR-008).
func (d *Desk) Zoom(size image.Point, by int) bool {
	about := d.frame(size).Middle
	if d.place != nil {
		about = *d.place
	}
	v, ok := domain.World.Zoomed(d.view, by, about)
	if ok {
		d.view = v
		_ = d.save()
	}
	return ok
}

// World shows the whole world (FR-010).
func (d *Desk) World() {
	d.view = domain.WholeWorld
	_ = d.save()
}

// Drag pulls the maps by some pixels (FR-009).
func (d *Desk) Drag(size, by image.Point) {
	d.view = domain.World.Dragged(d.frame(size), by.X, by.Y)
	_ = d.save()
}

// Tap marks the spot at a pixel of map i and shows its card; the sea takes
// the card away (FR-016, FR-017, FR-018).
func (d *Desk) Tap(i int, size, at image.Point) {
	const half = 0.5 // the middle of the pixel
	p := d.frame(size).Place(float64(at.X)+half, float64(at.Y)+half)
	if _, held := d.Atlas.At(p, d.years[i]); !held && !d.Atlas.OnLand(p) {
		d.place = nil
		return
	}
	d.place = &p
}

// Close takes the card away (FR-018).
func (d *Desk) Close() { d.place = nil }

// Place is the spot tapped; false when no card is showing.
func (d *Desk) Place() (geography.Place, bool) {
	if d.place == nil {
		return geography.Place{}, false
	}
	return *d.place, true
}

// Pick shows the card of a record, its mark on the state's widest part
// (FR-006).
func (d *Desk) Pick(record int) {
	p := d.Atlas.Inside(record)
	d.place = &p
}

// Visit shows the map of y with the place tapped in its middle (FR-020).
func (d *Desk) Visit(y domain.Year) {
	if p, ok := d.Place(); ok {
		d.view.Middle = p
	}
	d.Go(y)
}

// ShowState shows a state whole in the year it was largest, with its card
// (FR-029). size is that of a single map.
func (d *Desk) ShowState(state int, size image.Point) {
	r := d.Atlas.Largest(state)
	d.view = domain.World.Round(d.Atlas.RecordBox(r), size.X, size.Y)
	d.Pick(r)
	d.Go(d.Atlas.Records[r].From)
}

// Bookmarks are the maps kept, the latest first.
func (d *Desk) Bookmarks() []Bookmark { return slices.Clone(d.marks) }

// Keep bookmarks the map showing (FR-030) and answers what to tell the
// reader. One kept before moves to the front.
func (d *Desk) Keep(size image.Point) (note string) {
	b := Bookmark{Year: d.years[d.own], View: d.view, Name: NoStates}
	if on := d.Atlas.In(b.Year, d.frame(size).Box()); len(on) > 0 {
		b.Name = d.Atlas.States[d.Atlas.Records[on[0]].State].Name
	}
	rest := slices.DeleteFunc(slices.Clone(d.marks), b.shows)
	return d.remember(append([]Bookmark{b}, rest...), NoteKept)
}

// Drop removes the bookmark at i.
func (d *Desk) Drop(i int) (note string) {
	return d.remember(slices.Delete(slices.Clone(d.marks), i, i+1), "")
}

// remember makes marks the bookmarks once they are saved; when they cannot be
// they stay as they were and the reader is told (FR-031).
func (d *Desk) remember(marks []Bookmark, note string) string {
	was := d.marks
	d.marks = marks
	if d.save() != nil {
		d.marks = was
		return NoteNotKept
	}
	return note
}

// ShowBookmark shows the map kept at i.
func (d *Desk) ShowBookmark(i int) {
	d.view, d.place = d.marks[i].View, nil
	d.Go(d.marks[i].Year)
}
