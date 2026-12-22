package app

import (
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/article"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"

	"chronoatlas/internal/application"
	"chronoatlas/internal/ui/layout"
	"chronoatlas/internal/ui/paint"
)

const ashArticle = "Ash (state)"

var card = geo.Single.CardParts()

// ash is the app with Ash's card showing.
func ash(t *testing.T) *rig {
	r := opened(t)
	r.place(geo.Single, 10, 10)
	r.sees(ashCard)
	return r
}

// FR-021, FR-022, NFR-NET-001: nothing is fetched until an article is asked
// for; it opens at its first page, Back returns to the map with the card and
// it opens again, whole, with the network off.
func TestReadingAboutAState(t *testing.T) {
	t.Parallel()
	r := ash(t)
	if n := r.web.Requests(); n != 0 {
		t.Errorf("%d requests before any was asked for", n)
	}
	r.tap(card.Read)
	r.sees("article " + ashArticle + " 0/")
	r.sees("article "+ashArticle+" 0/", "1 pictures")
	r.tap(geo.Reader.StoryNext)
	r.sees("article " + ashArticle + " 1/")
	r.screen.Turn(t, surface.Landscape)
	r.sees("article " + ashArticle + " 1/")
	r.screen.Turn(t, surface.Portrait)
	r.sees("article " + ashArticle + " 1/")
	last := testkit.PictureLink(ashArticle + testkit.LastPicture)
	testkit.Eventually(t, "the last picture", func() bool { return r.web.Has(last) })
	testkit.Eventually(t, "the tablet let go", func() bool { return r.holds.Held() == 0 })
	r.web.Set(func(w *testkit.Web) { w.Err = testkit.ErrDown })
	r.tap(geo.Reader.StoryBack)
	r.sees("map 1279 CE", ashCard)
	r.tap(card.Read)
	r.sees("article " + ashArticle + " 0/")
}

// FR-023: an article that cannot be had is said on the card, by its reason;
// another tap tries again; closing the card forgets it.
func TestAnArticleThatCannotBeHad(t *testing.T) {
	t.Parallel()
	r := ash(t)
	for want, err := range map[string]error{
		application.ArticleOffline: testkit.ErrDown, application.ArticleNone: reading.ErrNoArticle, application.ArticleRefused: reading.ErrRefused,
	} {
		r.web.Set(func(w *testkit.Web) { w.Err = err })
		r.tap(card.Read)
		r.sees("card Ash: " + application.ArticleFetching)
		r.sees("card Ash: " + want)
	}
	if !r.log.Says(ashArticle) {
		t.Error("the log does not say why")
	}
	r.tap(card.Close)
	r.sees("2 states at 0 12; closer")
	r.place(geo.Single, 10, 10)
	r.sees(ashCard)
}

// An article that comes once the reader has moved on is kept and does not take
// the screen.
func TestAnArticleComesLate(t *testing.T) {
	t.Parallel()
	r := ash(t)
	gate := make(chan struct{})
	r.web.Set(func(w *testkit.Web) { w.Held = gate })
	r.tap(card.Read)
	r.sees(application.ArticleFetching)
	r.tap(card.Read) // under way already
	r.sees(application.ArticleFetching)
	testkit.Eventually(t, "the request", func() bool { return r.web.Requests() == 1 })
	if r.holds.Held() != 1 {
		t.Error("asleep while fetching")
	}
	r.place(geo.Single, 45, 5)
	r.sees("card Birch Kingdom: 200")
	close(gate)
	r.sees("card Birch Kingdom: 200")
	if !r.lib.Has(ashArticle) {
		t.Error("the article was not kept")
	}
	r.control(layout.NavYear)
	r.sees("pad")
}

// Asking for another article gives up the one before; one that comes while
// another screen is open leaves that screen alone.
func TestAnotherArticleIsAskedFor(t *testing.T) {
	t.Parallel()
	r := ash(t)
	r.web.Set(func(w *testkit.Web) { w.Held = make(chan struct{}) })
	r.tap(card.Read)
	r.sees(application.ArticleFetching)
	r.place(geo.Single, 45, 5)
	r.sees("card Birch Kingdom: 200")
	testkit.Eventually(t, "the request", func() bool { return r.web.Requests() == 1 })
	gate := make(chan struct{})
	r.web.Set(func(w *testkit.Web) { w.Held = gate })
	r.tap(card.Read)
	r.sees("card Birch Kingdom: " + application.ArticleFetching)
	r.control(layout.NavFind)
	r.sees("find")
	close(gate)
	testkit.Eventually(t, "the article", func() bool { return r.lib.Has("Birch Kingdom") })
	r.tap(geo.Reader.StoryBack)
	r.sees("map 1279 CE")
	if r.lib.Has(ashArticle) {
		t.Error("the article given up was kept")
	}
}

// A kept article that cannot be read is fetched again.
func TestAKeptArticleThatIsBroken(t *testing.T) {
	t.Parallel()
	r := ash(t)
	_ = r.lib.Save(article.Article{Topic: article.Topic{Title: ashArticle}})
	r.lib.Boom(ashArticle)
	r.tap(card.Read)
	r.sees("message " + InternalFault + ": library bug")
	r.lib.Boom("")
	r.screen.Turn(t, surface.Portrait)
	r.sees("map 1279 CE", ashCard)
}

// A panic beside the loop, in it or in a picture is a screen that says so and
// a line in the log; the app goes on.
func TestAFaultIsAScreen(t *testing.T) {
	t.Parallel()
	r := ash(t)
	r.web.Set(func(w *testkit.Web) { w.Boom = true })
	r.tap(card.Read)
	r.sees("message " + InternalFault + ": web bug")
	if !r.log.Says("panic: web bug") {
		t.Error("the log does not say why")
	}
	r.screen.Turn(t, surface.Portrait)
	r.sees("map 1279 CE", ashCard)
	r.store.boom = true
	r.tap(geo.Single.Later)
	r.sees("message " + InternalFault + ": store bug")
	r.store.boom = false
	a, err := testkit.NewWeb().Article(t.Context(), article.Topic{Title: ashArticle})
	if err != nil {
		t.Fatal(err)
	}
	_ = r.lib.Save(a)
	r.screen.Turn(t, surface.Portrait)
	r.sees("map 1301 CE", ashCard)
	r.tap(card.Read)
	r.sees("message " + InternalFault + ": web bug")
}

func TestAPainterForEachLayout(t *testing.T) {
	t.Parallel()
	l, p := drawn{&paint.Painter{}}, drawn{&paint.Painter{}}
	both := Painters{Landscape: l, Portrait: p}
	if both.For(surface.Landscape) != Painter(l) || both.For(surface.Portrait) != Painter(p) {
		t.Error("a layout has the other's painter")
	}
}
