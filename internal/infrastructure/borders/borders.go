// Package borders holds the borders built into the atlas and the one format
// they are written and read in. cmd/packborders makes the file from the
// published sources (REQUIREMENTS.md C-7).
package borders

import (
	_ "embed" // the borders
	"errors"

	"remarkablepro-common/infrastructure/packing"

	"inkepoch/internal/domain"
)

//go:embed borders.bin
var packed []byte

// magic starts the file and names its format.
const magic = "InkEpoch borders 1\n"

// most is more of anything than the file could hold: a count past it is a
// damaged file, refused before room is set aside for it.
const most = 1 << 22

// Load is the atlas of its own borders. A failure is a build defect, since
// they are part of the binary.
func Load() (*domain.Atlas, error) {
	s, err := Decode(packed)
	if err != nil {
		return nil, err
	}
	return domain.NewAtlas(s), nil
}

// Encode is s as the file holds it. Every number that tends to be near the
// one before it is written as its distance from that one, which packs small.
func Encode(s domain.Source) ([]byte, error) {
	var w packing.Writer
	w.Count(len(s.Rings))
	for _, r := range s.Rings {
		w.Count(len(r.Corners))
		var last domain.Point
		for _, p := range r.Corners {
			w.Signed(int(p.X) - int(last.X))
			w.Signed(int(p.Y) - int(last.Y))
			last = p
		}
	}
	w.Count(len(s.States))
	for _, st := range s.States {
		w.Text(st.Name)
		w.Count(st.Hue)
	}
	w.Count(len(s.Records))
	for _, r := range s.Records {
		w.Count(r.State)
		w.Signed(int(r.From))
		w.Signed(int(r.To))
		w.Count(int(r.Area))
		w.Text(r.Article)
		w.List(r.Rings)
	}
	w.List(s.Land)
	w.List(s.Lakes)

	return w.Packed(magic)
}

// Decode reads a file Encode wrote.
func Decode(file []byte) (domain.Source, error) {
	r, err := packing.Open(file, magic)
	if err != nil {
		return domain.Source{}, err
	}
	var s domain.Source
	s.Rings = make([]domain.Ring, r.Count(r.Left()))
	for i := range s.Rings {
		corners := make([]domain.Point, r.Count(r.Left()))
		if len(corners) == 0 {
			r.Fail(errors.New("a ring with no corners"))
			return domain.Source{}, r.Done()
		}
		var x, y int
		for j := range corners {
			x, y = x+r.Signed(), y+r.Signed()
			corners[j] = domain.Point{X: int16(x), Y: int16(y)}
		}
		s.Rings[i] = domain.NewRing(corners)
	}
	s.States = make([]domain.State, r.Count(r.Left()))
	for i := range s.States {
		s.States[i] = domain.State{Name: r.Text(), Hue: r.Count(domain.Hues - 1)}
	}
	s.Records = make([]domain.Record, r.Count(r.Left()))
	for i := range s.Records {
		rec := domain.Record{State: r.Count(len(s.States) - 1), From: domain.Year(r.Signed()), To: domain.Year(r.Signed()), Area: float64(r.Count(most * most))}
		rec.Article = r.Text()
		rec.Rings = r.List(len(s.Rings))
		s.Records[i] = rec
	}
	s.Land, s.Lakes = r.List(len(s.Rings)), r.List(len(s.Rings))
	if err := r.Done(); err != nil {
		return domain.Source{}, err
	}
	return s, nil
}
