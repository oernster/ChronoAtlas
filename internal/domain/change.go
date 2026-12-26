package domain

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/geography"
)

// Direction is a way through time.
type Direction int

const (
	Earlier Direction = -1
	Later   Direction = 1
)

// change is a year of change: the records that start in it and those whose
// last year is the one before.
type change struct {
	year           Year
	started, ended []int
}

// changesOf are the years of change in order, the first year left out since
// nothing comes before it.
func changesOf(records []Record) []change {
	at := map[Year]*change{}
	of := func(y Year) *change {
		if at[y] == nil {
			at[y] = &change{year: y}
		}
		return at[y]
	}
	for i, r := range records {
		if r.From > FirstYear {
			c := of(r.From)
			c.started = append(c.started, i)
		}
		if r.To < LastYear {
			c := of(r.To.Next())
			c.ended = append(c.ended, i)
		}
	}
	var out []change
	for _, c := range at {
		out = append(out, *c)
	}
	slices.SortFunc(out, func(a, b change) int { return cmp.Compare(a.year, b.year) })
	return out
}

// Change is the nearest year of change from year in direction d whose map
// differs within b from the one showing; false when there is none (FR-012,
// FR-013). Going back it is the year the map before began.
func (a *Atlas) Change(year Year, b geography.Box, d Direction) (Year, bool) {
	i, on := slices.BinarySearchFunc(a.changes, year, func(c change, y Year) int { return cmp.Compare(c.year, y) })
	if on {
		i++
	}
	if d == Later {
		for ; i < len(a.changes); i++ {
			if a.differs(a.changes[i], b) {
				return a.changes[i].year, true
			}
		}
		return year, false
	}
	began := false // whether the year the map showing began has been passed
	for i--; i >= 0; i-- {
		if a.differs(a.changes[i], b) {
			if began {
				return a.changes[i].year, true
			}
			began = true
		}
	}
	if began {
		return FirstYear, true
	}
	return year, false
}

// differs reports whether c changes the map within b: a record that starts
// with the borders another ended with changes nothing. The borders of each
// side within b are summed as numbers, which leaves their order out of it.
func (a *Atlas) differs(c change, b geography.Box) bool {
	var sum uint64
	for _, i := range c.started {
		sum += a.print(i, b)
	}
	for _, i := range c.ended {
		sum -= a.print(i, b)
	}
	return sum != 0
}

// print is a number standing for what record shows within b: 0 for nothing.
func (a *Atlas) print(record int, b geography.Box) uint64 {
	if !b.Meets(a.lands[record].Box) {
		return 0
	}
	state := uint64(a.Records[record].State) + 1
	var sum uint64
	for p, q := range a.Rings.SidesIn(a.lands[record], b) {
		sum += side(p, q, state)
	}
	if sum == 0 && a.Rings.Covers(a.lands[record], b) {
		return scatter(state)
	}
	return sum
}

// The shifts and factors of splitmix64, which spreads close numbers far apart.
const (
	scatterStep    = 0x9e3779b97f4a7c15
	scatterFirst   = 0xbf58476d1ce4e5b9
	scatterSecond  = 0x94d049bb133111eb
	shiftA, shiftB = 30, 27
	shiftC         = 31
	cornerBits     = 16
)

func scatter(v uint64) uint64 {
	v += scatterStep
	v = (v ^ v>>shiftA) * scatterFirst
	v = (v ^ v>>shiftB) * scatterSecond
	return v ^ v>>shiftC
}

// side is a number standing for a side of state's border, whichever way it
// is walked.
func side(p, q geography.Point, state uint64) uint64 {
	corner := func(p geography.Point) uint64 { return uint64(uint16(p.X))<<cornerBits | uint64(uint16(p.Y)) }
	a, b := corner(p), corner(q)
	return scatter(scatter(min(a, b)<<(2*cornerBits)|max(a, b)) + state)
}
