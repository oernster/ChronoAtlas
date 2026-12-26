package domain

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/geography"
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
	Rings       geography.Rings
	States      []State
	Records     []Record
	Land, Lakes []int
}

// Atlas is every border of every year. It never changes once made.
type Atlas struct {
	Source
	lands   []geography.Land // each record's
	coast   geography.Land   // of every land; the shores of every lake
	shores  geography.Land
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
	a := &Atlas{Source: s, lands: make([]geography.Land, len(s.Records)), spans: make([]Span, len(s.States)), folded: make([]string, len(s.States))}
	a.coast, a.shores = s.Rings.Land(s.Land), s.Rings.Land(s.Lakes)
	for i, r := range s.Records {
		a.lands[i] = s.Rings.Land(r.Rings)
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
func (a *Atlas) RecordBox(record int) geography.Box { return a.lands[record].Box }

// In are the records of year within b, the largest first (FR-001).
func (a *Atlas) In(year Year, b geography.Box) []int {
	var out []int
	for i, r := range a.Records {
		if r.From <= year && year <= r.To && a.Rings.Meets(a.lands[i], b) {
			out = append(out, i)
		}
	}
	slices.SortStableFunc(out, func(i, j int) int { return cmp.Compare(a.Records[j].Area, a.Records[i].Area) })
	return out
}

// At is the record holding p in year; false when nothing is recorded there.
func (a *Atlas) At(p geography.Place, year Year) (int, bool) {
	x, y := p.Units()
	for i, r := range a.Records {
		if r.From <= year && year <= r.To && a.Rings.Holds(a.lands[i], x, y) {
			return i, true
		}
	}
	return 0, false
}

// OnLand reports whether p is on land as it is today: within a coast and not
// in a lake.
func (a *Atlas) OnLand(p geography.Place) bool {
	x, y := p.Units()
	return a.Rings.Holds(a.coast, x, y) && !a.Rings.Holds(a.shores, x, y)
}

// History is who held p, the earliest first: every state recorded there,
// records of one that follow on joined, with each gap between them and at
// either end of the atlas's years (FR-020).
func (a *Atlas) History(p geography.Place) []Span {
	x, y := p.Units()
	var there []Record
	for i, r := range a.Records {
		if a.Rings.Holds(a.lands[i], x, y) {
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

// Inside is a place on record's land, in the widest part found, for a mark to
// stand on.
func (a *Atlas) Inside(record int) geography.Place { return a.Rings.Inside(a.lands[record]) }
