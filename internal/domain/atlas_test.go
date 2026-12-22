package domain

import (
	"math"
	"slices"
	"testing"
)

// square is a square of land, side degrees wide, its south-west corner at
// west, south.
func square(west, south, side int16) Ring {
	const u = UnitsPerDegree
	w, s, d := west*u, south*u, side*u
	return NewRing([]Point{{w, s}, {w + d, s}, {w + d, s + d}, {w, s + d}})
}

// The sample world: a land 40 degrees wide with a lake in it, on which
//
//   - Ash holds the west from 100 BCE to 99, then a larger west from 100 to 199
//   - Birch holds a square in the east from 50 to 149, with a hole in it
//   - Cedar holds the hole from 60 to 99
//   - Ash's first ring comes back as Birch's from 300 to 400
const (
	ash = iota
	birch
	cedar
)

func sample() *Atlas {
	return NewAtlas(Source{
		Rings:  []Ring{square(0, 0, 10), square(0, 0, 14), square(20, 0, 10), square(24, 4, 2), square(-5, -5, 40), square(1, 20, 2)},
		States: []State{{Name: "Ash"}, {Name: "Birch Kingdom", Hue: 1}, {Name: "Đại Cedar", Hue: 2}},
		Records: []Record{
			{State: ash, From: -100, To: 99, Area: 10, Article: "Ash", Rings: []int{0}},
			{State: ash, From: 100, To: 199, Area: 20, Rings: []int{1}},
			{State: birch, From: 50, To: 149, Area: 9, Rings: []int{2, 3}},
			{State: cedar, From: 60, To: 99, Area: 1, Rings: []int{3}},
			{State: birch, From: 300, To: 400, Area: 10, Rings: []int{0}},
		},
		Land: []int{4}, Lakes: []int{5},
	})
}

var everywhere = Box{-10000, -10000, 10000, 10000}

// degrees is a box in degrees.
func degrees(w, s, e, n float64) Box {
	const u = UnitsPerDegree
	return Box{w * u, s * u, e * u, n * u}
}

// FR-001: a record is on the map from its first year to its last, the largest
// first, wherever any of its land is in view.
func TestTheMapOfAYear(t *testing.T) {
	t.Parallel()
	a := sample()
	for _, c := range []struct {
		year Year
		box  Box
		want []int
	}{
		{-101, everywhere, nil}, {-100, everywhere, []int{0}}, {99, everywhere, []int{0, 2, 3}}, {100, everywhere, []int{1, 2}},
		{99, degrees(-1, -1, 11, 11), []int{0}},
		{99, degrees(1, 1, 2, 2), []int{0}},       // wholly inside a state
		{99, degrees(9, 3, 21, 4), []int{0, 2}},   // across two borders
		{99, degrees(24.5, 4.5, 25, 5), []int{3}}, // inside the hole
		{99, degrees(21, 1, 22, 2), []int{2}},     // clear of the hole
		{99, degrees(11, 11, 19, 19), nil},
	} {
		if got := a.In(c.year, c.box); !slices.Equal(got, c.want) {
			t.Errorf("in %s within %v: %v, want %v", c.year, c.box, got, c.want)
		}
	}
}

func TestWhatIsAtAPlace(t *testing.T) {
	t.Parallel()
	a := sample()
	for _, c := range []struct {
		lon, lat float64
		year     Year
		want     int
	}{{5, 5, 1, 0}, {5, 5, 150, 1}, {21, 1, 60, 2}, {25, 5, 60, 3}, {25, 5, 55, -1}, {15, 5, 60, -1}, {12, 12, 99, -1}, {12, 12, 100, 1}} {
		got, ok := a.At(Place{c.lon, c.lat}, c.year)
		if !ok {
			got = -1
		}
		if got != c.want {
			t.Errorf("at %v, %v in %s: record %d, want %d", c.lon, c.lat, c.year, got, c.want)
		}
	}
	for p, want := range map[Place]bool{{30, 30}: true, {2, 21}: false, {-20, 0}: false, {0, 50}: false} {
		if a.OnLand(p) != want {
			t.Errorf("land at %v: %v", p, !want)
		}
	}
}

// FR-020: a place's holders in order, records of one state joined, each gap
// said.
func TestAPlaceOverTime(t *testing.T) {
	t.Parallel()
	a := sample()
	want := []Span{
		{From: FirstYear, To: -101},
		{State: ash, Recorded: true, From: -100, To: 199},
		{From: 200, To: 299},
		{State: birch, Recorded: true, From: 300, To: 400},
		{From: 401, To: LastYear},
	}
	if got := a.History(Place{5, 5}); !slices.Equal(got, want) {
		t.Errorf("history %+v", got)
	}
	if got := a.History(Place{-50, 5}); !slices.Equal(got, []Span{{From: FirstYear, To: LastYear}}) {
		t.Errorf("the sea's history %+v", got)
	}
	// Records that overlap give way to the one that started first; one within
	// another's years is left out; one held to the end leaves no gap after it.
	over := NewAtlas(Source{Rings: []Ring{square(0, 0, 10)}, States: []State{{Name: "A"}, {Name: "B"}},
		Records: []Record{{State: 0, From: FirstYear, To: 10, Rings: []int{0}}, {State: 1, From: 5, To: LastYear, Rings: []int{0}}, {State: 1, From: 6, To: 9, Rings: []int{0}}}})
	want = []Span{{State: 0, Recorded: true, From: FirstYear, To: 10}, {State: 1, Recorded: true, From: 11, To: LastYear}}
	if got := over.History(Place{5, 5}); !slices.Equal(got, want) {
		t.Errorf("overlapping history %+v", got)
	}
}

