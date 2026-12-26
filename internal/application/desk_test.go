package application

import (
	"errors"
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/geography"

	"inkepoch/internal/domain"
	"inkepoch/testkit"
)

var (
	errFull = errors.New("disk full")
	size    = image.Pt(2160, 1088)
)

type logLines struct{ lines []string }

func (l *logLines) Printf(format string, args ...any) {
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

type memory struct {
	State
	readErr, writeErr error
}

func (m *memory) Read() (State, error) { return m.State, m.readErr }

func (m *memory) Write(s State) error {
	if m.writeErr == nil {
		m.State = s
	}
	return m.writeErr
}

func desk(m *memory) (*Desk, *logLines) {
	log := &logLines{}
	return Open(testkit.World(), m, log), log
}

// pixel is where a place is on the map showing.
func pixel(d *Desk, lon, lat float64) image.Point {
	x, y := d.frame(size).Pixel(geography.Place{Lon: lon, Lat: lat})
	return image.Pt(int(x), int(y))
}

// FR-032: the atlas opens on the whole world in 1279, then where it was left.
func TestTheDeskOpensAsItWasLeft(t *testing.T) {
	t.Parallel()
	m := &memory{}
	d, _ := desk(m)
	if maps := d.Maps(size); len(maps) != 1 || maps[0].Year != FirstYear || maps[0].Frame.View != domain.WholeWorld || Count(maps[0]) != "2 on this map" || maps[0].Card != nil {
		t.Fatalf("first shown %+v", maps)
	}
	d.Tap(0, size, pixel(d, 10, 10))
	d.Zoom(size, 1)
	d.Go(500)
	view := d.view
	d, _ = desk(m)
	if d.years[0] != 500 || d.view != view || d.view.Zoom != 1 {
		t.Errorf("left at %v in %+v, opened at %v in %+v", 500, view, d.years, d.view)
	}
	bad := &memory{State: State{Year: 9999, Bookmarks: []Bookmark{{Year: 0}, {Year: 5, View: geography.View{Zoom: 99}}}}, readErr: errFull}
	d, log := desk(bad)
	if d.years[0] != FirstYear || len(d.marks) != 1 || d.marks[0].View.Zoom != domain.World.MostZoom || len(log.lines) != 1 {
		t.Errorf("from a damaged state: %v, %+v, log %q", d.years, d.marks, log.lines)
	}
}

// FR-012 to FR-014: arrows lead to the nearest change and nowhere past the
// last.
func TestMovingThroughTime(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	if !d.Step(0, size, domain.Later) || d.years[0] != 1301 {
		t.Errorf("later than 1279 is %s", d.years[0])
	}
	d.Go(1501)
	if m := d.Maps(size)[0]; m.Later || !m.Earlier || len(m.Records) != 0 || d.Step(0, size, domain.Later) {
		t.Errorf("at the last change the map is %+v", m)
	}
}

// FR-007 to FR-010.
func TestMovingOverTheMap(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	if d.Zoom(size, -1) {
		t.Error("the whole world drew smaller")
	}
	if closer, further := d.Zooms(); !closer || further {
		t.Error("the whole world's buttons are wrong")
	}
	d.Zoom(size, 1)
	if d.view.Middle != domain.WholeWorld.Middle {
		t.Errorf("with nothing tapped the middle went to %v", d.view.Middle)
	}
	d.World()
	d.Tap(0, size, pixel(d, 10, 10))
	d.Zoom(size, 1)
	d.Zoom(size, 1)
	p, _ := d.Place()
	if at := pixel(d, p.Lon, p.Lat); at != size.Div(2) {
		t.Errorf("the place tapped is drawn at %v", at)
	}
	d.Drag(size, image.Pt(-300, 0))
	if at := pixel(d, p.Lon, p.Lat); at != size.Div(2).Sub(image.Pt(300, 0)) {
		t.Errorf("dragged, it is at %v", at)
	}
}

// FR-016 to FR-019.
func TestTheCard(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	card := func() Card { return *d.Maps(size)[0].Card }
	d.Tap(0, size, pixel(d, 45, 5))
	if c := card(); !c.Recorded || c.Record != 1 || c.Name != "Birch Kingdom" || c.Under != "200 CE to 1300 CE" {
		t.Errorf("Birch's card %+v", c)
	}
	d.Go(1400)
	if c := card(); c.Recorded || c.Name != "Nothing recorded here" || c.Under != "in 1400 CE" {
		t.Errorf("a century on %+v", c)
	}
	d.Tap(0, size, pixel(d, -100, 0))
	if _, ok := d.Place(); ok {
		t.Error("the sea kept the card")
	}
	d.Tap(0, size, pixel(d, 5, -20))
	if _, ok := d.Place(); !ok {
		t.Error("unrecorded land has no card")
	}
	d.Close()
	if d.Maps(size)[0].Card != nil {
		t.Error("the card stayed")
	}
	d.Pick(0)
	if c := card(); c.Record != 0 {
		t.Errorf("picking Ash shows %+v", c)
	}
}

// FR-020: the place's list, each line leading to its first year.
func TestThePlacesList(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	if l, years := d.PlaceList(); len(l.Rows) != 0 || years != nil {
		t.Error("a list with nothing tapped")
	}
	d.Visit(1000) // nothing tapped: the year alone changes
	if d.view != domain.WholeWorld || d.years[0] != 1000 {
		t.Errorf("visited %v", d.years)
	}
	d.Pick(1)
	d.Zoom(size, 1)
	l, years := d.PlaceList()
	want := []Row{{NoHue, "nothing recorded", "3400 BCE to 199 CE", false}, {5, "Birch Kingdom", "200 CE to 1300 CE", false}, {NoHue, "nothing recorded", "1301 CE to 2024 CE", false}}
	if !slices.Equal(l.Rows, want) || !slices.Equal(years, []domain.Year{domain.FirstYear, 200, 1301}) {
		t.Errorf("rows %+v, years %v", l.Rows, years)
	}
	d.Visit(years[1])
	if p, _ := d.Place(); d.years[0] != 200 || d.view.Middle != p {
		t.Errorf("visited %s in %+v", d.years[0], d.view)
	}
}

// FR-024 to FR-026: two years of one view, the earlier first, each with its
// own arrows, neither passing the other.
func TestComparing(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	if d.Compare(FirstYear) || d.Comparing() {
		t.Error("a year was compared with itself")
	}
	if !d.Compare(150) || !d.Comparing() {
		t.Fatal("two years were not compared")
	}
	maps := d.Maps(size)
	if maps[0].Year != 150 || maps[1].Year != FirstYear || maps[0].Frame != maps[1].Frame {
		t.Errorf("maps of %s and %s", maps[0].Year, maps[1].Year)
	}
	d.Step(0, size, domain.Later)
	if d.years[0] != 200 || d.years[1] != FirstYear {
		t.Errorf("after the first's arrow %v", d.years)
	}
	if d.Step(1, size, domain.Earlier) {
		t.Errorf("the later year reached the earlier: %v", d.years)
	}
	d.Alone()
	if d.Comparing() || d.years[0] != FirstYear {
		t.Errorf("alone the year is %v", d.years)
	}
	d.Compare(1400)
	if d.Step(0, size, domain.Later); d.years[0] != 1301 {
		t.Errorf("years %v", d.years)
	}
	d.Compare(1301 + 1)
	if d.Maps(size)[0].Later {
		t.Error("the earlier year's arrow leads past the later")
	}
}

// FR-027 to FR-029.
func TestFindingAState(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	l, found := d.FindList("king")
	if !slices.Equal(found, []int{1}) || l.Rows[0] != (Row{5, "Birch Kingdom", "200 CE to 1300 CE", false}) || l.Empty != "" {
		t.Errorf("found %v, %+v", found, l)
	}
	if l, _ := d.FindList("zzz"); l.Empty != "No state has a word starting with zzz." {
		t.Errorf("nothing found says %q", l.Empty)
	}
	if l, _ := d.FindList(""); l.Empty != "" || len(l.Rows) != 0 {
		t.Errorf("nothing typed gives %+v", l)
	}
	d.ShowState(1, size)
	m := d.Maps(size)[0]
	if m.Year != 200 || !m.Frame.Box().Holds(d.Atlas.RecordBox(1)) || m.Card == nil || m.Card.Record != 1 {
		t.Errorf("shown as %+v", m)
	}
}

// FR-030, FR-031.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	m := &memory{}
	d, _ := desk(m)
	if l := d.BookmarkList(); l.Empty != NoBookmarks || l.Action != KeepLabel || len(l.Rows) != 0 {
		t.Errorf("no bookmarks list as %+v", l)
	}
	d.Keep(size)
	d.Go(50)
	d.Keep(size)
	d.Go(FirstYear)
	if note := d.Keep(size); note != NoteKept {
		t.Errorf("keeping says %q", note)
	}
	d, _ = desk(m)
	want := []Row{{NoHue, "1279 CE", "Largest: Ash", true}, {NoHue, "50 CE", "Largest: no state on it", true}}
	if l := d.BookmarkList(); !slices.Equal(l.Rows, want) || len(d.Bookmarks()) != 2 {
		t.Errorf("after a restart %+v", l.Rows)
	}
	d.Pick(0)
	d.ShowBookmark(1)
	if _, card := d.Place(); d.years[0] != 50 || card {
		t.Errorf("shown %v, card %v", d.years, card)
	}
	m.writeErr = errFull
	if note := d.Drop(0); note != NoteNotKept || len(d.marks) != 2 {
		t.Errorf("a failed removal says %q and leaves %d", note, len(d.marks))
	}
	m.writeErr = nil
	if note := d.Drop(0); note != "" || len(d.marks) != 1 || d.marks[0].Year != 50 {
		t.Errorf("a removal says %q and leaves %+v", note, d.marks)
	}
}

