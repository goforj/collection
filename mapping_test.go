package collection

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestTryMap checks that an ordinary parser infers a chainable result type.
func TestTryMap(t *testing.T) {
	ids, err := New([]string{"42", "0", "7"}).TryMap(strconv.Atoi)
	if err != nil || !slices.Equal(ids, []int{42, 0, 7}) {
		t.Fatalf("TryMap = %v, %v", ids, err)
	}
	if got := ids.Map(strconv.Itoa); !slices.Equal(got, []string{"42", "0", "7"}) {
		t.Fatalf("round trip = %v", got)
	}
}

// TestTryMapError verifies that a failed conversion stops the pipeline and preserves its cause.
func TestTryMapError(t *testing.T) {
	for i := 0; i < 3; i++ {
		fields := New([]string{"1", "2", "3"})
		fields[i] = "bad"
		calls := 0
		got, err := fields.TryMap(func(s string) (int, error) {
			calls++
			return strconv.Atoi(s)
		})
		if got != nil || calls != i+1 {
			t.Fatalf("failure at %d returned %v after %d calls", i, got, calls)
		}
		var cause *strconv.NumError
		if !errors.Is(err, strconv.ErrSyntax) || !errors.As(err, &cause) || cause.Num != "bad" {
			t.Fatalf("lost parsing error: %v", err)
		}
		if !strings.Contains(err.Error(), "index "+strconv.Itoa(i)+":") {
			t.Fatalf("wrong index in %v", err)
		}
	}
}

// TestFilterMap distinguishes a successful zero-value lookup from a missing key.
func TestFilterMap(t *testing.T) {
	values := map[string]int{"zero": 0, "five": 5}
	keys := New([]string{"five", "missing", "zero", "five"})
	var seen []string
	got := keys.FilterMap(func(key string) (int, bool) {
		seen = append(seen, key)
		n, ok := values[key]
		return n, ok
	})
	if !slices.Equal(seen, keys) || !slices.Equal(got, []int{5, 0, 5}) {
		t.Fatalf("visited %v, got %v", seen, got)
	}
}

// TestFlatMap checks type inference for standard functions and named slices.
func TestFlatMap(t *testing.T) {
	words := New([]string{"A B", "", "C"}).FlatMap(strings.Fields).Map(strings.ToLower)
	if !slices.Equal(words, []string{"a", "b", "c"}) {
		t.Fatalf("words = %v", words)
	}
	parts := []Slice[int]{{1, 2}, nil, {}, {3}}
	var seen []int
	got := New([]int{0, 1, 2, 3}).FlatMap(func(i int) Slice[int] {
		seen = append(seen, i)
		return parts[i]
	})
	if !slices.Equal(seen, []int{0, 1, 2, 3}) || !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("visited %v, got %v", seen, got)
	}
	got[0] = 9
	if parts[0][0] != 1 {
		t.Fatal("FlatMap overwrote callback storage")
	}
}

// TestMappingOwnership protects borrowed inputs from writes through the result.
func TestMappingOwnership(t *testing.T) {
	input := New([]int{1, 2})
	mapped, err := input.TryMap(func(v int) (int, error) { return v, nil })
	if err != nil {
		t.Fatal(err)
	}
	filtered := input.FilterMap(func(v int) (int, bool) { return v, true })
	mapped[0], filtered[1] = 3, 4
	if !slices.Equal(input, []int{1, 2}) {
		t.Fatalf("input changed to %v", input)
	}
}

// TestMappingEmpty matches Map's non-nil empty result convention.
func TestMappingEmpty(t *testing.T) {
	for _, input := range []Slice[string]{nil, {}} {
		mapped, err := input.TryMap(strconv.Atoi)
		filtered := input.FilterMap(func(string) (int, bool) { panic("unexpected callback") })
		flat := input.FlatMap(strings.Fields)
		if err != nil || mapped == nil || filtered == nil || flat == nil || len(mapped)+len(filtered)+len(flat) != 0 {
			t.Fatalf("empty input returned %#v, %#v, %#v, %v", mapped, filtered, flat, err)
		}
	}
}
