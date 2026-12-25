package paint

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"inkepoch"
	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/plot"
	"inkepoch/internal/ui/theme"
	"inkepoch/testkit"
)

var both = []layout.Geometry{layout.Landscape, layout.Portrait}

func painterIn(t *testing.T, g layout.Geometry) *Painter {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	about, err := screens.NewAbout(inkepoch.Manifest, inkepoch.Logo)
	if err != nil {
		t.Fatal(err)
	}
	return New(g, fonts, about, testkit.World())
}

// Nothing worded is wider than its place, in any state it can be in.
func TestEveryWordFitsItsPlace(t *testing.T) {
	t.Parallel()
	const apart = 16
	for _, g := range both {
		p := painterIn(t, g)
		c := canvas.New(p.fonts, 1, 1)
		fits := func(s string, px int, bold bool, room int) {
			t.Helper()
			if w := c.TextWidth(s, px, bold); w+apart > room {
				t.Errorf("%s: %q is %d wide in %d", g.Layout, s, w, room)
			}
		}
		for _, comparing := range []bool{false, true} {
			for marked := screens.NoControl; marked < layout.NavControls; marked++ {
				cells := p.NavCells(marked, comparing)
				for i, r := range cells {
					next := g.MenuControl.Min.X
					if i+1 < len(cells) {
						next = cells[i+1].Min.X
					}
					if next-r.Max.X < apart {
						t.Errorf("%s: %q ends %d before what follows", g.Layout, navLabels[i], next-r.Max.X)
					}
				}
			}
		}
		longest := domain.Year(-3400).String()
		for _, pn := range append(g.Panels(1), g.Panels(len(g.Pair))...) {
			fits(longest, pn.YearPx, true, pn.Later.Min.X-pn.Earlier.Max.X)
			at := pn.CardParts()
			fits(readLabel, layout.ReadPx, true, at.Read.Dx())
			fits(historyLabel, layout.ReadPx, true, at.History.Dx())
			fits(worldLabel, layout.WorldPx, true, pn.Button(layout.World).Dx()+apart/2)
			for _, s := range []string{reader.SaysFetching, reader.SaysOffline, reader.SaysNone, reader.SaysRefused, longest + " to " + longest} {
				fits(s, layout.ReadPx, false, at.UnderRight-at.Under.X)
			}
			fits(application.NothingRecorded, layout.TitlePx, true, at.NameRight-at.Swatch.Min.X)
		}
		full := g.Width - 2*layout.Margin
		name := max(c.StyledWidth(appName, layout.AppPx, canvas.SerifBold), c.StyledWidth(application.Subtitle, layout.TagPx, canvas.SerifItalic))
		count := c.TextWidth(application.Count(application.Map{Records: make([]int, 999)}), layout.ReadPx, false)
		spans := [][2]int{{0, layout.Margin}, {g.Mark.Min.X, g.Mark.Max.X}, {g.Name.X - name/2, g.Name.X + name/2}, {g.Count.X - count/2, g.Count.X + count/2}, {g.Width - layout.Margin, g.Width}}
		if g.Single.Earlier.Min.Y < g.Name.Y {
			spans = append(spans, [2]int{g.Single.Earlier.Min.X, g.Single.Later.Max.X})
		}
		for i, s := range spans {
			for _, o := range spans[:i] {
				if s[0] < o[1] && o[0] < s[1] {
					t.Errorf("%s: %v and %v in the banner overlap", g.Layout, o, s)
				}
			}
		}
		if g.Name.X != g.Width/2 || g.Tag.X != g.Name.X {
			t.Errorf("%s: the middles of the name and the tagline are at %d and %d of %d", g.Layout, g.Name.X, g.Tag.X, g.Width)
		}
		for _, s := range []string{application.PadHint, application.NoteHeld(), application.NoteSame(-3400), application.NoteNotKept} {
			fits(s, layout.ReadPx, true, full)
		}
		fits(application.KeepLabel, layout.ReadPx, true, g.Action.Dx())
		fits(application.BookmarksTitle, screens.StoryTitlePx, true, g.Action.Min.X-layout.Margin)
		fits(application.PlaceTitle, screens.StoryTitlePx, true, full)
		fits(application.CompareTitle, screens.StoryTitlePx, true, full)
		fits(application.List{Empty: application.NoBookmarks}.Empty, layout.ReadPx, false, full)
		widest := ""
		for range full {
			widest = application.Entered(widest, "m", false)
		}
		fits(widest, keys.Px, true, g.Typed.Dx())
		fits("8888", layout.DigitPx, true, g.Pad.Digits.Dx())
		for _, k := range append(append([]keys.Key{}, g.Keys...), g.Pad.Keys...) {
			if k.Does != keys.Typing {
				fits(k.Label, layout.ReadPx, true, k.Box.Dx())
			}
		}
		credits := []string{strings.Join(application.MapCredits, " ")}
		if len(g.Credits) > 1 {
			credits = application.MapCredits
		}
		for _, s := range credits {
			fits(s, layout.CreditPx, false, full)
		}
		for i, s := range domain.Stops[1:] {
			between := g.Timeline.X(s) - g.Timeline.X(domain.Stops[i])
			fits(domain.StopLabel(domain.Stops[i]), layout.StopPx, false, between+c.TextWidth(domain.StopLabel(domain.Stops[i]), layout.StopPx, false)/2-c.TextWidth(domain.StopLabel(s), layout.StopPx, false)/2)
		}
	}
}