// FR-015, FR-026, FR-035: the number pad.
func TestTheNumberPad(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	typed := func(title string, digits ...string) Pad {
		p := Pad{Title: title, Note: "old"}
		for _, n := range digits {
			p = p.Typed(n)
		}
		return p
	}
	if _, ok := d.Enter(typed(YearTitle, "3", "2", "3"), domain.BCE); !ok || d.years[0] != -323 {
		t.Errorf("323 BCE shows %v", d.years)
	}
	p, ok := d.Enter(typed(YearTitle, "5", "0", "0", "0"), domain.BCE)
	if ok || p.Note != "The atlas runs from 3400 BCE to 2024 CE." || p.Digits != "" || d.years[0] != -323 {
		t.Errorf("5000 BCE gives %+v, %v", p, ok)
	}
	if _, ok := d.Enter(typed(YearTitle), domain.CE); ok {
		t.Error("no digits were taken for a year")
	}
	if p, ok := d.Enter(typed(CompareTitle, "3", "2", "3"), domain.BCE); ok || p.Note != "323 BCE is already showing." {
		t.Errorf("the same year gives %+v", p)
	}
	if _, ok := d.Enter(typed(CompareTitle, "1", "1", "7"), domain.CE); !ok || !slices.Equal(d.years, []domain.Year{-323, 117}) {
		t.Errorf("comparing gives %v", d.years)
	}
	if p := typed(YearTitle, "1", "2", "3", "4", "5"); p.Digits != "1234" || p.Note != "" || p.Deleted().Digits != "123" || (Pad{}).Deleted().Digits != "" {
		t.Errorf("typing gives %+v", p)
	}
	if one := Years(domain.Span{From: 5, To: 5}); one != "5 CE" || strings.Contains(one, "to") {
		t.Errorf("one year reads %q", one)
	}
}

// FR-027: the search's letters as they are entered.
func TestTheSearchsLetters(t *testing.T) {
	t.Parallel()
	full := strings.Repeat("a", mostLetters)
	for _, c := range []struct {
		letters, types string
		deletes        bool
		want           string
	}{{"fr", "a", false, "fra"}, {"new", "", false, "new "}, {"fr", "", true, "f"}, {"", "", true, ""}, {full, "b", false, full}} {
		if got := Entered(c.letters, c.types, c.deletes); got != c.want {
			t.Errorf("%q with %q, deleting %v: %q", c.letters, c.types, c.deletes, got)
		}
	}
}

// FR-021: a state's article is the one the source names, else that of its
// name.
func TestAStatesArticle(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	if d.Topic(0) != "Ash (state)" || d.Topic(1) != "Birch Kingdom" {
		t.Errorf("articles %q and %q", d.Topic(0), d.Topic(1))
	}
}
