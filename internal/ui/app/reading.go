package app

import (
	"context"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/ui/reader"

	"chronoatlas/internal/application"
)

// noted is maps with what is known of the article being fetched on the cards
// of its state.
func (a *App) noted(maps []application.Map) []application.Map {
	for _, m := range maps {
		if m.Card == nil || !m.Card.Recorded {
			continue
		}
		if says := a.fetcher.Says(a.d.Desk.Topic(m.Card.Record)); says != "" {
			m.Card.Under = says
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
	a.fetcher.Ask(ctx, title)
}

// tookArticle opens an article fetched if its state's card is still showing;
// one that could not be had is said on the card (FR-023).
func (a *App) tookArticle(ctx context.Context, f reader.Fetched) {
	got := a.fetcher.Took(f)
	if got == reader.Faulted {
		a.fault(f.Fault)
		return
	}
	if got == reader.Stale || a.over != onMap {
		return
	}
	if got == reader.Ready && a.showing(f.Title) {
		a.open(f.Title)
	}
	a.draw(ctx)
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
