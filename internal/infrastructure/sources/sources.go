// Package sources turns the published borders and coasts into what the atlas
// holds: every corner put on one grid, records that only group others left out
// and each state given its colour. Only cmd/packborders uses it.
package sources

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"chronoatlas/internal/domain"
)

// ErrChanged is a source that is not the version the atlas is made from.
var ErrChanged = errors.New("not the version the atlas is made from")

// File is a source as downloaded with the SHA-256 it must have.
type File struct {
	Name, Sum string
	Body      []byte
}

// features reads f once its sum has been checked.
func (f File) features() ([]feature, error) {
	sum := sha256.Sum256(f.Body)
	if got := hex.EncodeToString(sum[:]); got != f.Sum {
		return nil, fmt.Errorf("%s: %w: its SHA-256 is %s, want %s", f.Name, ErrChanged, got, f.Sum)
	}
	var c struct{ Features []feature }
	if err := json.Unmarshal(f.Body, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", f.Name, err)
	}
	return c.Features, nil
}

type feature struct {
	Properties struct {
		Name             string
		FromYear, ToYear int
		Area             float64
		Type             string
		Wikipedia        string
		Rank             *float64 `json:"scalerank"`
	}
	Geometry geometry
}

type geometry struct {
	Type        string
	Coordinates json.RawMessage
}

type polygon [][][]float64

// polygons are the shape's pieces, each its outline then its holes.
func (g geometry) polygons() ([]polygon, error) {
	if g.Type == "Polygon" {
		var p polygon
		err := json.Unmarshal(g.Coordinates, &p)
		return []polygon{p}, err
	}
	var all []polygon
	err := json.Unmarshal(g.Coordinates, &all)
	return all, err
}

const (
	// polity is the type of a record naming a state rather than a link
	// between states.
	polity = "POLITY"
	// grouping starts the name of a record that only groups others.
	grouping = "("
	// lakeRank is the least important lake shown.
	lakeRank = 1
	// fewestCorners make a ring with land inside it.
	fewestCorners = 3
)

// table gives each different ring one number.
type table struct {
	rings  []domain.Ring
	number map[string]int
}

// add puts g's rings on the grid and answers their numbers. A piece too small
// for the grid leaves nothing.
func (t *table) add(g geometry) ([]int, error) {
	pieces, err := g.polygons()
	if err != nil {
		return nil, err
	}
	var out []int
	for _, piece := range pieces {
		for _, line := range piece {
			corners := onGrid(line)
			if len(corners) < fewestCorners {
				continue
			}
			key := fmt.Sprint(corners)
			n, known := t.number[key]
			if !known {
				n = len(t.rings)
				t.number[key] = n
				t.rings = append(t.rings, domain.NewRing(corners))
			}
			out = append(out, n)
		}
	}
	return out, nil
}

// onGrid is line on the atlas's grid, a corner that falls on the one before
// it left out, its last corner not the same as its first.
func onGrid(line [][]float64) []domain.Point {
	var out []domain.Point
	for _, c := range line {
		p := domain.Point{X: snap(c[0]), Y: snap(c[1])}
		if len(out) == 0 || out[len(out)-1] != p {
			out = append(out, p)
		}
	}
	for len(out) > 1 && out[0] == out[len(out)-1] {
		out = out[:len(out)-1]
	}
	return out
}

func snap(degrees float64) int16 { return int16(math.Round(degrees * domain.UnitsPerDegree)) }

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
func Make(states, land, lakes File) (s domain.Source, lost []string, err error) {
	t := table{number: map[string]int{}}
	coast := func(f File, wanted func(feature) bool) ([]int, error) {
		features, err := f.features()
		if err != nil {
			return nil, err
		}
		var out []int
		for _, it := range features {
			if !wanted(it) {
				continue
			}
			rings, err := t.add(it.Geometry)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", f.Name, err)
			}
			out = append(out, rings...)
		}
		return out, nil
	}
	if s.Land, err = coast(land, func(feature) bool { return true }); err != nil {
		return s, nil, err
	}
	if s.Lakes, err = coast(lakes, func(f feature) bool { return f.Properties.Rank != nil && *f.Properties.Rank <= lakeRank }); err != nil {
		return s, nil, err
	}
	features, err := states.features()
	if err != nil {
		return s, nil, err
	}
	number := map[string]int{}
	for _, it := range features {
		p := it.Properties
		if p.Type != polity || strings.HasPrefix(p.Name, grouping) {
			continue
		}
		rings, err := t.add(it.Geometry)
		if err != nil {
			return s, nil, fmt.Errorf("%s: %s: %w", states.Name, p.Name, err)
		}
		r := domain.Record{From: year(p.FromYear, 1), To: year(p.ToYear, -1), Area: math.Round(p.Area), Article: article(p.Wikipedia), Rings: rings}
		if len(rings) == 0 {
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
	s.Rings = t.rings
	colour(&s)
	return s, lost, nil
}

// Neighbours are the pairs of states that touched in some year, each once,
// the lower number first: those with corners within a tenth of a degree of
// each other in a year both are recorded.
func Neighbours(s domain.Source) [][2]int {
	const near = domain.UnitsPerDegree / 10
	at := map[domain.Point][]int{}
	for i, r := range s.Records {
		seen := map[domain.Point]bool{}
		for _, n := range r.Rings {
			for _, p := range s.Rings[n].Corners {
				cell := func(v int16) int16 { return int16(math.Round(float64(v) / near)) }
				if c := (domain.Point{X: cell(p.X), Y: cell(p.Y)}); !seen[c] {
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
