package domain

import "math"

// The world as the whole map shows it (REQUIREMENTS.md 3.4): all the way
// round, from the far north to the 60th parallel south, a degree of longitude
// drawn 0.8 as long as one of latitude.
const (
	worldWest, worldEast   = -180.0, 180.0
	worldSouth, worldNorth = -60.0, 85.0
	worldSqueeze           = 0.8
)

// World is the middle of the whole map.
var World = Place{(worldWest + worldEast) / 2, (worldSouth + worldNorth) / 2}

// MostZoom is how many times the whole map's scale can be doubled (FR-008).
const MostZoom = 5

// leastSqueeze stops a view of the far north from being drawn ever taller.
const leastSqueeze = 0.2

// View is the part of the world on the map: its middle and how many times
// the whole map's scale has been doubled.
type View struct {
	Middle Place
	Zoom   int
}

// WholeWorld is the view of all of it.
var WholeWorld = View{Middle: World}

// Usable is v held within what a view can be, for one read from a file.
func (v View) Usable() View {
	if math.IsNaN(v.Middle.Lon) || math.IsNaN(v.Middle.Lat) {
		return WholeWorld
	}
	v.Middle.Lon = max(worldWest, min(v.Middle.Lon, worldEast))
	v.Middle.Lat = max(worldSouth, min(v.Middle.Lat, worldNorth))
	v.Zoom = max(0, min(v.Zoom, MostZoom))
	return v
}

// Zoomed is v at by doublings more about the place about; false when that is
// past a limit.
func (v View) Zoomed(by int, about Place) (View, bool) {
	z := v.Zoom + by
	if z < 0 || z > MostZoom {
		return v, false
	}
	return View{Middle: about, Zoom: z}, true
}

// Frame is a view on a map of a size in pixels: it turns places into pixels
// from the map's top left corner and back.
type Frame struct {
	View
	Width, Height int
	// perLon and perLat are pixels to a degree.
	perLon, perLat float64
}

// On is v on a map of width by height, its middle moved so the map stops at
// the world's edge (FR-009).
func (v View) On(width, height int) Frame {
	w, h := float64(width), float64(height)
	whole := min(w/(worldEast-worldWest), h*worldSqueeze/(worldNorth-worldSouth))
	f := Frame{View: v, Width: width, Height: height, perLon: whole * math.Exp2(float64(v.Zoom))}
	f.Middle.Lon = held(v.Middle.Lon, w/f.perLon, worldWest, worldEast)
	// How much latitude the map holds depends on the latitude of its middle,
	// so the two are settled together.
	const settled = 12
	for range settled {
		f.perLat = f.perLon / squeeze(f.Middle.Lat, v.Zoom)
		f.Middle.Lat = held(v.Middle.Lat, h/f.perLat, worldSouth, worldNorth)
	}
	f.perLat = f.perLon / squeeze(f.Middle.Lat, v.Zoom)
	return f
}

// squeeze is how long a degree of longitude is drawn beside one of latitude.
func squeeze(lat float64, zoom int) float64 {
	if zoom == 0 {
		return worldSqueeze
	}
	const halfTurn = 180
	return max(leastSqueeze, math.Cos(lat*math.Pi/halfTurn))
}

// held is middle moved so that span about it lies between low and high; the
// middle of the two when span is longer.
func held(middle, span, low, high float64) float64 {
	const half = 2
	if span >= high-low {
		return (low + high) / half
	}
	return max(low+span/half, min(middle, high-span/half))
}

// Pixel is where p is drawn, from the map's top left corner.
func (f Frame) Pixel(p Place) (x, y float64) {
	const half = 2
	return float64(f.Width)/half + (p.Lon-f.Middle.Lon)*f.perLon, float64(f.Height)/half - (p.Lat-f.Middle.Lat)*f.perLat
}

// Corner is where a corner of a border is drawn.
func (f Frame) Corner(p Point) (x, y float64) { return f.Pixel(p.Place()) }

// Place is the place drawn at x, y.
func (f Frame) Place(x, y float64) Place {
	const half = 2
	return Place{f.Middle.Lon + (x-float64(f.Width)/half)/f.perLon, f.Middle.Lat - (y-float64(f.Height)/half)/f.perLat}
}

// Box is what the map holds of the world, in units.
func (f Frame) Box() Box {
	nw, se := f.Place(0, 0), f.Place(float64(f.Width), float64(f.Height))
	w, n := nw.units()
	e, s := se.units()
	return Box{w, s, e, n}
}

// Dragged is the view once the map has been pulled by x, y pixels.
func (f Frame) Dragged(x, y int) View {
	const half = 2
	return View{Middle: f.Place(float64(f.Width)/half-float64(x), float64(f.Height)/half-float64(y)), Zoom: f.Zoom}.
		On(f.Width, f.Height).View
}

// Round is the closest view of a map of width by height with all of b on it
// (FR-029).
func Round(b Box, width, height int) View {
	x, y := b.middle()
	middle := Place{x / UnitsPerDegree, y / UnitsPerDegree}
	for zoom := MostZoom; zoom > 0; zoom-- {
		if f := (View{Middle: middle, Zoom: zoom}).On(width, height); f.Box().Holds(b) {
			return f.View
		}
	}
	return WholeWorld
}
