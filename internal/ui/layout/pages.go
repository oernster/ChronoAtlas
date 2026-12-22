package layout

import (
	"image"

	"remarkablepro-common/domain/surface"

	"chronoatlas/internal/domain"
)

// Landscape is the map of LAYOUT-MOCKUP.svg, 2160 by 1620; the two compared
// stand side by side.
var Landscape = landscape()

func landscape() Geometry {
	const (
		header     = 124
		mapHeight  = 1088
		yearY      = appBaseline
		yearPx     = AppPx
		yearX      = 1760
		apart      = 290
		arrowTop   = 10
		mark       = 104
		countX     = 480
		cardW      = 1200
		cardH      = 300
		cardUp     = 340
		timeline   = 1262
		creditY    = 1424
		navRule    = 1462
		barTop     = 1332
		pairMapH   = 1240
		pairCardH  = 480
		pairInset  = 20
		foundRows  = 4
		foundWide  = 2
		padW, padH = 300, 196
		padTop     = 344
		digitsTop  = 180
		padNoteY   = 1296
	)
	g := base(surface.Landscape, navRule, barTop)
	mid := g.Width / 2
	g.Single = Panel{
		Map: rect(0, header, g.Width, mapHeight), Year: image.Pt(yearX, yearY), YearPx: yearPx,
		Card: rect(Margin, header+mapHeight-cardUp, cardW, cardH),
	}.arrows(apart, arrowTop)
	g.Mark, g.Count = rect(Margin, arrowTop, mark, mark), image.Pt(countX, countY)
	for i := range g.Pair {
		m := rect(i*mid, pairHeader, mid, pairMapH)
		g.Pair[i] = Panel{
			Map: m, Year: image.Pt(m.Min.X+mid/2, pairYearY), YearPx: pairYearPx, Tall: true,
			Card: rect(m.Min.X+pairInset, m.Max.Y-pairInset-pairCardH, mid-pairInset-pairInset, pairCardH),
		}.arrows(pairApart, pairArrow)
	}
	g.timeline(timeline)
	g.Credits, g.PairCredits = []int{creditY}, []int{creditY}
	g.search(foundRows, foundWide)
	g.pad(padW, padH, padTop, digitsTop, padNoteY)
	return g
}

// Portrait is the map of PORTRAIT-MOCKUP.svg, 1620 by 2160: the largest
// states or the card beneath the map; the two compared stand one above the
// other.
var Portrait = portrait()

func portrait() Geometry {
	const (
		header     = 240
		mapHeight  = 816
		yearY      = 208
		yearPx     = 104
		apart      = 480
		arrowTop   = 120
		markTop    = 20
		mark       = 200
		countX     = 1366
		cardTop    = 1100
		cardH      = 480
		timeline   = 1748
		creditY    = 1922
		navRule    = 2010
		barTop     = 1880
		pairMapH   = 780
		pairCardH  = 300
		pairInset  = 20
		foundRows  = 7
		foundWide  = 1
		padW, padH = 360, 270
		padTop     = 420
		digitsTop  = 230
		padNoteY   = 1690
	)
	g := base(surface.Portrait, navRule, barTop)
	mid := g.Width / 2
	g.Single = Panel{
		Map: rect(0, header, g.Width, mapHeight), Year: image.Pt(mid, yearY), YearPx: yearPx, Tall: true,
		Card: rect(Margin, cardTop, g.Width-Margin-Margin, cardH),
	}.arrows(apart, arrowTop)
	g.Mark, g.Count = rect(Margin, markTop, mark, mark), image.Pt(countX, countY)
	for i := range g.Pair {
		top := i * (pairHeader + pairMapH)
		m := rect(0, top+pairHeader, g.Width, pairMapH)
		g.Pair[i] = Panel{
			Map: m, Year: image.Pt(mid, top+pairYearY), YearPx: pairYearPx,
			Card: rect(Margin, m.Max.Y-pairInset-pairCardH, g.Width-Margin-Margin, pairCardH),
		}.arrows(pairApart, top+pairArrow)
	}
	g.timeline(timeline)
	g.Credits = []int{creditY, creditY + creditStep}
	g.PairCredits = g.Credits
	g.largest()
	g.search(foundRows, foundWide)
	g.pad(padW, padH, padTop, digitsTop, padNoteY)
	return g
}

// largest places the largest states' rows in two columns.
func (g *Geometry) largest() {
	const (
		titleY  = 1134
		top     = 1166
		step    = 86
		columns = 2
		column  = 780
		width   = 750
		rows    = domain.Largest / columns
	)
	g.Largest.TitleY = titleY
	for i := range domain.Largest {
		g.Largest.Rows = append(g.Largest.Rows, rect(Margin+i/rows*column, top+i%rows*step, width, step))
	}
}
