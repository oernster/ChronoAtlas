package layout

import (
	"image"
)

// rowHeight is that of a row of any list.
const rowHeight = 150

// lists places a list's rows and the button over them.
func (g *Geometry) lists() {
	const (
		actionW   = 620
		actionH   = 110
		actionTop = 40
	)
	g.Action = rect(g.Width-Margin-actionW, actionTop, actionW, actionH)
	body := g.Reader.StoryBody
	for y := body.Min.Y; y+rowHeight <= body.Max.Y; y += rowHeight {
		g.Rows = append(g.Rows, rect(Margin, y, body.Dx(), rowHeight))
	}
}

// Key is a key of the search's keyboard or of the number pad: Types is what it
// enters; empty for one named by Does.
type Key struct {
	Box   image.Rectangle
	Types string
	Does  Doing
}

// Doing is what a key does other than enter what it shows.
type Doing int

const (
	Typing Doing = iota
	Space
	Delete
	BCE
	CE
)

// The keyboard, a key a unit wide but the last two.
var keyRows = []string{"qwertyuiop", "asdfghjkl", "zxcvbnm"}

const (
	keyColumns = 10
	keyGap     = 14
	keyHeight  = 116
	keysDrop   = 24 // from the keys' foot to the buttons that turn pages
	typedTop   = 140
	typedH     = 110
	foundDrop  = 20
)

// search places the search: the letters typed, the rows found, down of them
// in across columns, then the keyboard.
func (g *Geometry) search(down, across int) {
	body := g.Reader.StoryBody
	g.Typed = rect(Margin, typedTop, body.Dx(), typedH)
	width := (body.Dx() - (across-1)*Margin) / across
	for i := range down * across {
		g.Found = append(g.Found, rect(Margin+i/down*(width+Margin), g.Typed.Max.Y+foundDrop+i%down*rowHeight, width, rowHeight))
	}
	unit := (body.Dx() + keyGap) / keyColumns
	top := g.Reader.StoryBack.Min.Y - keysDrop - len(keyRows)*(keyHeight+keyGap) + keyGap
	for r, letters := range keyRows {
		y := top + r*(keyHeight+keyGap)
		x := Margin
		if r == 1 {
			x += unit / 2
		}
		for _, l := range letters {
			g.Keys = append(g.Keys, Key{Box: rect(x, y, unit-keyGap, keyHeight), Types: string(l)})
			x += unit
		}
		if r == len(keyRows)-1 {
			wide := (Margin + body.Dx() + keyGap - x) / len([]Doing{Space, Delete})
			for i, d := range []Doing{Space, Delete} {
				g.Keys = append(g.Keys, Key{Box: rect(x+i*wide, y, wide-keyGap, keyHeight), Does: d})
			}
		}
	}
}

// Pad is the number pad: the digits typed, its keys and the baseline of the
// line under them.
type Pad struct {
	Digits image.Rectangle
	Keys   []Key
	NoteY  int
}

// pad places the number pad's keys, w by h: the digits in three columns, BCE
// and CE beside them, each two rows tall.
func (g *Geometry) pad(w, h, top, digitsTop, noteY int) {
	const (
		gap     = 24
		columns = 4
		nine    = 9
		three   = 3
		digitsH = 140
	)
	left := (g.Width - columns*w - (columns-1)*gap) / 2
	at := func(column, row, wide, tall int) image.Rectangle {
		return rect(left+column*(w+gap), top+row*(h+gap), wide*w+(wide-1)*gap, tall*h+(tall-1)*gap)
	}
	g.Pad = Pad{Digits: rect(left, digitsTop, columns*w+(columns-1)*gap, digitsH), NoteY: noteY}
	for i := range nine {
		g.Pad.Keys = append(g.Pad.Keys, Key{Box: at(i%three, i/three, 1, 1), Types: string(rune('1' + i))})
	}
	g.Pad.Keys = append(g.Pad.Keys,
		Key{Box: at(0, three, 1, 1), Types: "0"}, Key{Box: at(1, three, 2, 1), Does: Delete},
		Key{Box: at(three, 0, 1, 2), Does: BCE}, Key{Box: at(three, 2, 1, 2), Does: CE})
}

// Pressed is the key of keys at p.
func Pressed(keys []Key, p image.Point) (Key, bool) {
	for _, k := range keys {
		if p.In(k.Box) {
			return k, true
		}
	}
	return Key{}, false
}
