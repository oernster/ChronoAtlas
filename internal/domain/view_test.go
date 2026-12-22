package domain

import (
	"math"
	"testing"
)

// The map in landscape, as LAYOUT-MOCKUP.svg draws it.
const mapWidth, mapHeight = 2160, 1088

var rome = Place{12.5, 41.9}

func near(a, b float64) bool { return math.Abs(a-b) < 0.01 }

// The whole world fills the map's width, from 85 north to 60 south.
func TestTheWholeWorld(t *testing.T) {
	t.Parallel()
	f := WholeWorld.On(mapWidth, mapHeight)
	if x, y := f.Pixel(Place{-180, 0}); !near(x, 0) || y < 0 || y > mapHeight {
		t.Errorf("the west edge is at %v, %v", x, y)
	}
	if x, _ := f.Pixel(Place{180, 0}); !near(x, mapWidth) {
		t.Errorf("the east edge is at %v", x)
	}
	if _, y := f.Pixel(Place{0, 85}); y < 0 || y > 1 {
		t.Errorf("85 north is at %v", y)
	}
	if b := f.Box(); !b.Holds(degrees(-180, -60, 180, 85)) {
		t.Errorf("the map holds %v", b)
	}
	// A narrower map shows it whole too, with room to spare.
	if b := WholeWorld.On(mapWidth/2, mapHeight).Box(); !b.Holds(degrees(-180, -60, 180, 85)) {
		t.Errorf("half the width holds %v", b)
	}
}

// FR-007, FR-008: zooming doubles the scale about a place, within its limits.
func TestZoom(t *testing.T) {
	t.Parallel()
	v, ok := WholeWorld.Zoomed(1, rome)
	if !ok || v.Zoom != 1 || v.Middle != rome {
		t.Fatalf("zoomed to %+v, %v", v, ok)
	}
	for range MostZoom - 1 {
		v, _ = v.Zoomed(1, rome)
	}
	if _, ok := v.Zoomed(1, rome); ok {
		t.Error("the closest view zooms closer")
	}
	if _, ok := WholeWorld.Zoomed(-1, rome); ok {
		t.Error("the whole world zooms out")
	}
	f := v.On(mapWidth, mapHeight)
	if x, y := f.Pixel(rome); !near(x, mapWidth/2) || !near(y, mapHeight/2) {
		t.Errorf("Rome is at %v, %v", x, y)
	}
	whole := WholeWorld.On(mapWidth, mapHeight)
	if !near(f.perLon, 32*whole.perLon) {
		t.Errorf("the closest view is %v times the world's scale", f.perLon/whole.perLon)
	}
	if !near(f.perLon/f.perLat, math.Cos(rome.Lat*math.Pi/180)) {
		t.Errorf("a degree is %v by %v pixels", f.perLon, f.perLat)
	}
	if got := f.Place(f.Pixel(Place{13, 42})); !near(got.Lon, 13) || !near(got.Lat, 42) {
		t.Errorf("there and back gives %v", got)
	}
	if x, y := f.Corner(Point{650, 2100}); !near(x, mapWidth/2+f.perLon/2) || !near(y, mapHeight/2-f.perLat/10) {
		t.Errorf("a corner is at %v, %v", x, y)
	}
	if north := (View{Place{0, 85}, MostZoom}).On(mapWidth, mapHeight); north.perLon/north.perLat < leastSqueeze-0.01 {
		t.Error("the far north is drawn without a limit to its height")
	}
}

// FR-009: a drag moves the map by its own length and stops at the world's
// edge.
func TestDrag(t *testing.T) {
	t.Parallel()
	f := (View{rome, 3}).On(mapWidth, mapHeight)
	x0, _ := f.Pixel(rome)
	if x, _ := f.Dragged(-300, 0).On(mapWidth, mapHeight).Pixel(rome); !near(x, x0-300) {
		t.Errorf("Rome went from %v to %v", x0, x)
	}
	far := f.Dragged(mapWidth*100, mapHeight*100).On(mapWidth, mapHeight).Box()
	if !near(far.West/UnitsPerDegree, -180) || !near(far.North/UnitsPerDegree, 85) {
		t.Errorf("dragged past the edge the map holds %v", far)
	}
	if v := WholeWorld.On(mapWidth, mapHeight).Dragged(500, 500); v != WholeWorld {
		t.Errorf("the whole world was dragged to %+v", v)
	}
}

// FR-029: a found state is all in view, as close as that allows.
func TestAStateIsShownWhole(t *testing.T) {
	t.Parallel()
	b := degrees(5, 36, 19, 47)
	v := Round(b, mapWidth, mapHeight)
	if !v.On(mapWidth, mapHeight).Box().Holds(b) {
		t.Errorf("%+v does not hold it", v)
	}
	if closer, ok := v.Zoomed(1, v.Middle); ok && closer.On(mapWidth, mapHeight).Box().Holds(b) {
		t.Errorf("%+v could be closer", v)
	}
	if got := Round(degrees(-180, 50, 180, 80), mapWidth, mapHeight); got != WholeWorld {
		t.Errorf("one all the way round is shown in %+v", got)
	}
}

// A view read from a damaged file is still a view.
func TestAViewIsHeldWithinTheWorld(t *testing.T) {
	t.Parallel()
	if v := (View{Place{500, -500}, 99}).Usable(); v != (View{Place{180, -60}, MostZoom}) {
		t.Errorf("got %+v", v)
	}
	if v := (View{Middle: Place{math.NaN(), 0}}).Usable(); v != WholeWorld {
		t.Errorf("got %+v", v)
	}
}
