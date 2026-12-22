package domain

import (
	"cmp"
	"iter"
	"slices"

	"remarkablepro-common/domain/letters"
)

// Largest is how many of the largest states are listed (FR-006).
const Largest = 12

// Hues is how many colours the states are told apart by (FR-003).
const Hues = 7

// State is a political entity in the borders' source. Hue is its colour's
// number, the same in every year.
type State struct {
	Name string
	Hue  int
}

// Record is one state's borders with the first and last years they hold for.
// Rings are the numbers of its rings in the atlas, holes among them. Article
// titles the state's Wikipedia page in those years.
type Record struct {
	State    int
	From, To Year
	Area     float64
	Article  string
	Rings    []int
}

// Source is what the atlas is made from: the rings, then what uses them by
// their number.
type Source struct {
	Rings       []Ring
	States      []State
	Records     []Record
	Land, Lakes []int
}

// Atlas is every border of every year. It never changes once made.
type Atlas struct {
	Source
	boxes   []Box // each record's
	spans   []Span
	folded  []string // each state's name as Find reads it
	changes []change
}

// Span is a run of years held by a state. Recorded is false where nothing is
// recorded.
type Span struct {
	State    int
	Recorded bool
	From, To Year
}

// NewAtlas makes the atlas of s.
func NewAtlas(s Source) *Atlas {
	a := &Atlas{Source: s, boxes: make([]Box, len(s.Records)), spans: make([]Span, len(s.States)), folded: make([]string, len(s.States))}
	for i, r := range s.Records {
		b := noBox()
		for _, n := range r.Rings {
			b = b.Join(s.Rings[n].Box)
		}
		a.boxes[i] = b
		span := &a.spans[r.State]
		if !span.Recorded {
			*span = Span{State: r.State, Recorded: true, From: r.From, To: r.To}
		}
		span.From, span.To = min(span.From, r.From), max(span.To, r.To)
	}
	for i, st := range s.States {
		a.folded[i] = letters.Fold(st.Name)
	}
	a.changes = changesOf(s.Records)
	return a
}

// StateSpan is the first and last years state is recorded.
func (a *Atlas) StateSpan(state int) Span { return a.spans[state] }

// RecordBox is the box round record.
func (a *Atlas) RecordBox(record int) Box { return a.boxes[record] }

// In are the records of year within b, the largest first (FR-001).
func (a *Atlas) In(year Year, b Box) []int {
	var out []int
	for i, r := range a.Records {
		if r.From <= year && year <= r.To && a.meets(i, b) {
			out = append(out, i)
		}
	}
	slices.SortStableFunc(out, func(i, j int) int { return cmp.Compare(a.Records[j].Area, a.Records[i].Area) })
	return out
}

// meets reports whether any of record's land lies within b.
func (a *Atlas) meets(record int, b Box) bool {
	if !b.Meets(a.boxes[record]) {
		return false
	}
	if b.Holds(a.boxes[record]) {
		return true
	}
	for range a.sidesIn(record, b) {
		return true
	}
	return a.covers(record, b)
}

// sidesIn are the sides of record's rings that pass through b.
func (a *Atlas) sidesIn(record int, b Box) iter.Seq2[Point, Point] {
	return func(yield func(p, q Point) bool) {
		for _, n := range a.Records[record].Rings {
			r := a.Rings[n]
			if !b.Meets(r.Box) {
				continue
			}
			for p, q := range r.Sides() {
				if b.crossedBy(p, q) && !yield(p, q) {
					return
				}
			}
		}
	}
}

// covers reports whether record holds the middle of b.
func (a *Atlas) covers(record int, b Box) bool {
	x, y := b.middle()
	return a.holds(record, x, y)
}

// holds reports whether record's land is at x, y, in units.
func (a *Atlas) holds(record int, x, y float64) bool {
	return a.boxes[record].Meets(Box{x, y, x, y}) && a.within(a.Records[record].Rings, x, y)
}

// within reports whether rings close round x, y: a line running east from
// there crosses them an odd number of times.
func (a *Atlas) within(rings []int, x, y float64) bool {
	inside := false
	var at []float64
	for _, n := range rings {
		at = a.Rings[n].crossings(y, at[:0])
		for _, c := range at {
			if c > x {
				inside = !inside
			}
		}
	}
	return inside
}

// units is p on the borders' grid.
func (p Place) units() (x, y float64) { return p.Lon * UnitsPerDegree, p.Lat * UnitsPerDegree }

// At is the record holding p in year; false when nothing is recorded there.
func (a *Atlas) At(p Place, year Year) (int, bool) {
	x, y := p.units()
	for i, r := range a.Records {
		if r.From <= year && year <= r.To && a.holds(i, x, y) {
			return i, true
		}
	}
	return 0, false
}

// OnLand reports whether p is on land as it is today: within a coast and not
// in a lake.
func (a *Atlas) OnLand(p Place) bool {
	x, y := p.units()
	return a.within(a.Land, x, y) && !a.within(a.Lakes, x, y)
}

// History is who held p, the earliest first: every state recorded there,
// records of one that follow on joined, with each gap between them and at
// either end of the atlas's years (FR-020).
func (a *Atlas) History(p Place) []Span {
	x, y := p.units()
	var there []Record
	for i, r := range a.Records {
		if a.holds(i, x, y) {
			there = append(there, r)
		}
	}
	slices.SortStableFunc(there, func(r, s Record) int { return cmp.Compare(r.From, s.From) })
	var out []Span
	next := FirstYear
	for _, r := range there {
		if r.To < next {
			continue
		}
		if r.From > next {
			out = append(out, Span{From: next, To: r.From.Before()})
		}
		if last := len(out) - 1; last >= 0 && out[last].Recorded && out[last].State == r.State {
			out[last].To = r.To
		} else {
			out = append(out, Span{State: r.State, Recorded: true, From: max(r.From, next), To: r.To})
		}
		next = r.To.Next()
	}
	if next <= LastYear {
		out = append(out, Span{From: next, To: LastYear})
	}
	return out
}

// Largest is the record of state with the most land.
func (a *Atlas) Largest(state int) int {
	best := -1
	for i, r := range a.Records {
		if r.State == state && (best < 0 || r.Area > a.Records[best].Area) {
			best = i
		}
	}
	return best
}

// insideRows is how many lines across each of a record's rings Inside tries.
const insideRows = 9

// Inside is a place on record's land, in the widest part found, for a mark to
// stand on.
func (a *Atlas) Inside(record int) Place {
	rings := a.Records[record].Rings
	var best, wide float64
	bestY := 0.0
	for _, n := range rings {
		b := a.Rings[n].Box
		for i := range insideRows {
			// Half a unit off the grid, a line passes through no corner.
			const off = 0.5
			y := off + float64(int((b.South*float64(insideRows-i)+b.North*float64(i))/insideRows))
			var at []float64
			for _, m := range rings {
				at = a.Rings[m].crossings(y, at)
			}
			slices.Sort(at)
			for j := 1; j < len(at); j += 2 {
				if w := at[j] - at[j-1]; w > wide {
					best, wide, bestY = at[j-1]+w/2, w, y
				}
			}
		}
	}
	return Place{best / UnitsPerDegree, bestY / UnitsPerDegree}
}
