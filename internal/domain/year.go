// Package domain is the atlas's rules: years, the borders recorded for them,
// the view of the world on the map and what is found by moving through any of
// them. It is pure: nothing here reads a file, a clock or the network.
package domain

import (
	"cmp"
	"slices"
	"strconv"
)

// Year is a year as the borders' source counts it: -31 is 31 BCE, 117 is
// 117 CE. There is no year 0.
type Year int

// The first and last years the atlas holds.
const (
	FirstYear Year = -3400
	LastYear  Year = 2024
)

const (
	bce = " BCE"
	ce  = " CE"
)

// Era is one side of the count of years.
type Era int

const (
	BCE Era = iota
	CE
)

// Held reports whether the atlas has a map of y.
func (y Year) Held() bool { return y != 0 && y >= FirstYear && y <= LastYear }

// Next is the year after y and Before the year before it, there being no 0.
func (y Year) Next() Year {
	if y == -1 {
		return 1
	}
	return y + 1
}

func (y Year) Before() Year {
	if y == 1 {
		return -1
	}
	return y - 1
}

// String is y as the page gives it: "117 CE", "31 BCE".
func (y Year) String() string {
	if y < 0 {
		return strconv.Itoa(int(-y)) + bce
	}
	return strconv.Itoa(int(y)) + ce
}

// Entered is the year number of era; false when the atlas does not hold it.
func Entered(number int, era Era) (Year, bool) {
	y := Year(number)
	if era == BCE {
		y = -y
	}
	return y, y.Held()
}

// Stops are the years marked on the timeline, equal distances apart (FR-014).
var Stops = []Year{FirstYear, -1000, 1, 500, 1000, 1500, 1800, LastYear}

// StopLabel names a stop beneath the timeline: its era only up to 1 CE, after
// which there is no doubt.
func StopLabel(y Year) string {
	if y <= 1 {
		return y.String()
	}
	return strconv.Itoa(int(y))
}

// Along is how far along the timeline y lies, from 0 to 1.
func (y Year) Along() float64 {
	i, _ := slices.BinarySearchFunc(Stops, y, func(s, y Year) int { return cmp.Compare(s, y) })
	i = max(1, min(i, len(Stops)-1))
	from, to := Stops[i-1], Stops[i]
	return (float64(i-1) + float64(y-from)/float64(to-from)) / float64(len(Stops)-1)
}

// YearAlong is the year at a distance along the timeline from 0 to 1, a place
// past either end giving that end.
func YearAlong(at float64) Year {
	at = max(0, min(at, 1)) * float64(len(Stops)-1)
	i := min(int(at), len(Stops)-2)
	from, to := Stops[i], Stops[i+1]
	const half = 0.5
	y := from + Year((at-float64(i))*float64(to-from)+half)
	if y == 0 {
		return 1
	}
	return y
}