func TestAStateAsAWhole(t *testing.T) {
	t.Parallel()
	a := sample()
	if s := a.StateSpan(ash); s != (Span{State: ash, Recorded: true, From: -100, To: 199}) {
		t.Errorf("Ash's span %+v", s)
	}
	if a.Largest(ash) != 1 || a.Largest(birch) != 4 {
		t.Errorf("largest %d and %d", a.Largest(ash), a.Largest(birch))
	}
	if a.RecordBox(1) != degrees(0, 0, 14, 14) {
		t.Errorf("box %v", a.RecordBox(1))
	}
	for i, r := range a.Records {
		if got, ok := a.At(a.Inside(i), r.From); !ok || a.Records[got].State != r.State {
			t.Errorf("the mark of record %d stands at %v, outside it", i, a.Inside(i))
		}
	}
}

// FR-012, FR-013: one step goes to the nearest year whose map differs in
// view; one that changes nothing there is passed over.
func TestTheNearestChangeInView(t *testing.T) {
	t.Parallel()
	a := sample()
	west, none := degrees(-1, -1, 11, 11), degrees(50, 50, 60, 60)
	for _, c := range []struct {
		from  Year
		box   Box
		d     Direction
		want  Year
		found bool
	}{
		{-3400, everywhere, Later, -100, true},
		{-100, everywhere, Later, 50, true},
		{55, everywhere, Later, 60, true},
		{55, west, Later, 100, true}, // Birch and Cedar are out of view
		{100, west, Later, 200, true},
		{400, everywhere, Later, 401, true},
		{401, everywhere, Later, 401, false},
		{1, none, Later, 1, false},
		{99, everywhere, Earlier, 50, true}, // from the map of 60 to 99
		{60, everywhere, Earlier, 50, true},
		{100, west, Earlier, -100, true},
		{99, west, Earlier, FirstYear, true},
		{-200, everywhere, Earlier, -200, false},
		{2024, none, Earlier, 2024, false},
		{99, degrees(2, 2, 3, 3), Later, 200, true}, // inside Ash, whose far border moves
	} {
		if got, ok := a.Change(c.from, c.box, c.d); got != c.want || ok != c.found {
			t.Errorf("from %s by %d within %v: %s %v, want %s %v", c.from, c.d, c.box, got, ok, c.want, c.found)
		}
	}
	edges := NewAtlas(Source{Rings: []Ring{square(0, 0, 10)}, States: []State{{Name: "A"}, {Name: "B"}},
		Records: []Record{{State: 0, From: FirstYear, To: 10, Rings: []int{0}}, {State: 1, From: 11, To: LastYear, Rings: []int{0}}}})
	if got, ok := edges.Change(FirstYear, everywhere, Later); got != 11 || !ok {
		t.Errorf("a new holder of the same land: %s %v", got, ok)
	}
	if got, ok := edges.Change(LastYear, everywhere, Later); ok {
		t.Errorf("past the last year: %s", got)
	}
}

func TestALineThroughABox(t *testing.T) {
	t.Parallel()
	b := Box{0, 0, 10, 10}
	for _, c := range []struct {
		p, q Point
		want bool
	}{{Point{-5, 5}, Point{15, 6}, true}, {Point{2, 2}, Point{3, 3}, true}, {Point{-5, 8}, Point{3, 14}, false}, {Point{-5, 20}, Point{15, 20}, false}, {Point{0, -5}, Point{0, 20}, true}} {
		if got := b.crossedBy(c.p, c.q); got != c.want {
			t.Errorf("%v to %v: %v", c.p, c.q, got)
		}
	}
	n := 0
	for range square(0, 0, 1).Sides() {
		if n++; n == 2 {
			break
		}
	}
	if !math.IsInf(noBox().West, 1) || n != 2 {
		t.Error("an empty box holds something")
	}
}

// FR-027: a state is found by the start of any word of its name, whatever
// its marks.
func TestFind(t *testing.T) {
	t.Parallel()
	a := NewAtlas(Source{States: []State{{Name: "Kingdom of France"}, {Name: "Đại Việt"}, {Name: "Franks"}, {Name: "Saint-Domingue"}, {Name: "French India"}}})
	for typed, want := range map[string][]int{
		"fran": {2, 0}, "FR": {2, 4, 0}, "dai": {1}, "viet": {1}, "dom": {3}, "kingdom of f": {0}, "ance": nil, "zzz": nil, " ": nil,
	} {
		if got := a.Find(typed); !slices.Equal(got, want) {
			t.Errorf("%q finds %v, want %v", typed, got, want)
		}
	}
}
