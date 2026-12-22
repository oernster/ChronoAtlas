package sources

import (
	"cmp"

	"chronoatlas/internal/domain"
)

// colour gives every state one of the hues, as few neighbours as can be
// sharing one (FR-003). The state whose neighbours already show the most
// hues goes first, since it has the least choice (Brélaz's order); each takes
// the hue fewest of its neighbours have, then the one used least so far.
// States are then recoloured one at a time for as long as that parts a pair.
func colour(s *domain.Source) {
	beside := make([][]int, len(s.States))
	for _, p := range Neighbours(*s) {
		beside[p[0]] = append(beside[p[0]], p[1])
		beside[p[1]] = append(beside[p[1]], p[0])
	}
	const none = -1
	for i := range s.States {
		s.States[i].Hue = none
	}
	var used [domain.Hues]int
	around := func(i int) (n [domain.Hues]int) {
		for _, j := range beside[i] {
			if h := s.States[j].Hue; h != none {
				n[h]++
			}
		}
		return n
	}
	best := func(i int) int {
		n, out := around(i), 0
		for h := range n {
			if cmp.Or(cmp.Compare(n[h], n[out]), cmp.Compare(used[h], used[out])) < 0 {
				out = h
			}
		}
		return out
	}
	shown := func(i int) (n int) {
		for _, c := range around(i) {
			if c > 0 {
				n++
			}
		}
		return n
	}
	for range s.States {
		next, most := none, 0
		for i, st := range s.States {
			if st.Hue != none {
				continue
			}
			if n := shown(i); next == none || cmp.Or(cmp.Compare(n, most), cmp.Compare(len(beside[i]), len(beside[next]))) > 0 {
				next, most = i, n
			}
		}
		h := best(next)
		s.States[next].Hue = h
		used[h]++
	}
	for changed := true; changed; {
		changed = false
		for i := range s.States {
			was, now := s.States[i].Hue, best(i)
			if n := around(i); n[now] < n[was] {
				used[was]--
				used[now]++
				s.States[i].Hue, changed = now, true
			}
		}
	}
}
