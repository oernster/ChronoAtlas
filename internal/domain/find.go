package domain

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// plain are the plain letters behind the ones with marks that the names in
// the borders' source use, lower case. A test over the borders holds that
// none is missing.
var plain = letters(map[rune]string{
	'a': "àáâãāạ", 'c': "ç", 'd': "đ", 'e': "éêễệ", 'i': "íïīị", 'l': "ł",
	'n': "ñ", 'o': "óôöơ", 's': "ś", 'u': "úüư", 'y': "ý",
})

func letters(marked map[rune]string) map[rune]rune {
	out := map[rune]rune{}
	for p, all := range marked {
		for _, r := range all {
			out[r] = p
		}
	}
	return out
}

// Fold is s as Find reads it: lower case, letters without their marks, its
// words parted by single spaces.
func Fold(s string) string {
	s = strings.Map(func(r rune) rune {
		r = unicode.ToLower(r)
		if p, ok := plain[r]; ok {
			return p
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return ' '
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// Find are the states with a word starting with typed, whatever the marks on
// their letters (FR-027): those whose name starts with it first, then by
// name. Nothing typed finds none.
func (a *Atlas) Find(typed string) []int {
	typed = Fold(typed)
	if typed == "" {
		return nil
	}
	var out []int
	for i, name := range a.folded {
		if strings.HasPrefix(name, typed) || strings.Contains(name, " "+typed) {
			out = append(out, i)
		}
	}
	later := func(i int) int {
		if strings.HasPrefix(a.folded[i], typed) {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(out, func(i, j int) int {
		return cmp.Or(cmp.Compare(later(i), later(j)), cmp.Compare(a.folded[i], a.folded[j]))
	})
	return out
}
