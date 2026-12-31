package collection_test

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"testing"

	"goforj.dev/collection/v4"
)

// TestPredicateComposition exercises short-circuiting and left-to-right grouping.
func TestPredicateComposition(t *testing.T) {
	positive := collection.Where(func(n int) bool { return n > 0 })
	even := func(n int) bool { return n%2 == 0 }
	fail := func(int) bool {
		t.Fatal("unexpected predicate evaluation")
		return false
	}
	if positive.And(fail)(0) || !positive.Or(fail)(1) {
		t.Fatal("short circuit failed")
	}
	if positive.Or(even).And(even)(1) {
		t.Fatal("And must apply to the whole previous expression")
	}
	match := positive.And(even)
	values := collection.Slice[int]{-2, -1, 0, 1, 2, 3}
	if slices.IndexFunc(values, match) != 4 || !slices.Equal(values.Filter(match.Not()), []int{-2, -1, 0, 1, 3}) {
		t.Fatal("unexpected negation or first match")
	}
	if !positive.Or(even)(-2) || positive.Or(even)(-1) {
		t.Fatal("Or skipped its right operand")
	}
}

// TestSelectorCompatibility protects callers that store v4.3 method values with explicit function types.
func TestSelectorCompatibility(t *testing.T) {
	field := collection.By(strings.ToLower)
	var is func(string) func(string) bool = field.Is
	if !collection.Where(is("go")).And(func(s string) bool { return len(s) == 2 })("Go") {
		t.Fatal("plain predicate failed")
	}
}

// TestOrderedField checks named numeric types, boundaries and reusable membership predicates.
func TestOrderedField(t *testing.T) {
	type score int
	key := collection.OrderedBy(func(v score) score { return v })
	values := collection.Slice[score]{1, 2, 3}
	choices := []score{1, 3}
	in, out := key.In(choices...), key.NotIn(choices...)
	choices[0] = 2
	for _, tc := range []struct {
		name  string
		match collection.Predicate[score]
		want  []score
	}{
		{"equal", key.Is(2), []score{2}},
		{"different", key.IsNot(2), []score{1, 3}},
		{"in", in, []score{1, 3}},
		{"not in", out, []score{2}},
		{"empty in", key.In(), nil},
		{"empty not in", key.NotIn(), values},
		{"custom", key.Where(func(n score) bool { return n%2 == 0 }), []score{2}},
		{"greater", key.Gt(2), []score{3}},
		{"greater or equal", key.Gte(2), []score{2, 3}},
		{"less", key.Lt(2), []score{1}},
		{"less or equal", key.Lte(2), []score{1, 2}},
		{"combined", key.Gte(2).And(key.Lt(3)), []score{2}},
	} {
		if got := values.Filter(tc.match); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestSortBy checks stable ties, native comparators, aliasing and multi-key priority.
func TestSortBy(t *testing.T) {
	type player struct {
		team  string
		score int
		id    int
	}
	team := collection.OrderedBy(func(p player) string { return p.team })
	score := collection.OrderedBy(func(p player) int { return p.score })
	players := collection.Slice[player]{{"B", 10, 1}, {"A", 3, 2}, {"A", 4, 3}, {"A", 4, 4}}
	got := players.SortBy(team.Asc(), score.Desc())
	ids := players.Map(func(p player) int { return p.id })
	if &got[0] != &players[0] || !slices.Equal(ids, []int{3, 4, 2, 1}) {
		t.Fatalf("unstable or out-of-place sort: %v", got)
	}
	if !slices.IsSortedFunc(got, team.Asc()) {
		t.Fatal("wrong primary order")
	}
	nums := collection.Slice[int]{2, 1}
	nums.SortBy(cmp.Compare[int], func(int, int) int {
		t.Fatal("compared untied keys")
		return 0
	})
	if !slices.Equal(nums, []int{1, 2}) {
		t.Fatal(nums)
	}
	var empty collection.Slice[int]
	if empty.SortBy(cmp.Compare[int]) != nil {
		t.Fatal("nil slice changed")
	}
}

// TestOrderedFloat distinguishes Go comparisons from the total ordering used by sorting.
func TestOrderedFloat(t *testing.T) {
	key := collection.OrderedBy(func(n float64) float64 { return n })
	nan := math.NaN()
	values := collection.Slice[float64]{1, nan, -1}
	if key.Gte(0)(nan) || key.Lte(0)(nan) {
		t.Fatal("NaN matched a range")
	}
	if !math.IsNaN(values.SortBy(key.Asc())[0]) || !math.IsNaN(values.SortBy(key.Desc())[2]) {
		t.Fatal("unexpected NaN order")
	}
}

// TestKeyByAndOnly checks map ownership, duplicate keys, missing keys and present zero values.
func TestKeyByAndOnly(t *testing.T) {
	values := collection.Slice[string]{"one", "two", ""}
	index := values.KeyBy(func(s string) int { return len(s) })
	var native map[int]string = index
	if len(native) != 2 || native[3] != "two" {
		t.Fatal(index)
	}
	got := index.Only(3, 99, 0, 3)
	if !slices.Equal(got, []string{"two", "", "two"}) {
		t.Fatal(got)
	}
	got[0] = "changed"
	if index[3] != "two" {
		t.Fatal("Only aliases map values")
	}
	native[3] = "updated"
	if values[1] != "two" {
		t.Fatal("KeyBy changed the source")
	}
	if empty := index.Only(); empty == nil || len(empty) != 0 {
		t.Fatalf("empty result = %#v", empty)
	}
	var missing collection.Map[int, string]
	if len(missing.Only(1)) != 0 {
		t.Fatal("nil map should have no matches")
	}
}

// TestLookup reads a named map at call time, including keys added after construction.
func TestLookup(t *testing.T) {
	type directory map[int]string
	names := directory{1: "Ada"}
	lookup := collection.Lookup(names)
	delete(names, 1)
	names[2] = "Lin"
	if got := collection.New([]int{1, 2}).FilterMap(lookup); !slices.Equal(got, []string{"Lin"}) {
		t.Fatal(got)
	}
}
