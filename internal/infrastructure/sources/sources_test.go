package sources

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/rings"

	"inkepoch/internal/domain"
	"inkepoch/internal/infrastructure/borders"
)

func file(name, body string) rings.File {
	return rings.File{Name: name, Sum: pinned.Sum([]byte(body)), Body: []byte(body)}
}

func collection(features ...string) string {
	return `{"features":[` + strings.Join(features, ",") + `]}`
}

func record(name string, from, to int, kind, corners string) string {
	return fmt.Sprintf(`{"properties":{"Name":%q,"FromYear":%d,"ToYear":%d,"Area":10.4,"Type":%q,"Wikipedia":"%s (state)"},"geometry":{"type":"Polygon","coordinates":[%s]}}`,
		name, from, to, kind, name, corners)
}

// The two share the border at a longitude that is on no grid.
const (
	west  = `[[0,0],[10.0071,0],[10.0133,3.3337],[10.0071,10],[0,10],[0,0]]`
	east  = `[[10.0071,0],[20,0],[20,10],[10.0071,10],[10.0133,3.3337],[10.0071,0]]`
	speck = `[[30,30],[30.001,30],[30.001,30.001],[30,30]]`
	coast = `{"properties":{},"geometry":{"type":"MultiPolygon","coordinates":[[[[-5,-5],[25,-5],[25,15],[-5,15],[-5,-5]]],[[[40,40],[50,40],[50,50],[40,40]]]]}}`
)

func lake(rank string) string {
	return `{"properties":{"scalerank":` + rank + `},"geometry":{"type":"Polygon","coordinates":[[[1,1],[2,1],[2,2],[1,1]]]}}`
}

func TestTheSourcesBecomeAnAtlas(t *testing.T) {
	t.Parallel()
	s, lost, err := Make(
		file("states", collection(record("Ash", -5, 0, "POLITY", west), record("Ash", 1, 90, "POLITY", west), record("Birch", 0, 50, "POLITY", east),
			record("(Ash and Birch)", 1, 50, "POLITY", west), record("Alliance", 1, 50, "RELATION", west), record("Speck", 1, 2, "POLITY", speck))),
		file("land", collection(coast)), file("lakes", collection(lake("0"), lake("2"), lake("null"))))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"Speck, 1 CE to 2 CE"}; !slices.Equal(lost, want) {
		t.Errorf("lost %q", lost)
	}
	if len(s.States) != 2 || len(s.Records) != 3 || len(s.Land) != 2 || len(s.Lakes) != 1 {
		t.Fatalf("made %+v", s)
	}
	ash, again, birch := s.Records[0], s.Records[1], s.Records[2]
	if ash.To != -1 || birch.From != 1 || ash.Area != 10 || ash.Article != "Ash (state)" {
		t.Errorf("records %+v and %+v", ash, birch)
	}
	if !slices.Equal(ash.Rings, again.Rings) {
		t.Error("one border is kept twice")
	}
	// NFR-SHAPE-001: every corner the two shared they still share.
	shared := 0
	for _, p := range s.Rings[ash.Rings[0]].Corners {
		if slices.Contains(s.Rings[birch.Rings[0]].Corners, p) {
			shared++
		}
	}
	if shared != 3 {
		t.Errorf("the neighbours share %d corners", shared)
	}
	pairs := Neighbours(s)
	if !slices.Equal(pairs, [][2]int{{0, 1}}) || Clashes(s, pairs) != 0 {
		t.Errorf("neighbours %v, %d of one colour", pairs, Clashes(s, pairs))
	}
}

func TestAnAddressIsNoTitle(t *testing.T) {
	t.Parallel()
	if article("https://fr.example.org/wiki/Ash") != "" || article("Ash") != "Ash" {
		t.Error("an address was taken for a title")
	}
}

// Any source that is not the one named, else cannot be read, stops the making.
func TestABadSourceIsRefused(t *testing.T) {
	t.Parallel()
	none := collection()
	broken := `{"properties":{"Type":"POLITY","scalerank":0},"geometry":{"type":"Polygon","coordinates":"x"}}`
	good := file("good", none)
	for i, bad := range []rings.File{{Name: "changed", Sum: good.Sum, Body: []byte("{}")}, file("no JSON", "x"), file("no shape", collection(broken))} {
		for at := range 3 {
			f := []rings.File{good, good, good}
			f[at] = bad
			_, _, err := Make(f[0], f[1], f[2])
			if err == nil || !strings.Contains(err.Error(), bad.Name) || (i == 0) != errors.Is(err, pinned.ErrChanged) {
				t.Errorf("%s as source %d: %v", bad.Name, at, err)
			}
		}
	}
}

// FR-003: no more neighbours share a colour than were measured. Every state's
// records follow each other, two never holding at once.
func TestTheColoursBuiltIn(t *testing.T) {
	t.Parallel()
	const measured, pairs = 14, 6258
	a, err := borders.Load()
	if err != nil {
		t.Fatal(err)
	}
	beside := Neighbours(a.Source)
	if n := Clashes(a.Source, beside); n > measured || len(beside) != pairs {
		t.Errorf("%d of %d pairs of neighbours share a colour", n, len(beside))
	}
	byState := map[int][]domain.Record{}
	for _, r := range a.Records {
		byState[r.State] = append(byState[r.State], r)
	}
	for n, rs := range byState {
		slices.SortFunc(rs, func(r, s domain.Record) int { return int(r.From - s.From) })
		for i := 1; i < len(rs); i++ {
			if rs[i].From <= rs[i-1].To {
				t.Errorf("%s has two records in %s", a.States[n].Name, rs[i].From)
			}
		}
	}
}
