package borders

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"reflect"
	"slices"
	"testing"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/letters"
	"remarkablepro-common/infrastructure/packing"

	"inkepoch/internal/domain"
	"inkepoch/testkit"
)

func TestWhatIsWrittenIsRead(t *testing.T) {
	t.Parallel()
	want := testkit.World().Source
	raw, err := Encode(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	got.Lakes = want.Lakes // none, read as an empty list
	if !reflect.DeepEqual(got, want) {
		t.Errorf("read %+v, wrote %+v", got, want)
	}
}

func pack(t *testing.T, body []byte) []byte {
	t.Helper()
	out := bytes.NewBufferString(magic)
	z, err := flate.NewWriter(out, flate.BestSpeed)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := z.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// A damaged file is refused, wherever it is cut short and whatever it counts.
func TestADamagedFileIsRefused(t *testing.T) {
	t.Parallel()
	bad := testkit.World().Source
	bad.Land = []int{len(bad.Rings)}
	reference, err := Encode(bad)
	if err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string][]byte{
		"nothing": nil, "another file": []byte("PNG"), "not compressed": []byte(magic + "x"),
		"a count of millions": pack(t, binary.AppendUvarint(nil, most*most)), "a ring without corners": pack(t, []byte{1, 0}),
		"a ring that is not there": reference,
	} {
		if _, err := Decode(file); !errors.Is(err, packing.ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
	whole, err := Encode(testkit.World().Source)
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	if _, err := body.ReadFrom(flate.NewReader(bytes.NewReader(whole[len(magic):]))); err != nil {
		t.Fatal(err)
	}
	for n := range body.Len() {
		if _, err := Decode(pack(t, body.Bytes()[:n])); !errors.Is(err, packing.ErrFormat) {
			t.Errorf("cut to %d bytes: %v", n, err)
		}
	}
	if _, err := Decode(pack(t, append(body.Bytes(), 0))); !errors.Is(err, packing.ErrFormat) {
		t.Errorf("a byte too many: %v", err)
	}
}

func load(t *testing.T) *domain.Atlas {
	t.Helper()
	a, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// REQUIREMENTS.md 2.3: the borders built in are the source's, each usable.
func TestTheBordersBuiltIn(t *testing.T) {
	t.Parallel()
	const records, states = 11504, 1551
	a := load(t)
	if len(a.Records) != records || len(a.States) != states {
		t.Errorf("%d records of %d states", len(a.Records), len(a.States))
	}
	for i, r := range a.Records {
		if !r.From.Held() || !r.To.Held() || r.From > r.To || len(r.Rings) == 0 || r.Area <= 0 {
			t.Errorf("record %d of %s: %+v", i, a.States[r.State].Name, r)
		}
	}
	for _, s := range a.States {
		for _, l := range letters.Fold(s.Name) {
			const lastASCII = 0x7f
			if l > lastASCII {
				t.Errorf("%q cannot be found on the keyboard: it folds to %q", s.Name, letters.Fold(s.Name))
				break
			}
		}
	}
}

// The acceptance examples that name real states.
func TestTheRequirementsExamples(t *testing.T) {
	t.Parallel()
	a := load(t)
	rome, mexico := geography.Place{Lon: 12.5, Lat: 41.9}, geography.Place{Lon: -99.1, Lat: 19.4}
	for _, c := range []struct {
		at   geography.Place
		year domain.Year
		want string // none when empty
	}{{rome, 117, "Roman Empire"}, {rome, 394, "Roman Empire"}, {rome, 395, "Western Roman Empire"}, {rome, 1600, "Papal States"}, {mexico, 1914, ""}} {
		got := ""
		if i, ok := a.At(c.at, c.year); ok {
			got = a.States[a.Records[i].State].Name
		}
		if got != c.want {
			t.Errorf("in %s the atlas has %q, want %q", c.year, got, c.want)
		}
	}
	if !a.OnLand(mexico) {
		t.Error("Mexico City is in the sea")
	}
	names := func(found []int) (out []string) {
		for _, i := range found {
			out = append(out, a.States[i].Name)
		}
		return out
	}
	for typed, want := range map[string]string{"fran": "Kingdom of France", "dai": "Đại Việt"} {
		if got := names(a.Find(typed)); !slices.Contains(got, want) {
			t.Errorf("%q finds %q", typed, got)
		}
	}
	if got := a.Find("zzz"); len(got) != 0 {
		t.Errorf("zzz finds %q", names(got))
	}
	first := a.In(1279, domain.World.On(domain.WholeWorld, 2160, 1088).Box())[0]
	if got := a.States[a.Records[first].State].Name; got != "Mongol Empire" {
		t.Errorf("the largest state of 1279 is %q", got)
	}
}

// NFR-SHAPE-001: hardly a spot is claimed by two records of one year, which
// simplifying each border by itself would bring about.
func TestTheBordersDoNotOverlap(t *testing.T) {
	t.Parallel()
	a := load(t)
	for _, year := range []domain.Year{-500, 117, 800, 1279, 1650, 1914, 2000} {
		held, twice := 0, 0
		for lat := -55.3; lat < 80; lat++ {
			for lon := -179.3; lon < 180; lon++ {
				x, y := lon*geography.UnitsPerDegree, lat*geography.UnitsPerDegree
				n := len(a.In(year, geography.Box{West: x, South: y, East: x, North: y}))
				if n > 0 {
					held++
				}
				if n > 1 {
					twice++
				}
			}
		}
		t.Logf("%s: %d spots held, %d by two", year, held, twice)
		if twice > 0 {
			t.Errorf("%s: %d of %d spots are held by two states", year, twice, held)
		}
	}
}
