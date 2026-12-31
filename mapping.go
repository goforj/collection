package collection

import "fmt"

// TryMap applies fn in order and returns a new slice of results.
// It stops at the first error and returns a nil slice. The error wraps
// the callback error with the zero-based index of the failing element.
// @group Transformation
// @behavior immutable
// @chainable false
// @terminal true
//
// Example: parse comma-separated IDs
//
//	fields := collection.New(strings.Split("42, 7, 19", ","))
//	ids, err := fields.Map(strings.TrimSpace).TryMap(strconv.Atoi)
//	if err != nil {
//		fmt.Println(err)
//		return
//	}
//	fmt.Println(ids)
//	// [42 7 19]
func (c Slice[T]) TryMap[R any](fn func(T) (R, error)) (Slice[R], error) {
	out := make(Slice[R], len(c))
	for i, item := range c {
		value, err := fn(item)
		if err != nil {
			return nil, fmt.Errorf("collection.TryMap: index %d: %w", i, err)
		}
		out[i] = value
	}
	return out, nil
}

// FilterMap calls fn once per element and collects the values returned
// with true in input order. A zero value is kept when fn returns true.
// @group Transformation
// @behavior immutable
// @chainable true
// @terminal false
//
// Example: look up known users
//
//	names := map[int]string{1: "Ada", 2: "Lin"}
//	users := collection.New([]int{2, 9, 1}).FilterMap(func(id int) (string, bool) {
//		name, ok := names[id]
//		return name, ok
//	})
//	fmt.Println(users)
//	// [Lin Ada]
func (c Slice[T]) FilterMap[R any](fn func(T) (R, bool)) Slice[R] {
	out := make(Slice[R], 0, len(c))
	for _, item := range c {
		if value, ok := fn(item); ok {
			out = append(out, value)
		}
	}
	return out
}

// FlatMap calls fn once per element and copies the returned slices into
// a new slice in input order. Nil and empty slices contribute no elements.
// @group Transformation
// @behavior immutable
// @chainable true
// @terminal false
//
// Example: split lines into words
//
//	lines := collection.New([]string{"Blue sky", "", "Red sun"})
//	words := lines.FlatMap(strings.Fields).Map(strings.ToLower)
//	fmt.Println(words)
//	// [blue sky red sun]
func (c Slice[T]) FlatMap[R any, S ~[]R](fn func(T) S) Slice[R] {
	out := make(Slice[R], 0)
	for _, item := range c {
		out = append(out, fn(item)...)
	}
	return out
}
