package app

import (
	"context"
	"errors"
	"fmt"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/article"
	"remarkablepro-common/ui/reader"

	"chronoatlas/internal/application"
)

// fetching is the article being fetched beside the run loop: what the card of
// its state says meanwhile and once it could not be had.
type fetching struct {
	title, says string
	fetched     chan fetched
	// leave gives up the article before, whose pictures may still be coming.
	leave context.CancelFunc
}

// fetched is an article fetched, else why it could not be; fault is a panic
// the work stopped on.
type fetched struct {
	title string
	err   error
	fault string
}

func newFetching() fetching { return fetching{fetched: make(chan fetched), leave: func() {}} }

// noted is maps with what is known of the article being fetched on the cards
// of its state.
func (a *App) noted(maps []application.Map) []application.Map {
	for _, m := range maps {
		if a.says != "" && m.Card != nil && m.Card.Recorded && a.d.Desk.Topic(m.Card.Record) == a.title {
			m.Card.Under = a.says
		}
	}
	return maps
}

// read opens the article titled title, having it fetched first unless it is
// kept (FR-021, FR-022).
func (a *App) read(ctx context.Context, title string) {
	if a.d.Stock.Library.Has(title) && a.open(title) {
		return
	}
	if a.title == title && a.says == application.ArticleFetching {
		return
	}
	a.leave()
	a.title, a.says = title, application.ArticleFetching
	ctx, a.leave = context.WithCancel(ctx)
	go a.fetch(ctx, title)
}

// fetch has an article fetched, answers, then has its pictures fetched so it
// can be read whole with the network off. It runs beside the loop and touches
// only the ports.
func (a *App) fetch(ctx context.Context, title string) {
	defer a.d.Awake()()
	answer := func(f fetched) {
		f.title = title
		select {
		case a.fetched <- f:
		case <-ctx.Done():
		}
	}
	defer func() {
		if p := recover(); p != nil {
			answer(fetched{fault: fmt.Sprint(p)})
		}
	}()
	topic := article.Topic{Title: title}
	err := a.d.Stock.Fetch(ctx, topic)
	answer(fetched{err: err})
	if err == nil {
		a.d.Stock.Bodies(ctx, []article.Topic{topic})
	}
}

// tookArticle opens an article fetched if its state's card is still showing;
// one that could not be had is said on the card (FR-023).
func (a *App) tookArticle(ctx context.Context, f fetched) {
	if f.fault != "" {
		a.title, a.says = "", ""
		a.fault(f.fault)
		return
	}
	if f.title != a.title {
		return
	}
	if f.err != nil {
		a.d.Log.Printf("article %q: %v", f.title, f.err)
		a.says = whyNot(f.err)
	} else {
		a.says = ""
	}
	if a.over != onMap {
		return
	}
	if f.err == nil && a.showing(f.title) {
		a.open(f.title)
	}
	a.draw(ctx)
}

// whyNot is what the card says of an article that could not be had.
func whyNot(err error) string {
	switch {
	case errors.Is(err, reading.ErrNoArticle):
		return application.ArticleNone
	case errors.Is(err, reading.ErrRefused):
		return application.ArticleRefused
	}
	return application.ArticleOffline
}

// forget drops what the card says of an article that could not be had, once
// the card has gone.
func (a *App) forget() {
	if a.says != application.ArticleFetching {
		a.title, a.says = "", ""
	}
}

// showing reports whether a card showing is that of the state the article
// titled title is about.
func (a *App) showing(title string) bool {
	for _, m := range a.d.Desk.Maps(a.mapSize(a.painter())) {
		if m.Card != nil && m.Card.Recorded && a.d.Desk.Topic(m.Card.Record) == title {
			return true
		}
	}
	return false
}

// open shows the kept article titled title; false when it cannot be read.
func (a *App) open(title string) bool {
	kept, ok := a.d.Stock.Kept(title)
	if ok {
		a.show(onArticle)
		a.article = reader.Article{Title: title, Reading: reading.Word(kept, a.d.Has)}
	}
	return ok
}

// tookPictures keeps a batch's pictures and draws again when one is on the
// page showing.
func (a *App) tookPictures(ctx context.Context, b reader.Batch) {
	if !a.pictures.Took(b) {
		return
	}
	if b.Fault != "" {
		a.fault(b.Fault)
		return
	}
	if a.over == onArticle && a.article.Shows(b, a.page) {
		a.draw(ctx)
	}
}
