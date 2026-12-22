// Package borders holds the borders built into the atlas and the one format
// they are written and read in. cmd/packborders makes the file from the
// published sources (REQUIREMENTS.md C-7).
package borders

import (
	"bytes"
	"compress/flate"
	_ "embed" // the borders
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"chronoatlas/internal/domain"
)

//go:embed borders.bin
var packed []byte

// magic starts the file and names its format.
const magic = "ChronoAtlas borders 1\n"

// most is more of anything than the file could hold: a count past it is a
// damaged file, refused before room is set aside for it.
const most = 1 << 22

// ErrFormat is a file that does not hold borders in this format.
var ErrFormat = errors.New("not borders in the format this atlas reads")

// Load is the atlas of its own borders. A failure is a build defect, since
// they are part of the binary.
func Load() (*domain.Atlas, error) {
	s, err := Decode(packed)
	if err != nil {
		return nil, err
	}
	return domain.NewAtlas(s), nil
}

// writer writes numbers one after another.
type writer struct{ bytes.Buffer }

func (w *writer) count(n int)   { w.Write(binary.AppendUvarint(nil, uint64(n))) }
func (w *writer) signed(n int)  { w.Write(binary.AppendVarint(nil, int64(n))) }
func (w *writer) text(s string) { w.count(len(s)); w.WriteString(s) }

func (w *writer) list(ns []int) {
	w.count(len(ns))
	last := 0
	for _, n := range ns {
		w.signed(n - last)
		last = n
	}
}

// Encode is s as the file holds it. Every number that tends to be near the
// one before it is written as its distance from that one, which packs small.
func Encode(s domain.Source) ([]byte, error) {
	var w writer
	w.count(len(s.Rings))
	for _, r := range s.Rings {
		w.count(len(r.Corners))
		var last domain.Point
		for _, p := range r.Corners {
			w.signed(int(p.X) - int(last.X))
			w.signed(int(p.Y) - int(last.Y))
			last = p
		}
	}
	w.count(len(s.States))
	for _, st := range s.States {
		w.text(st.Name)
		w.count(st.Hue)
	}
	w.count(len(s.Records))
	for _, r := range s.Records {
		w.count(r.State)
		w.signed(int(r.From))
		w.signed(int(r.To))
		w.count(int(r.Area))
		w.text(r.Article)
		w.list(r.Rings)
	}
	w.list(s.Land)
	w.list(s.Lakes)

	out := bytes.NewBufferString(magic)
	z, err := flate.NewWriter(out, flate.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := z.Write(w.Bytes()); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// reader reads what writer wrote. The first failure stays; everything read
// after it is empty.
type reader struct {
	*bytes.Reader
	err error
}

func (r *reader) fail(err error) {
	if r.err == nil {
		r.err = fmt.Errorf("%w: %w", ErrFormat, err)
	}
}

func (r *reader) count(limit int) int {
	n, err := binary.ReadUvarint(r.Reader)
	if err == nil && n > uint64(limit) {
		err = fmt.Errorf("a count of %d", n)
	}
	if err != nil {
		r.fail(err)
		return 0
	}
	return int(n)
}

func (r *reader) signed() int {
	n, err := binary.ReadVarint(r.Reader)
	if err != nil {
		r.fail(err)
	}
	return int(n)
}

func (r *reader) text() string {
	b := make([]byte, r.count(r.Len()))
	if _, err := io.ReadFull(r.Reader, b); err != nil && len(b) > 0 {
		r.fail(err)
	}
	return string(b)
}

// list reads numbers each below limit.
func (r *reader) list(limit int) []int {
	out := make([]int, r.count(r.Len()))
	last := 0
	for i := range out {
		last += r.signed()
		if last < 0 || last >= limit {
			r.fail(fmt.Errorf("a reference to %d of %d", last, limit))
			return nil
		}
		out[i] = last
	}
	return out
}

// Decode reads a file Encode wrote.
func Decode(file []byte) (domain.Source, error) {
	rest, ok := bytes.CutPrefix(file, []byte(magic))
	if !ok {
		return domain.Source{}, ErrFormat
	}
	raw, err := io.ReadAll(flate.NewReader(bytes.NewReader(rest)))
	if err != nil {
		return domain.Source{}, fmt.Errorf("%w: %w", ErrFormat, err)
	}
	r := &reader{Reader: bytes.NewReader(raw)}
	var s domain.Source
	s.Rings = make([]domain.Ring, r.count(r.Len()))
	for i := range s.Rings {
		corners := make([]domain.Point, r.count(r.Len()))
		if len(corners) == 0 {
			r.fail(errors.New("a ring with no corners"))
			return domain.Source{}, r.err
		}
		var x, y int
		for j := range corners {
			x, y = x+r.signed(), y+r.signed()
			corners[j] = domain.Point{X: int16(x), Y: int16(y)}
		}
		s.Rings[i] = domain.NewRing(corners)
	}
	s.States = make([]domain.State, r.count(r.Len()))
	for i := range s.States {
		s.States[i] = domain.State{Name: r.text(), Hue: r.count(domain.Hues - 1)}
	}
	s.Records = make([]domain.Record, r.count(r.Len()))
	for i := range s.Records {
		rec := domain.Record{State: r.count(len(s.States) - 1), From: domain.Year(r.signed()), To: domain.Year(r.signed()), Area: float64(r.count(most * most))}
		rec.Article = r.text()
		rec.Rings = r.list(len(s.Rings))
		s.Records[i] = rec
	}
	s.Land, s.Lakes = r.list(len(s.Rings)), r.list(len(s.Rings))
	if r.err == nil && r.Len() > 0 {
		r.fail(fmt.Errorf("%d bytes left over", r.Len()))
	}
	if r.err != nil {
		return domain.Source{}, r.err
	}
	return s, nil
}
