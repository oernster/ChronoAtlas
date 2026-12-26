// Package speed times the maps; it holds no checks (TESTING.md says how to run it
// on the tablet).
package speed

import (
	"fmt"
	"image"
	"log"
	"testing"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/infrastructure/borders"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/paint"
)

// opened opens the atlas on one state and keeps none.
type opened struct{ application.State }

func (o opened) Read() (application.State, error) { return o.State, nil }
func (opened) Write(application.State) error      { return nil }

// The maps timed (REQUIREMENTS.md 2.3): three views in four years.
var (
	timedYears = []domain.Year{117, 1650, 1914, 2000}
	timedViews = []struct {
		name string
		view geography.View
	}{
		{"world", domain.WholeWorld},
		{"mediterranean", geography.View{Middle: geography.Place{Lon: 17.5, Lat: 40}, Zoom: 2}},
		{"italy", geography.View{Middle: geography.Place{Lon: 12.5, Lat: 41.5}, Zoom: 4}},
	}
)

// NFR-SPEED-001: from a tap to the frame handed to AppLoad.
func BenchmarkMaps(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	atlas, err := borders.Load()
	if err != nil {
		b.Fatal(err)
	}
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	surface := make([]byte, qtfb.Bytes(size))
	for turn, g := range map[qtfb.Turn]layout.Geometry{qtfb.TurnNone: layout.Portrait, qtfb.TurnLeft: layout.Landscape} {
		p := paint.New(g, fonts, screens.About{}, atlas)
		for _, v := range timedViews {
			for _, year := range timedYears {
				d := application.Open(atlas, opened{application.State{Year: year, View: v.view}}, log.Default())
				b.Run(fmt.Sprintf("%s/%s/%d", g.Layout, v.name, year), func(b *testing.B) {
					for b.Loop() {
						frame := p.Maps(d.Maps(g.Single.Map.Size()), true, true)
						if err := qtfb.Pack(surface, frame, size, turn); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		}
	}
}

// NFR-START-001: what is read before the first map.
func BenchmarkLoad(b *testing.B) {
	for b.Loop() {
		if _, err := borders.Load(); err != nil {
			b.Fatal(err)
		}
	}
}
