package domain

import "remarkablepro-common/domain/letters"

// Find are the states with a word starting with typed, whatever the marks on
// their letters (FR-027): those whose name starts with it first, then by
// name. Nothing typed finds none.
func (a *Atlas) Find(typed string) []int { return letters.Find(a.folded, typed) }
