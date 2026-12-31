package collection

// Map is a named Go map. Indexing, assignment, delete and range work as usual.
type Map[K comparable, V any] map[K]V

// KeyBy builds a new map keyed by the selected value. When a key repeats,
// the last element wins. Values are copied shallowly.
// @group Maps
// @behavior immutable
// @chainable true
// @terminal false
//
// Example: index users by ID
//
//	type User struct {
//		ID   int
//		Name string
//	}
//	users := collection.New([]User{{ID: 1, Name: "Ada"}, {ID: 2, Name: "Lin"}})
//	id := collection.By(func(u User) int { return u.ID })
//	byID := users.KeyBy(id)
//	fmt.Println(byID[2].Name)
//	// Lin
func (c Slice[T]) KeyBy[K comparable](key func(T) K) Map[K, T] {
	out := make(Map[K, T], len(c))
	for _, item := range c {
		out[key(item)] = item
	}
	return out
}

// Only returns a new slice of values in the requested key order. It skips
// missing keys, repeats duplicates and keeps present zero values.
// @group Maps
// @behavior immutable
// @chainable true
// @terminal false
//
// Example: choose names in request order
//
//	names := collection.Map[int, string]{1: "Ada", 2: "Lin"}
//	fmt.Println(names.Only(2, 9, 1, 2))
//	// [Lin Ada Lin]
func (m Map[K, V]) Only(keys ...K) Slice[V] {
	return Slice[K](keys).FilterMap(Lookup(m))
}

// Lookup adapts a Go map for FilterMap. It reads the map on each call,
// so changes to entries are visible to the returned function.
// @group Maps
// @behavior readonly
// @chainable false
// @terminal false
//
// Example: resolve known IDs
//
//	names := map[int]string{1: "Ada", 2: "Lin"}
//	ids := collection.New([]int{2, 9, 1})
//	fmt.Println(ids.FilterMap(collection.Lookup(names)))
//	// [Lin Ada]
func Lookup[K comparable, V any](m map[K]V) func(K) (V, bool) {
	return func(k K) (V, bool) {
		value, ok := m[k]
		return value, ok
	}
}
