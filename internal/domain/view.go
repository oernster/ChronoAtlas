package domain

import "remarkablepro-common/domain/geography"

// World is what the atlas has a map of (REQUIREMENTS.md 3.4): all the way
// round, from the far north to the 60th parallel south, a degree of longitude
// drawn 0.8 as long as one of latitude. Its scale can be doubled five times
// (FR-008).
var World = geography.Extent{West: -180, South: -60, East: 180, North: 85, Squeeze: 0.8, MostZoom: 5}

// WholeWorld is the view of all of it.
var WholeWorld = World.Whole()
