package collection

// Predicate is a callable condition. Methods combine conditions from left to
// right, so a.Or(b).And(c) means (a || b) && c.
type Predicate[T any] func(T) bool

// Where starts a predicate chain from a function or method expression.
// @group Predicates
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: reuse a condition outside a collection
//
//	positive := collection.Where(func(n int) bool { return n > 0 })
//	fmt.Println(positive(3))
//	// true
func Where[T any](match func(T) bool) Predicate[T] {
	return match
}

// And tests next only when the current predicate matches.
// @group Predicates
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: keep positive even numbers
//
//	positive := collection.Where(func(n int) bool { return n > 0 })
//	even := func(n int) bool { return n%2 == 0 }
//	fmt.Println(collection.New([]int{-2, 1, 2, 4}).Filter(positive.And(even)))
//	// [2 4]
func (p Predicate[T]) And(next func(T) bool) Predicate[T] {
	return func(item T) bool { return p(item) && next(item) }
}

// Or tests next only when the current predicate does not match.
// @group Predicates
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: accept either prefix
//
//	local := collection.Where(func(s string) bool { return strings.HasPrefix(s, "local/") })
//	cache := func(s string) bool { return strings.HasPrefix(s, "cache/") }
//	fmt.Println(collection.New([]string{"local/a", "tmp/b", "cache/c"}).Filter(local.Or(cache)))
//	// [local/a cache/c]
func (p Predicate[T]) Or(next func(T) bool) Predicate[T] {
	return func(item T) bool { return p(item) || next(item) }
}

// Not negates the entire predicate built so far.
// @group Predicates
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: remove blank lines
//
//	blank := collection.Where(func(s string) bool { return strings.TrimSpace(s) == "" })
//	fmt.Println(collection.New([]string{"a", " ", "b"}).Filter(blank.Not()))
//	// [a b]
func (p Predicate[T]) Not() Predicate[T] {
	return func(item T) bool { return !p(item) }
}
