package domain

import "testing"

// FR-005: a year is said with its era; there is no year 0.
func TestYears(t *testing.T) {
	t.Parallel()
	if (Year(117)).String() != "117 CE" || Year(-31).String() != "31 BCE" {
		t.Errorf("%s, %s", Year(117), Year(-31))
	}
	if Year(-1).Next() != 1 || Year(1).Before() != -1 || Year(5).Next() != 6 || Year(-5).Before() != -6 {
		t.Error("the years either side of the count's start are wrong")
	}
	if StopLabel(1) != "1 CE" || StopLabel(500) != "500" || StopLabel(-1000) != "1000 BCE" {
		t.Error("the timeline's labels are wrong")
	}
}

// FR-015, FR-035: a year entered is taken when the atlas holds it.
func TestAYearEntered(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		number int
		era    Era
		want   Year
		held   bool
	}{{323, BCE, -323, true}, {117, CE, 117, true}, {3400, BCE, -3400, true}, {2024, CE, 2024, true}, {0, CE, 0, false}, {5000, BCE, -5000, false}, {2025, CE, 2025, false}} {
		if y, held := Entered(c.number, c.era); y != c.want || held != c.held {
			t.Errorf("%d in era %d: %d, %v", c.number, c.era, y, held)
		}
	}
}

// FR-014: the stops are equal distances apart; every year comes back from its
// place on the line but for the closest pressed; no place gives a year 0.
func TestTheTimeline(t *testing.T) {
	t.Parallel()
	last := float64(len(Stops) - 1)
	for i, s := range Stops {
		if at := s.Along(); !near(at, float64(i)/last) {
			t.Errorf("%s is at %v", s, at)
		}
		if y := YearAlong(float64(i) / last); y != s {
			t.Errorf("%s comes back as %s", s, y)
		}
	}
	const steps = 20000
	before := FirstYear
	for i := range steps + 1 {
		y := YearAlong(float64(i) / steps)
		if !y.Held() || y < before {
			t.Fatalf("step %d gives %d after %d", i, y, before)
		}
		before = y
	}
	if YearAlong(-1) != FirstYear || YearAlong(2) != LastYear {
		t.Error("past an end is not that end")
	}
}
