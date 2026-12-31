package collection

import "cmp"

// OrderedField selects a number or string. It remains callable like Field,
// and its comparisons return predicates that can be combined.
type OrderedField[T any, V cmp.Ordered] func(T) V

// OrderedBy builds a selector for a string or numeric value. Use By for
// other comparable values such as booleans or structs.
// @group Ordered selectors
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: choose a salary range
//
//	type User struct{ Salary int }
//	users := collection.New([]User{{80000}, {100000}, {125000}, {150000}})
//	salary := collection.OrderedBy(func(u User) int { return u.Salary })
//	inRange := salary.Gte(100000).And(salary.Lt(150000))
//	fmt.Println(users.Filter(inRange).Map(salary))
//	// [100000 125000]
func OrderedBy[T any, V cmp.Ordered](selectValue func(T) V) OrderedField[T, V] {
	return selectValue
}

// Is matches the specified value.
// @group Ordered selectors
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: filter by word length
//
//	words := collection.New([]string{"a", "go", "map"})
//	length := collection.OrderedBy(func(s string) int { return len(s) })
//	fmt.Println(words.Filter(length.Is(2)))
//	// [go]
func (f OrderedField[T, V]) Is(value V) Predicate[T] {
	return Field[T, V](f).Is(value)
}

// IsNot excludes the specified value.
// @group Ordered selectors
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: filter by word length
//
//	words := collection.New([]string{"a", "go", "map"})
//	length := collection.OrderedBy(func(s string) int { return len(s) })
//	fmt.Println(words.Filter(length.IsNot(2)))
//	// [a map]
func (f OrderedField[T, V]) IsNot(value V) Predicate[T] {
	return Field[T, V](f).IsNot(value)
}

// In matches any value in a shallow copy of the supplied list.
// @group Ordered selectors
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: filter by word length
//
//	words := collection.New([]string{"a", "go", "map"})
//	length := collection.OrderedBy(func(s string) int { return len(s) })
//	fmt.Println(words.Filter(length.In(1, 3)))
//	// [a map]
func (f OrderedField[T, V]) In(values ...V) Predicate[T] {
	return Field[T, V](f).In(values...)
}

// NotIn excludes values in a shallow copy of the supplied list.
// @group Ordered selectors
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: filter by word length
//
//	words := collection.New([]string{"a", "go", "map"})
//	length := collection.OrderedBy(func(s string) int { return len(s) })
//	fmt.Println(words.Filter(length.NotIn(1, 3)))
//	// [go]
func (f OrderedField[T, V]) NotIn(values ...V) Predicate[T] {
	return Field[T, V](f).NotIn(values...)
}

// Where tests the selected value with match.
// @group Ordered selectors
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: filter by word length
//
//	words := collection.New([]string{"a", "go", "map"})
//	length := collection.OrderedBy(func(s string) int { return len(s) })
//	fmt.Println(words.Filter(length.Where(func(n int) bool { return n%2 == 0 })))
//	// [go]
func (f OrderedField[T, V]) Where(match func(V) bool) Predicate[T] {
	return Field[T, V](f).Where(match)
}

// Gt matches values greater than the threshold.
// @group Ordered selectors
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: filter by word length
//
//	words := collection.New([]string{"a", "go", "map"})
//	length := collection.OrderedBy(func(s string) int { return len(s) })
//	fmt.Println(words.Filter(length.Gt(2)))
//	// [map]
func (f OrderedField[T, V]) Gt(value V) Predicate[T] {
	return func(item T) bool { return f(item) > value }
}

// Gte matches values greater than or equal to the threshold.
// @group Ordered selectors
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: filter by word length
//
//	words := collection.New([]string{"a", "go", "map"})
//	length := collection.OrderedBy(func(s string) int { return len(s) })
//	fmt.Println(words.Filter(length.Gte(2)))
//	// [go map]
func (f OrderedField[T, V]) Gte(value V) Predicate[T] {
	return func(item T) bool { return f(item) >= value }
}

// Lt matches values less than the threshold.
// @group Ordered selectors
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: filter by word length
//
//	words := collection.New([]string{"a", "go", "map"})
//	length := collection.OrderedBy(func(s string) int { return len(s) })
//	fmt.Println(words.Filter(length.Lt(2)))
//	// [a]
func (f OrderedField[T, V]) Lt(value V) Predicate[T] {
	return func(item T) bool { return f(item) < value }
}

// Lte matches values less than or equal to the threshold.
// @group Ordered selectors
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: filter by word length
//
//	words := collection.New([]string{"a", "go", "map"})
//	length := collection.OrderedBy(func(s string) int { return len(s) })
//	fmt.Println(words.Filter(length.Lte(2)))
//	// [a go]
func (f OrderedField[T, V]) Lte(value V) Predicate[T] {
	return func(item T) bool { return f(item) <= value }
}

// Asc returns an ascending comparator for SortBy or slices.SortFunc.
// It uses cmp.Compare, which orders NaN before other numbers in ascending order.
// @group Ordered selectors
// @behavior readonly
// @chainable false
// @terminal false
//
// Example: sort by word length
//
//	words := collection.New([]string{"go", "a", "map"})
//	length := collection.OrderedBy(func(s string) int { return len(s) })
//	fmt.Println(words.SortBy(length.Asc()))
//	// [a go map]
func (f OrderedField[T, V]) Asc() func(T, T) int {
	return func(a, b T) int { return cmp.Compare(f(a), f(b)) }
}

// Desc returns a descending comparator for SortBy or slices.SortFunc.
// It uses cmp.Compare, which orders NaN before other numbers in ascending order.
// @group Ordered selectors
// @behavior readonly
// @chainable false
// @terminal false
//
// Example: sort by word length
//
//	words := collection.New([]string{"go", "a", "map"})
//	length := collection.OrderedBy(func(s string) int { return len(s) })
//	fmt.Println(words.SortBy(length.Desc()))
//	// [map go a]
func (f OrderedField[T, V]) Desc() func(T, T) int {
	return func(a, b T) int { return cmp.Compare(f(b), f(a)) }
}
