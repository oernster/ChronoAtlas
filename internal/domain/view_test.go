package domain

import (
	"math"
	"testing"

	"remarkablepro-common/domain/geography"
)

func near(a, b float64) bool { return math.Abs(a-b) < 0.01 }

// The whole world fills the width of the map in landscape, as
// LAYOUT-MOCKUP.svg draws it, from 85 north to 60 south.
func TestTheWholeWorld(t *testing.T) {
	t.Parallel()
	const width, height = 2160, 1088
	f := World.On(WholeWorld, width, height)
	if x, y := f.Pixel(geography.Place{Lon: -180, Lat: 85}); !near(x, 0) || y < 0 || y > 1 {
		t.Errorf("the north-west corner is at %v, %v", x, y)
	}
	if x, _ := f.Pixel(geography.Place{Lon: 180}); !near(x, width) {
		t.Errorf("the east edge is at %v", x)
	}
	if b := f.Box(); !b.Holds(degrees(-180, -60, 180, 85)) {
		t.Errorf("the map holds %v", b)
	}
}
