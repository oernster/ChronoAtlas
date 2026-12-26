// Package testkit holds what the atlas's tests share: a small made-up world.
// Only test files may import it; the structural guard refuses it anywhere
// else.
package testkit

import (
	"remarkablepro-common/domain/geography"

	"inkepoch/internal/domain"
)

// Square is a square of land in degrees.
func Square(west, south, side int16) geography.Ring {
	const u = geography.UnitsPerDegree
	w, s, d := west*u, south*u, side*u
	return geography.NewRing([]geography.Point{{X: w, Y: s}, {X: w + d, Y: s}, {X: w + d, Y: s + d}, {X: w, Y: s + d}})
}

// World is a made-up world: Ash in the west from 100 to 1500, Birch in the
// east from 200 to 1300, on a land that runs further south than either.
func World() *domain.Atlas {
	return domain.NewAtlas(domain.Source{
		Rings:  geography.Rings{Square(0, 0, 20), Square(40, 0, 10), Square(-10, -30, 70)},
		States: []domain.State{{Name: "Ash", Hue: 3}, {Name: "Birch Kingdom", Hue: 5}},
		Records: []domain.Record{
			{State: 0, From: 100, To: 1500, Area: 20, Article: "Ash (state)", Rings: []int{0}},
			{State: 1, From: 200, To: 1300, Area: 10, Rings: []int{1}},
		},
		Land: []int{2},
	})
}
