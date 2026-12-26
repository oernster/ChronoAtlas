// Package sources turns the published borders and coasts into what the atlas
// holds: every corner put on one grid, records that only group others left out
// and each state given its colour. Only cmd/packborders uses it.
package sources

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/rings"

	"inkepoch/internal/domain"
)

// entry is what Cliopatria says of a record.
type entry struct {
	Name             string
	FromYear, ToYear int
	Area             float64
	Type             string
	Wikipedia        string
}

// water is what Natural Earth says of a lake.
type water struct {
	Rank *float64 `json:"scalerank"`
}

const (
	// polity is the type of a record naming a state rather than a link
	// between states.
	polity = "POLITY"
	// grouping starts the name of a record that only groups others.
	grouping = "("
	// lakeRank is the least important lake shown.
	lakeRank = 1
)

// year is y as the atlas counts it: a record of year 0 starts in 1 CE and
// ends in 1 BCE, since there is no such year (REQUIREMENTS.md 3.4).
func year(y int, instead domain.Year) domain.Year {
	if y == 0 {
		return instead
	}
	return domain.Year(y)
}

// article is the title of a page of the English Wikipedia, else empty: one
// record of the source names a page of another language by its address.
func article(title string) string {
	if strings.Contains(title, "/wiki/") {
		return ""
	}
	return title
}

// Make is the atlas's data from the three sources. lost names each record too
// small for the grid.
func Make(states, land, lakes rings.File) (s domain.Source, lost []string, err error) {
	var t rings.Table
	if s.Land, err = rings.Collect(&t, land, func(struct{}) bool { return true }); err != nil {
		return s, nil, err
	}
	if s.Lakes, err = rings.Collect(&t, lakes, func(l water) bool { return l.Rank != nil && *l.Rank <= lakeRank }); err != nil {
		return s, nil, err
	}
	features, err := rings.Features[entry](states)
	if err != nil {
		return s, nil, err
	}
	number := map[string]int{}
	for _, it := range features {
		p := it.Properties
		if p.Type != polity || strings.HasPrefix(p.Name, grouping) {
			continue
		}
		border, err := t.Add(it.Geometry)
		if err != nil {
			return s, nil, fmt.Errorf("%s: %s: %w", states.Name, p.Name, err)
		}
		r := domain.Record{From: year(p.FromYear, 1), To: year(p.ToYear, -1), Area: math.Round(p.Area), Article: article(p.Wikipedia), Rings: border}
		if len(border) == 0 {
			lost = append(lost, fmt.Sprintf("%s, %s to %s", p.Name, r.From, r.To))
			continue
		}
		n, known := number[p.Name]
		if !known {
			n = len(s.States)
			number[p.Name] = n
			s.States = append(s.States, domain.State{Name: p.Name})
		}
		r.State = n
		s.Records = append(s.Records, r)
	}
	s.Rings = t.Rings()
	colour(&s)
	return s, lost, nil
}

// Neighbours are the pairs of states that touched in some year, each once,
// the lower number first: those with corners within a tenth of a degree of
// each other in a year both are recorded.
func Neighbours(s domain.Source) [][2]int {
	const near = geography.UnitsPerDegree / 10
	at := map[geography.Point][]int{}
	for i, r := range s.Records {
		seen := map[geography.Point]bool{}
		for _, n := range r.Rings {
			for _, p := range s.Rings[n].Corners {
				cell := func(v int16) int16 { return int16(math.Round(float64(v) / near)) }
				if c := (geography.Point{X: cell(p.X), Y: cell(p.Y)}); !seen[c] {
					seen[c] = true
					at[c] = append(at[c], i)
				}
			}
		}
	}
	pairs := map[[2]int]bool{}
	for _, there := range at {
		for i, m := range there {
			a := s.Records[m]
			for _, n := range there[i+1:] {
				if b := s.Records[n]; a.State != b.State && a.From <= b.To && b.From <= a.To {
					pairs[[2]int{min(a.State, b.State), max(a.State, b.State)}] = true
				}
			}
		}
	}
	out := make([][2]int, 0, len(pairs))
	for p := range pairs {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b [2]int) int { return slices.Compare(a[:], b[:]) })
	return out
}

// Clashes are how many of pairs share a colour.
func Clashes(s domain.Source, pairs [][2]int) int {
	n := 0
	for _, p := range pairs {
		if s.States[p[0]].Hue == s.States[p[1]].Hue {
			n++
		}
	}
	return n
}