// FR-004: a name is written whole on one line, else two, inside its place and
// clear of what is taken; a state too small for it has none.
func TestWhereANameGoes(t *testing.T) {
	t.Parallel()
	c := canvas.New(painterIn(t, layout.Portrait).fonts, 1, 1)
	map1 := image.Rect(0, 0, 1000, 600)
	const name, px = "Kingdom of the Birch", 34
	span := func(from, to int) plot.Run { return plot.Run{From: from, To: to, Y: 300} }
	box, written, ok := fits(c, name, px, span(200, 800), map1, nil)
	if !ok || len(written) != 1 || !box.In(map1) {
		t.Errorf("on wide land: %q in %v", written, box)
	}
	if _, written, ok = fits(c, name, px, span(450, 550), map1, nil); !ok || len(written) != 2 {
		t.Errorf("on narrow land: %q", written)
	}
	if _, written, ok = fits(c, name, px, span(499, 501), map1, nil); ok {
		t.Errorf("on a speck: %q", written)
	}
	if _, written, ok = fits(c, name, px, span(200, 800), map1, []image.Rectangle{box}); ok {
		t.Errorf("on another name: %q", written)
	}
	if _, written, ok = fits(c, name, px, span(0, 100), map1, nil); ok {
		t.Errorf("over the edge: %q", written)
	}
}

// FR-002, FR-003, FR-016: states in their colours, land with nothing recorded
// in grey, the sea white, the mark where the finger was.
func TestTheMapsColours(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		p := painterIn(t, g)
		size := g.Single.Map.Size()
		f := domain.WholeWorld.On(size.X, size.Y)
		at := func(lon, lat float64) image.Point {
			x, y := f.Pixel(domain.Place{Lon: lon, Lat: lat})
			return image.Pt(int(x), int(y)).Add(g.Single.Map.Min)
		}
		m := application.Map{Year: 1279, Frame: f, Records: []int{0, 1}, Card: &application.Card{Recorded: true, Record: 0, Place: domain.Place{Lon: 10, Lat: 3}}}
		img := p.Maps([]application.Map{m}, true, false)
		for _, c := range []struct {
			at   image.Point
			want any
		}{{at(3, 17), theme.Hue(3)}, {at(41, 9), theme.Hue(5)}, {at(30, -20), theme.Land}, {at(-100, 0), theme.White}, {at(10, 3), theme.Black}} {
			if got := img.RGBAAt(c.at.X, c.at.Y); any(got) != c.want {
				t.Errorf("%s: at %v the map is %v, want %v", g.Layout, c.at, got, c.want)
			}
		}
	}
}

// The screens with nothing in them, the shared ones and the article all come
// at the layout's size.
func TestEveryScreenHasItsLayoutsSize(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		p := painterIn(t, g)
		v := story.View{Title: "Sample", Body: []story.Block{{Text: "Words."}}}
		r := reading.Reading{View: v}
		for name, img := range map[string]*image.RGBA{
			"menu": p.Menu(), "about": p.About(screens.About{Title: "T"}), "choices": p.Choices("T", []string{"One"}, 0), "message": p.Message("T", "Detail"),
			"licence": p.Licence(v, 0), "article": p.Article(r, p.Lay(v), 0), "empty list": p.List(application.List{Title: "T", Empty: "None"}, 0, "", screens.NoControl),
			"empty search": p.Find("a ", application.List{Title: "T"}, 0), "pad": p.Pad(application.Pad{Title: "T", Note: "Note"}, layout.NavYear),
			"no states": p.Maps([]application.Map{{Year: 1, Frame: domain.WholeWorld.On(g.Single.Map.Dx(), g.Single.Map.Dy())}}, false, false),
		} {
			if img.Rect != image.Rect(0, 0, g.Width, g.Height) {
				t.Errorf("%s: %s is %v", g.Layout, name, img.Rect)
			}
		}
		if p.StoryPages(v) != 1 || p.Shared().Layout != g.Layout {
			t.Errorf("%s: another layout's screens", g.Layout)
		}
	}
}

func TestTheFontsHaveTheLettersUsed(t *testing.T) {
	t.Parallel()
	has := Has(painterIn(t, layout.Portrait).fonts)
	for _, r := range "éĐạệ−…" {
		if !has(r) {
			t.Errorf("no style has %q", r)
		}
	}
	if has('漢') {
		t.Error("the fonts claim a letter they lack")
	}
}
