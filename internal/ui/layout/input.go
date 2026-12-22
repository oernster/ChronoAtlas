package layout

import (
	"image"

	"remarkablepro-common/ui/keys"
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

// What the number pad's own keys do.
const (
	BCE = keys.Own + iota
	CE
)

const (
	keysDrop  = 24 // from the keys' foot to the buttons that turn pages
	typedTop  = 140
	typedH    = 110
	foundDrop = 20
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
	board := keys.Letters
	top := g.Reader.StoryBack.Min.Y - keysDrop - keys.Tall(board)
	g.Keys = keys.Board(image.Pt(Margin, top), body.Dx(), board)
}

// Pad is the number pad: the digits typed, its keys and the baseline of the
// line under them.
type Pad struct {
	Digits image.Rectangle
	Keys   []keys.Key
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
		g.Pad.Keys = append(g.Pad.Keys, keys.Key{Box: at(i%three, i/three, 1, 1), Types: string(rune('1' + i))})
	}
	g.Pad.Keys = append(g.Pad.Keys,
		keys.Key{Box: at(0, three, 1, 1), Types: "0"}, keys.Key{Box: at(1, three, 2, 1), Does: keys.Delete, Label: "Delete"},
		keys.Key{Box: at(three, 0, 1, 2), Does: BCE, Label: "BCE"}, keys.Key{Box: at(three, 2, 1, 2), Does: CE, Label: "CE"})
}
