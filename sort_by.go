package collection

import "slices"

// SortBy mutates the backing slice and returns it. Comparisons follow
// slices.SortStableFunc conventions. The first nonzero comparison decides
// the order. Equal elements retain their input order. Use Clone to sort a copy.
// @group Ordering
// @behavior mutable
// @chainable true
// @terminal false
//
// Example: sort by team, then by descending score
//
//	type Player struct {
//		Team  string
//		Score int
//	}
//	players := collection.New([]Player{{"B", 8}, {"A", 5}, {"A", 9}})
//	team := collection.OrderedBy(func(p Player) string { return p.Team })
//	score := collection.OrderedBy(func(p Player) int { return p.Score })
//	fmt.Println(players.Clone().SortBy(team.Asc(), score.Desc()))
//	// [{A 9} {A 5} {B 8}]
//	fmt.Println(players)
//	// [{B 8} {A 5} {A 9}]
func (c Slice[T]) SortBy(first func(T, T) int, rest ...func(T, T) int) Slice[T] {
	slices.SortStableFunc(c, func(a, b T) int {
		if order := first(a, b); order != 0 {
			return order
		}
		for _, compare := range rest {
			if order := compare(a, b); order != 0 {
				return order
			}
		}
		return 0
	})
	return c
}
