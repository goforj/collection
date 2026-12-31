package collection

import "slices"

// Field selects a comparable value from an element. Call it directly, pass it
// to methods such as Map and GroupBy, or build a predicate with its methods.
// Comparisons use Go's == operator.
type Field[T any, V comparable] func(T) V

// By turns a function or method expression into a reusable field selector.
// Go infers the element and value types from the function.
// @group Field selectors
// @behavior readonly
// @chainable true
// @terminal false
//
// Example: reuse a selector for filtering and grouping
//
//	type User struct {
//		Name string
//		Team string
//	}
//	users := collection.New([]User{
//		{Name: "Ada", Team: "Ops"},
//		{Name: "Lin", Team: "Sales"},
//		{Name: "Sam", Team: "Ops"},
//	})
//	team := collection.By(func(u User) string { return u.Team })
//	fmt.Println(users.Map(team))
//	// [Ops Sales Ops]
//	fmt.Println(users.CountBy(team)["Ops"])
//	// 2
//	fmt.Println(users.Filter(team.Is("Ops")))
//	// [{Ada Ops} {Sam Ops}]
func By[T any, V comparable](selectValue func(T) V) Field[T, V] {
	return selectValue
}

// Is matches elements whose selected value equals want.
// @group Field selectors
// @behavior readonly
// @chainable false
// @terminal false
//
// Example: find an order by ID
//
//	type Order struct{ ID int }
//	orders := collection.New([]Order{{ID: 42}, {ID: 7}})
//	id := collection.By(func(o Order) int { return o.ID })
//	fmt.Println(orders.FirstWhere(id.Is(7)))
//	// {7} true
func (f Field[T, V]) Is(want V) func(T) bool {
	return func(item T) bool { return f(item) == want }
}

// IsNot matches elements whose selected value differs from value.
// @group Field selectors
// @behavior readonly
// @chainable false
// @terminal false
//
// Example: skip draft articles
//
//	type Article struct{ Status string }
//	articles := collection.New([]Article{{Status: "draft"}, {Status: "published"}})
//	status := collection.By(func(a Article) string { return a.Status })
//	fmt.Println(articles.Filter(status.IsNot("draft")))
//	// [{published}]
func (f Field[T, V]) IsNot(value V) func(T) bool {
	return func(item T) bool { return f(item) != value }
}

// In matches elements whose selected value equals any of the supplied values.
// It makes a shallow copy of the list and scans it for each element.
// With no values, In matches nothing.
// @group Field selectors
// @behavior readonly
// @chainable false
// @terminal false
//
// Example: match tags regardless of case
//
//	tags := collection.New([]string{"Go", "Web", "CLI"})
//	lower := collection.By(strings.ToLower)
//	fmt.Println(tags.Filter(lower.In("go", "cli")))
//	// [Go CLI]
func (f Field[T, V]) In(values ...V) func(T) bool {
	choices := slices.Clone(values)
	return func(item T) bool { return slices.Contains(choices, f(item)) }
}

// NotIn matches elements whose selected value is absent from the supplied values.
// Like In, it takes a shallow copy of the list. With no values, it matches everything.
// @group Field selectors
// @behavior readonly
// @chainable false
// @terminal false
//
// Example: omit archived and closed tickets
//
//	type Ticket struct{ Status string }
//	tickets := collection.New([]Ticket{{Status: "closed"}, {Status: "open"}})
//	status := collection.By(func(t Ticket) string { return t.Status })
//	fmt.Println(tickets.Filter(status.NotIn("archived", "closed")))
//	// [{open}]
func (f Field[T, V]) NotIn(values ...V) func(T) bool {
	in := f.In(values...)
	return func(item T) bool { return !in(item) }
}

// Where applies a predicate to the selected value once per element.
// @group Field selectors
// @behavior readonly
// @chainable false
// @terminal false
//
// Example: find users with a company email address
//
//	type User struct{ Email string }
//	users := collection.New([]User{{Email: "ada@example.org"}, {Email: "lin@example.com"}})
//	email := collection.By(func(u User) string { return u.Email })
//	company := email.Where(func(s string) bool { return strings.HasSuffix(s, "@example.org") })
//	fmt.Println(users.Filter(company).Map(email))
//	// [ada@example.org]
func (f Field[T, V]) Where(match func(V) bool) func(T) bool {
	return func(item T) bool { return match(f(item)) }
}
