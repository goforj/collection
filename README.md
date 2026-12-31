<p align="center">
  <img src="https://raw.githubusercontent.com/goforj/collection/main/docs/assets/logo.png" width="300" alt="goforj/collection logo">
</p>

<p align="center">
  Filter, transform and group Go slices with your own types and methods.
</p>

<p align="center">
    <a href="https://pkg.go.dev/goforj.dev/collection/v4"><img src="https://pkg.go.dev/badge/goforj.dev/collection/v4.svg" alt="Go Reference"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License: MIT"></a>
    <a href="https://github.com/goforj/collection/actions"><img src="https://github.com/goforj/collection/actions/workflows/test.yml/badge.svg" alt="Go Test"></a>
    <a href="https://golang.org"><img src="https://img.shields.io/badge/go-1.27+-blue?logo=go" alt="Go version"></a>
    <!-- goforj:release-badges:start -->
<img src="https://img.shields.io/github/v/tag/goforj/collection?label=version&sort=semver" alt="Latest tag">
  <a href="https://github.com/goforj/collection/releases"><img src="https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgoforj%2Fcollection%2Frelease-badges%2Frelease.json&amp;query=%24.count&amp;label=releases&amp;color=blue" alt="Published GitHub release count"></a>
<!-- goforj:release-badges:end -->
    <a href="https://codecov.io/gh/goforj/collection" ><img src="https://codecov.io/github/goforj/collection/graph/badge.svg?token=3KFTK96U8C"/></a>
<!-- test-count:embed:start -->
    <img src="https://img.shields.io/badge/tests-321-brightgreen" alt="Tests">
<!-- test-count:embed:end -->

</p>

<!-- goforj:navigation:start -->
<p align="center">
  <a href="#features">Features</a> ·
  <a href="#runnable-examples">Examples</a> ·
  <a href="#performance-benchmarks">Performance</a> ·
  <a href="#api-index">API</a>
</p>
<!-- goforj:navigation:end -->

## Quick start

List the engineers by salary, highest first. The [employee list](#start-with-your-own-types) and [selectors for Team, Salary and Name](#define-selectors-once) are defined below.

```go
engineers := users.
	Filter(Team.Is("Engineering")).
	SortBy(Salary.Desc()).
	Map(Name)
fmt.Println(engineers)
// [Charlie Alice]
```

The result is a `collection.Slice[string]`. You can index it, range over it or pass it to a function that takes `[]string`.

### Installation

Use Go 1.27 or newer. See [Migrating to v4](./MIGRATING_TO_V4.md) if you're upgrading.

```sh
go get goforj.dev/collection/v4
```

### Start with your own types

The [complete example](./examples/domain/main.go) imports `goforj.dev/collection/v4` along with `fmt`, `slices`, `strconv` and `strings`. Run it from the repository root with `go run ./examples/domain/main.go`.

```go
// User is an employee in the directory.
type User struct {
	ID     int
	Name   string
	Team   string
	Salary int
	Active bool
}

// Users gives the slice a domain name while retaining Collection methods.
type Users = collection.Slice[User]

// IsActive reports whether the employee has an active account.
func (u User) IsActive() bool { return u.Active }
```

We'll use these four employees throughout. If you already have a `[]User`, convert it with `Users(existing)` to share its backing array.

```go
users := Users{
	{ID: 1, Name: "Alice", Team: "Engineering", Salary: 120000, Active: true},
	{ID: 2, Name: "Bob", Team: "Sales", Salary: 85000, Active: true},
	{ID: 3, Name: "Charlie", Team: "Engineering", Salary: 140000, Active: false},
	{ID: 4, Name: "Diana", Team: "Operations", Salary: 110000, Active: true},
}
```

### Define selectors once

Use `By` for comparable values, including booleans and struct keys. Use `OrderedBy` for strings and numbers when you want comparisons, sorting or chainable conditions. Both return functions you can pass directly to `Map`.

```go
ID := collection.By(func(u User) int { return u.ID })
Name := collection.OrderedBy(func(u User) string { return u.Name })
Team := collection.OrderedBy(func(u User) string { return u.Team })
Salary := collection.OrderedBy(func(u User) int { return u.Salary })
```

A method like `User.IsActive` works as a filter too. Go infers the type of each result.

```go
fmt.Println(len(users), users[0].Name)
// 4 Alice
fmt.Println(users.Filter(User.IsActive).Map(Name))
// [Alice Bob Diana]
fmt.Println(users.Filter(Salary.Gte(100_000)).Map(Name))
// [Alice Charlie Diana]
```

### Reuse a rule

Only active employees in Engineering or Operations are eligible. Define the rule once to list matches, find everyone else or check the whole directory.

```go
eligible := Team.In("Engineering", "Operations").And(User.IsActive)
fmt.Println(users.Filter(eligible).Map(Name))
// [Alice Diana]
fmt.Println(users.Filter(eligible.Not()).Map(Name))
// [Bob Charlie]
fmt.Println(users.Any(eligible), users.All(eligible))
// true false
```

The same predicate works on one employee and with the standard library.

```go
fmt.Println(eligible(users[0]))
// true
fmt.Println(slices.IndexFunc(users, eligible))
// 0
```

Use `Or` when either condition is enough. Here, Bob qualifies by team and Charlie by salary.

```go
reviewers := Team.Is("Sales").Or(Salary.Gte(130_000))
fmt.Println(users.Filter(reviewers).Map(Name))
// [Bob Charlie]
```

`And` and `Or` short-circuit. Calls group from left to right, so `a.Or(b).And(c)` means `(a || b) && c`. To start a chain from a plain function or a `By` condition, wrap it with `collection.Where`, as in `collection.Where(User.IsActive).And(Team.Is("Sales"))`.

### Sort by one or more fields

`SortBy` sorts in place. Use `Clone` to keep the original order. The first comparison wins unless there's a tie, then the next one decides. If all comparisons tie, employees keep their relative order.

```go
fmt.Println(users.Clone().SortBy(Salary.Desc()).Map(Name))
// [Charlie Alice Diana Bob]
fmt.Println(users.Clone().SortBy(Team.Asc(), Salary.Asc()).Map(Name))
// [Alice Charlie Diana Bob]
fmt.Println(users.Map(Name))
// [Alice Bob Charlie Diana]
```

The opening example sorts the independent slice returned by `Filter`, so it needs no clone.

### Summarize the directory

Reuse the same selectors to count employees by team and calculate total and average salaries.

```go
fmt.Println(users.CountBy(Team))
// map[Engineering:2 Operations:1 Sales:1]
fmt.Println(collection.Sum(users.Map(Salary)))
// 455000
fmt.Println(collection.Avg(users.Map(Salary)))
// 113750
```

### Look up employees in request order

`KeyBy` builds a Go map. If two employees share a key, the last one wins. `Only` skips missing IDs and preserves repeated requests. For an existing Go map, use `Lookup` with `FilterMap`.

```go
byID := users.KeyBy(ID)
fmt.Println(byID[2].Name)
// Bob
fmt.Println(byID.Only(4, 99, 1, 4).Map(Name))
// [Diana Alice Diana]
names := map[int]string{1: "Alice", 2: "Bob"}
fmt.Println(collection.New([]int{2, 99, 1}).FilterMap(collection.Lookup(names)))
// [Bob Alice]
```

### Build a roster from text

Split each line into fields, flatten the results and parse every ID. Check the error before using the IDs.

```go
lines := collection.New([]string{"4 2", "3 1 99"})
ids, err := lines.FlatMap(strings.Fields).TryMap(strconv.Atoi)
fmt.Println(ids, err)
// [4 2 3 1 99] <nil>
if err != nil {
	return
}
```

Resolve the IDs, apply the eligibility rule and sort the roster by team and then by descending salary.

```go
roster := byID.Only(ids...).
	Filter(eligible).
	SortBy(Team.Asc(), Salary.Desc())
fmt.Println(roster.Map(Name))
// [Alice Diana]
```

If parsing fails, `TryMap` returns a nil slice and the first error with its zero-based input index.

```go
invalid, err := collection.New([]string{"42", "oops", "99"}).TryMap(strconv.Atoi)
fmt.Println(invalid == nil)
// true
fmt.Println(err)
// collection.TryMap: index 1: strconv.Atoi: parsing "oops": invalid syntax
```

Choose a mapping method by the result your callback returns.

| Method | Callback | Result |
| --- | --- | --- |
| [Map](#map) | `func(T) R` | One value per input |
| [TryMap](#trymap) | `func(T) (R, error)` | All values or the first error with its zero-based index |
| [FilterMap](#filtermap) | `func(T) (R, bool)` | Only values paired with `true` |
| [FlatMap](#flatmap) | `func(T) []R` | All returned slices joined in order |

For example, `fields.TryMap(strconv.Atoi)` returns a `Slice[int]` and an error. Check the error before continuing the chain. `FlatMap` also accepts callbacks that return named slices such as `Slice[R]`.

## Features

- **Native slices** support indexing, `len`, `range`, `slices` and `encoding/json`. Use `collection.New(items)` to borrow an existing slice or assign it directly to a compatible alias such as `Users`.
- **Typed selectors** work with fields and computed values. Go checks the selector and its arguments at compile time.
- **Generic methods** on Go 1.27+ let you change element types while chaining operations.
- **Explicit ownership** distinguishes slice views, independent results and in-place mutations. Use [Clone](#clone) to copy the backing array.
- **Debugging helpers** use `godump` for `Dump`, `Dd` and `DumpStr`.

### Performance Benchmarks

Equivalent operations are benchmarked against `lo`, with ownership and API differences labeled separately. Both the summary and [full results](./BENCHMARKS.md) use `collection.New`, which borrows its input.

<details>
<summary>Benchmark tables and methodology</summary>

`lo` is a major inspiration for this project.

Both libraries provide generic operations over ordinary slices. The main difference is API shape: `collection.Slice` adds receiver methods for eager fluent chains, while `lo` primarily uses free functions and provides mutable and iterator variants in separate packages. The tables label allocation, view, mutation, API, and different-work cases rather than treating them as equivalent.

The below tables are automatically generated from [`./docs/bench/main.go`](./docs/bench/main.go).

Matched v2/v4 regression benchmarks for mutating, copied, and pipeline workloads live in [`./docs/regression`](./docs/regression); its [`go.mod`](./docs/regression/go.mod) records the exact v2 baseline.

<!-- bench:embed:start -->

Full raw tables: see `BENCHMARKS.md`.

#### Read-only scalar ops

| Op | Speed vs lo | Memory | Allocs |
|---:|:-----------:|:------:|:------:|
| **All** | ≈ | ≈ | ≈ |
| **Any** | ≈ | ≈ | ≈ |
| **None** | ≈ | ≈ | ≈ |
| **First** | below floor | ≈ | ≈ |
| **Last** | below floor | ≈ | ≈ |
| **FirstWhere** | same loop | ≈ | ≈ |
| **IndexWhere** | ≈ | ≈ | ≈ |
| **slices.Contains** | ≈ | ≈ | ≈ |
| **Reduce (sum)** | ≈ | ≈ | ≈ |
| **Sum** | ≈ | ≈ | ≈ |
| **Min** | ≈ | ≈ | ≈ |
| **Max** | ≈ | ≈ | ≈ |
| **Each** | ≈ | ≈ | ≈ |

#### Transforming ops

| Op | Speed vs lo | Memory | Allocs |
|---:|:-----------:|:------:|:------:|
| **Chunk** | view trade-off | ownership trade-off | ownership trade-off |
| **Filter** | inconclusive | ≈ | ≈ |
| **Map** | inconclusive | ≈ | ≈ |
| **Take** | below floor | ≈ | ≈ |
| **Skip** | view trade-off | ownership trade-off | ownership trade-off |
| **SkipLast** | view trade-off | ownership trade-off | ownership trade-off |
| **Zip** | inconclusive | ≈ | ≈ |
| **ZipWith** | **1.9x faster** | ≈ | ≈ |
| **UniqueComparable** | ≈ | ≈ | ≈ |
| **UniqueBy** | ≈ | ≈ | ≈ |
| **Union** | inconclusive | ≈ | ≈ |
| **Intersect** | **1.6x faster** | -33.8KB | +10 |
| **Difference** | different work | API trade-off | API trade-off |
| **GroupBy** | ≈ | ≈ | ≈ |
| **CountBy** | ≈ | ≈ | ≈ |
| **CountByValue** | ≈ | ≈ | ≈ |
| **ToMap** | ≈ | ≈ | ≈ |

#### Pipelines

| Op | Speed vs lo | Memory | Allocs |
|---:|:-----------:|:------:|:------:|
| **Pipeline F→M→T→R** | 1.5x slower | ≈ | ≈ |

#### Mutating ops

| Op | Speed vs lo | Memory | Allocs |
|---:|:-----------:|:------:|:------:|
| **Retain** | ≈ | ≈ | ≈ |
| **Reverse** | ≈ | ≈ | ≈ |
| **Shuffle** | **3.7x faster** | ≈ | ≈ |
| **Transform** | ≈ | ≈ | ≈ |
<!-- bench:embed:end -->

#### How to read the benchmarks

- In **Speed/Timing**, **≈** means the median is inside ±10% (±15% in the condensed read-only scalar table)
- **below floor** means both timings are under 50 ns, so no relative conclusion is drawn
- **inconclusive** means the median is outside that band but paired samples did not consistently establish the difference
- **Nx faster/slower** is calculated from the measured, unrounded medians and appears only when all paired samples establish the same direction; exact values remain machine- and build-specific
- In **Memory/Allocs**, **≈** means both implementations produced the same measured result
- **same loop** means both implementations compile to the same machine loop, so binary-placement skew is not presented as a library difference
- Explicit memory deltas show allocation differences for equivalent work; ownership and API trade-offs are labeled separately
- Single-operation helpers are expected to be close when they perform equivalent work
- Multi-step pipelines show the cost of the selected ownership model

</details>

## Allocation and mutation

`New` borrows its input. Views such as `Take` and `Skip` share the backing array. `Clone` copies the elements shallowly. `Filter` and `Map` produce independent results. Operations run eagerly, and callbacks run in the calling goroutine.

`FromMap` starts in unspecified order. Sort the resulting pairs when order matters, or use `Only` if you already know which keys you want.

## Behavior semantics

Each exported function and method declares how it interacts with the collection:

- **readonly** - does not directly mutate the receiver's backing array; callbacks and debugging helpers can still have side effects
- **immutable** - returns a value without mutating the receiver; individual method docs state whether it allocates or returns a view
- **mutable** - may modify elements in the receiver's backing array
- **terminal** - ends the fluent pipeline and returns a non-collection result

## Runnable examples

Run the [employee directory](./examples/domain/main.go) or the [device-event pipeline](./examples/chaining/main.go) from the repository root.

```sh
go run ./examples/domain/main.go
go run ./examples/chaining/main.go
```

The API examples under [examples](./examples) come from GoDoc. Automated checks build and run them and compare the results with their output comments.

<!-- api:embed:start -->

# API Index

| Group | Functions and methods |
|------:|-----------------------|
| **Aggregation** | [Avg](#avg) · [CountBy](#countby) · [CountByValue](#countbyvalue) · [Max](#max) · [MaxBy](#maxby) · [Median](#median) · [Min](#min) · [MinBy](#minby) · [Mode](#mode) · [Reduce](#reduce) · [Sum](#sum) |
| **Construction** | [Clone](#clone) · [New](#new) |
| **Debugging** | [Dd](#dd) · [Dump](#dump) · [DumpStr](#dumpstr) · [Slice.Dump](#slice.dump) |
| **Field selectors** | [By](#by) · [Field.In](#field.in) · [Field.Is](#field.is) · [Field.IsNot](#field.isnot) · [Field.NotIn](#field.notin) · [Field.Where](#field.where) |
| **Grouping** | [GroupBy](#groupby) |
| **Maps** | [FromMap](#frommap) · [KeyBy](#keyby) · [Lookup](#lookup) · [Only](#only) · [ToMap](#tomap) |
| **Ordered selectors** | [Asc](#asc) · [Desc](#desc) · [Gt](#gt) · [Gte](#gte) · [Lt](#lt) · [Lte](#lte) · [OrderedBy](#orderedby) · [OrderedField.In](#orderedfield.in) · [OrderedField.Is](#orderedfield.is) · [OrderedField.IsNot](#orderedfield.isnot) · [OrderedField.NotIn](#orderedfield.notin) · [OrderedField.Where](#orderedfield.where) |
| **Ordering** | [After](#after) · [Reverse](#reverse) · [Shuffle](#shuffle) · [Sort](#sort) · [SortBy](#sortby) |
| **Predicates** | [And](#and) · [Not](#not) · [Or](#or) · [Where](#collection.where) |
| **Querying** | [All](#all) · [Any](#any) · [At](#at) · [First](#first) · [FirstWhere](#firstwhere) · [IndexWhere](#indexwhere) · [Last](#last) · [LastWhere](#lastwhere) · [None](#none) |
| **Set Operations** | [Difference](#difference) · [Intersect](#intersect) · [SymmetricDifference](#symmetricdifference) · [Union](#union) · [Unique](#unique) · [UniqueBy](#uniqueby) · [UniqueComparable](#uniquecomparable) |
| **Slicing** | [Chunk](#chunk) · [Filter](#filter) · [Partition](#partition) · [Retain](#retain) · [Skip](#skip) · [SkipLast](#skiplast) · [Take](#take) · [TakeLast](#takelast) · [TakeUntil](#takeuntil) · [Window](#window) |
| **Transformation** | [Concat](#concat) · [Each](#each) · [FilterMap](#filtermap) · [FlatMap](#flatmap) · [Map](#map) · [Multiply](#multiply) · [Prepend](#prepend) · [Tap](#tap) · [Times](#times) · [Transform](#transform) · [TryMap](#trymap) · [Zip](#zip) · [ZipWith](#zipwith) |


## Aggregation

### <a id="avg"></a>Avg - readonly - terminal

Avg returns the average of the numeric slice values as a float64.
If the slice is empty, Avg returns 0.

_Example: integers_

```go
collection.Dump(collection.Avg([]int{2, 4, 6}))
// 4.000000 #float64
```

_Example: float_

```go
collection.Dump(collection.Avg([]float64{1.5, 2.5, 3.0}))
// 2.333333 #float64
```

### <a id="countby"></a>CountBy - readonly - terminal

CountBy returns occurrence counts keyed by the extracted value.

```go
numbers := collection.New([]int{1, 2, 3, 5})
counts := numbers.CountBy(func(number int) string {
	if number%2 == 0 {
		return "even"
	}
	return "odd"
})
collection.Dump(counts)
// #map[string]int {
//   even => 1 #int
//   odd => 3 #int
// }
```

### <a id="countbyvalue"></a>CountByValue - readonly - terminal

CountByValue returns the number of occurrences of each distinct item in c.

T must be comparable.

```go
collection.Dump(collection.CountByValue([]string{"go", "forj", "go"}))
// #map[string]int {
//   forj => 1 #int
//   go => 2 #int
// }
```

### <a id="max"></a>Max - readonly - terminal

Max returns the largest item in a numeric slice.
The second return value is false if the slice is empty.

_Example: integers_

```go
values := []int{3, 1, 2}

max1, ok1 := collection.Max(values)
collection.Dump(max1, ok1)
// 3 #int
// true #bool
```

_Example: floats_

```go
values2 := []float64{1.5, 9.2, 4.4}

max2, ok2 := collection.Max(values2)
collection.Dump(max2, ok2)
// 9.200000 #float64
// true #bool
```

_Example: empty numeric slice_

```go
empty := []int{}

max3, ok3 := collection.Max(empty)
collection.Dump(max3, ok3)
// 0 #int
// false #bool
```

### <a id="maxby"></a>MaxBy - readonly - terminal

MaxBy returns the item whose extracted key is the largest.

```go
words := collection.New([]string{"pear", "fig", "banana"})
longest, ok := words.MaxBy(func(word string) int {
	return len(word)
})
collection.Dump(longest, ok)
// "banana" #string
// true #bool
```

### <a id="median"></a>Median - readonly - terminal

Median returns the statistical median of a numeric slice as float64.
It returns (0, false) if the slice is empty.
Median copies the input before sorting, so it allocates O(n) storage and does
not mutate the input slice.

- Odd count: middle value.
- Even count: average of the two middle values.

_Example: integers - odd number of items_

```go
values := []int{3, 1, 2}

median1, ok1 := collection.Median(values)
collection.Dump(median1, ok1)
// 2.000000 #float64
// true #bool
```

_Example: integers - even number of items_

```go
values2 := []int{10, 2, 4, 6}

median2, ok2 := collection.Median(values2)
collection.Dump(median2, ok2)
// 5.000000 #float64
// true #bool
```

_Example: floats_

```go
values3 := []float64{1.1, 9.9, 3.3}

median3, ok3 := collection.Median(values3)
collection.Dump(median3, ok3)
// 3.300000 #float64
// true #bool
```

_Example: integers - empty numeric slice_

```go
empty := []int{}

median4, ok4 := collection.Median(empty)
collection.Dump(median4, ok4)
// 0.000000 #float64
// false #bool
```

### <a id="min"></a>Min - readonly - terminal

Min returns the smallest item in a numeric slice.
The second return value is false if the slice is empty.

_Example: integers_

```go
values := []int{3, 1, 2}
min, ok := collection.Min(values)
collection.Dump(min, ok)
// 1 #int
// true #bool
```

_Example: floats_

```go
values2 := []float64{2.5, 9.1, 1.2}
min2, ok2 := collection.Min(values2)
collection.Dump(min2, ok2)
// 1.200000 #float64
// true #bool
```

_Example: integers - empty collection_

```go
empty := []int{}
min3, ok3 := collection.Min(empty)
collection.Dump(min3, ok3)
// 0 #int
// false #bool
```

### <a id="minby"></a>MinBy - readonly - terminal

MinBy returns the item whose extracted key is the smallest.

```go
words := collection.New([]string{"pear", "fig", "banana"})
shortest, ok := words.MinBy(func(word string) int {
	return len(word)
})
collection.Dump(shortest, ok)
// "fig" #string
// true #bool
```

### <a id="mode"></a>Mode - readonly - terminal

Mode returns the most frequent numeric value or values in a slice.
If multiple values tie for highest frequency, all are returned
in first-seen order.

_Example: integers - single mode_

```go
collection.Dump(collection.Mode([]int{1, 2, 2, 3}))
// #[]int [
//   0 => 2 #int
// ]
```

_Example: integers - tie for mode_

```go
collection.Dump(collection.Mode([]int{1, 2, 1, 2}))
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
// ]
```

_Example: floats_

```go
collection.Dump(collection.Mode([]float64{1.1, 2.2, 1.1, 3.3}))
// #[]float64 [
//   0 => 1.100000 #float64
// ]
```

_Example: integers - empty collection_

```go
collection.Dump(collection.Mode([]int{}))
// []int(nil)
```

### <a id="reduce"></a>Reduce - readonly - terminal

Reduce collapses the collection into a single accumulated value.
The accumulator may have a different type R from the collection's elements.

This is useful for computing sums, concatenations, aggregates,
or any fold-style reduction.

_Example: integers - sum_

```go
sum := collection.New([]int{1, 2, 3}).Reduce(0, func(acc, n int) int {
	return acc + n
})
collection.Dump(sum)
// 6 #int
```

_Example: strings_

```go
joined := collection.New([]string{"a", "b", "c"}).Reduce("", func(acc, s string) string {
	return acc + s
})
collection.Dump(joined)
// "abc" #string
```

_Example: structs_

```go
type Stats struct {
	Count int
	Sum   int
}

stats := collection.New([]Stats{
	{Count: 1, Sum: 10},
	{Count: 1, Sum: 20},
	{Count: 1, Sum: 30},
})

total := stats.Reduce(Stats{}, func(acc, s Stats) Stats {
	acc.Count += s.Count
	acc.Sum += s.Sum
	return acc
})

collection.Dump(total)
// #main.Stats {
//   +Count => 3 #int
//   +Sum   => 60 #int
// }
```

### <a id="sum"></a>Sum - readonly - terminal

Sum returns the sum of all items in a numeric slice.
If the slice is empty, Sum returns the zero value of T.

_Example: integers_

```go
collection.Dump(collection.Sum([]int{1, 2, 3}))
// 6 #int
```

_Example: floats_

```go
collection.Dump(collection.Sum([]float64{1.5, 2.5}))
// 4.000000 #float64
```

_Example: integers - empty collection_

```go
collection.Dump(collection.Sum([]int{}))
// 0 #int
```

## Construction

### <a id="clone"></a>Clone - immutable - chainable

Clone returns a copy of the collection.

The returned collection has its own backing slice, so element assignments and
slice operations on the clone do not affect the original collection. Clone is
shallow: pointers, maps, slices, and other references stored in elements remain
shared.

Clone is intended to be used when branching a pipeline while preserving
the original collection.

_Example: basic cloning_

```go
c := collection.New([]int{1, 2, 3})
clone := c.Clone()

clone.Transform(func(value int) int { return value * 10 })

collection.Dump(c)
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 3 #int
// ]

collection.Dump(clone)
// #[]int [
//   0 => 10 #int
//   1 => 20 #int
//   2 => 30 #int
// ]
```

_Example: branching pipelines_

```go
base := collection.New([]int{1, 2, 3, 4, 5})

evens := base.Clone().Retain(func(v int) bool {
	return v%2 == 0
})

odds := base.Clone().Retain(func(v int) bool {
	return v%2 != 0
})

collection.Dump(base)
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 3 #int
//   3 => 4 #int
//   4 => 5 #int
// ]

collection.Dump(evens)
// #[]int [
//   0 => 2 #int
//   1 => 4 #int
// ]

collection.Dump(odds)
// #[]int [
//   0 => 1 #int
//   1 => 3 #int
//   2 => 5 #int
// ]
```

### <a id="new"></a>New - immutable - chainable

New creates a Slice from items and borrows their backing array.

```go
values := collection.New([]int{10, 20, 30})
fmt.Println(len(values))
// 3
fmt.Println(values[1])
// 20

total := 0
for _, value := range values {
	total += value
}
fmt.Println(total)
// 60
```

## Debugging

### <a id="dd"></a>Dd - readonly - terminal

Dd prints items then terminates execution.
Like Laravel's dd(), this is intended for debugging and
should not be used in production control flow.

This method never returns.

```go
collection.New([]string{"a", "b"}).Dd()
// #[]string [
//   0 => "a" #string
//   1 => "b" #string
// ]
// Process finished with the exit code 1
```

### <a id="dump"></a>Dump - readonly - terminal

Dump is a convenience function that calls godump.Dump.

```go
collection.Dump(collection.New([]int{1, 2, 3}))
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 3 #int
// ]
```

### <a id="dumpstr"></a>DumpStr - readonly - terminal

DumpStr returns the pretty-printed dump of the items as a string,
without printing or exiting.
Useful for logging, snapshot testing, and non-interactive debugging.

```go
fmt.Println(collection.New([]int{10, 20}).DumpStr())
// #[]int [
//   0 => 10 #int
//   1 => 20 #int
// ]
```

### <a id="slice.dump"></a>Slice.Dump - readonly - chainable

Dump prints items with godump and returns the same collection.
This is a no-op on the collection itself.

_Example: integers_

```go
collection.New([]int{1, 2, 3}).Dump()
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 3 #int
// ]
```

_Example: integers - chaining_

```go
collection.New([]int{1, 2, 3}).
	Filter(func(v int) bool { return v > 1 }).
	Dump()
// #[]int [
//   0 => 2 #int
//   1 => 3 #int
// ]
```

## Field selectors

### <a id="by"></a>By - readonly - chainable

By turns a function or method expression into a reusable field selector.
Go infers the element and value types from the function.

```go
type User struct {
	Name string
	Team string
}
users := collection.New([]User{
	{Name: "Ada", Team: "Ops"},
	{Name: "Lin", Team: "Sales"},
	{Name: "Sam", Team: "Ops"},
})
team := collection.By(func(u User) string { return u.Team })
fmt.Println(users.Map(team))
// [Ops Sales Ops]
fmt.Println(users.CountBy(team)["Ops"])
// 2
fmt.Println(users.Filter(team.Is("Ops")))
// [{Ada Ops} {Sam Ops}]
```

<a id="in"></a>

### <a id="field.in"></a>Field.In - readonly

In matches elements whose selected value equals any of the supplied values.
It makes a shallow copy of the list and scans it for each element.
With no values, In matches nothing.

```go
tags := collection.New([]string{"Go", "Web", "CLI"})
lower := collection.By(strings.ToLower)
fmt.Println(tags.Filter(lower.In("go", "cli")))
// [Go CLI]
```

<a id="is"></a>

### <a id="field.is"></a>Field.Is - readonly

Is matches elements whose selected value equals want.

```go
type Order struct{ ID int }
orders := collection.New([]Order{{ID: 42}, {ID: 7}})
id := collection.By(func(o Order) int { return o.ID })
fmt.Println(orders.FirstWhere(id.Is(7)))
// {7} true
```

<a id="isnot"></a>

### <a id="field.isnot"></a>Field.IsNot - readonly

IsNot matches elements whose selected value differs from value.

```go
type Article struct{ Status string }
articles := collection.New([]Article{{Status: "draft"}, {Status: "published"}})
status := collection.By(func(a Article) string { return a.Status })
fmt.Println(articles.Filter(status.IsNot("draft")))
// [{published}]
```

<a id="notin"></a>

### <a id="field.notin"></a>Field.NotIn - readonly

NotIn matches elements whose selected value is absent from the supplied values.
Like In, it takes a shallow copy of the list. With no values, it matches everything.

```go
type Ticket struct{ Status string }
tickets := collection.New([]Ticket{{Status: "closed"}, {Status: "open"}})
status := collection.By(func(t Ticket) string { return t.Status })
fmt.Println(tickets.Filter(status.NotIn("archived", "closed")))
// [{open}]
```

<a id="where"></a>

### <a id="field.where"></a>Field.Where - readonly

Where applies a predicate to the selected value once per element.

```go
type User struct{ Email string }
users := collection.New([]User{{Email: "ada@example.org"}, {Email: "lin@example.com"}})
email := collection.By(func(u User) string { return u.Email })
company := email.Where(func(s string) bool { return strings.HasSuffix(s, "@example.org") })
fmt.Println(users.Filter(company).Map(email))
// [ada@example.org]
```

## Grouping

### <a id="groupby"></a>GroupBy - readonly - terminal

GroupBy partitions this Slice into independent built-in slices keyed by the
extracted value.

```go
numbers := collection.New([]int{1, 2, 3, 4})
groups := numbers.GroupBy(func(number int) string {
	if number%2 == 0 {
		return "even"
	}
	return "odd"
})
collection.Dump(groups["even"], groups["odd"])
// #[]int [
//   0 => 2 #int
//   1 => 4 #int
// ]
// #[]int [
//   0 => 1 #int
//   1 => 3 #int
// ]
fmt.Println(len(groups["even"]))
// 2
fmt.Println(groups["odd"][0])
// 1
collection.Dump(groups["even"][:1])
// #[]int [
//   0 => 2 #int
// ]
```

## Maps

### <a id="frommap"></a>FromMap - immutable - chainable

FromMap materializes a map into a collection of key/value pairs.

The iteration order of the resulting collection is unspecified,
matching Go's map iteration semantics.

This function does not mutate the input map.

_Example: basic usage_

```go
m := map[string]int{
	"a": 1,
	"b": 2,
	"c": 3,
}

c := collection.FromMap(m)
c.Sort(func(a, b collection.Pair[string, int]) bool {
	return a.First < b.First
})
collection.Dump(c)
// #[]collection.Pair[string,int] [
//   0 => #collection.Pair[string,int] {
//     +First  => "a" #string
//     +Second => 1 #int
//   }
//   1 => #collection.Pair[string,int] {
//     +First  => "b" #string
//     +Second => 2 #int
//   }
//   2 => #collection.Pair[string,int] {
//     +First  => "c" #string
//     +Second => 3 #int
//   }
// ]
```

_Example: filtering map entries_

```go
type Config struct {
	Enabled bool
	Timeout int
}

configs := map[string]Config{
	"router-1": {Enabled: true, Timeout: 30},
	"router-2": {Enabled: false, Timeout: 10},
	"router-3": {Enabled: true, Timeout: 45},
}

out := collection.
	FromMap(configs).
	Filter(func(p collection.Pair[string, Config]) bool {
		return p.Second.Enabled
	}).
	Sort(func(a, b collection.Pair[string, Config]) bool {
		return a.First < b.First
	})

collection.Dump(out)
// #[]collection.Pair[string,main.Config·1] [
//   0 => #collection.Pair[string,main.Config·1] {
//     +First     => "router-1" #string
//     +Second    => #main.Config {
//       +Enabled => true #bool
//       +Timeout => 30 #int
//     }
//   }
//   1 => #collection.Pair[string,main.Config·1] {
//     +First     => "router-3" #string
//     +Second    => #main.Config {
//       +Enabled => true #bool
//       +Timeout => 45 #int
//     }
//   }
// ]
```

### <a id="keyby"></a>KeyBy - immutable - chainable

KeyBy builds a new map keyed by the selected value. When a key repeats,
the last element wins. Values are copied shallowly.

```go
type User struct {
	ID   int
	Name string
}
users := collection.New([]User{{ID: 1, Name: "Ada"}, {ID: 2, Name: "Lin"}})
id := collection.By(func(u User) int { return u.ID })
byID := users.KeyBy(id)
fmt.Println(byID[2].Name)
// Lin
```

### <a id="lookup"></a>Lookup - readonly

Lookup adapts a Go map for FilterMap. It reads the map on each call,
so changes to entries are visible to the returned function.

```go
names := map[int]string{1: "Ada", 2: "Lin"}
ids := collection.New([]int{2, 9, 1})
fmt.Println(ids.FilterMap(collection.Lookup(names)))
// [Lin Ada]
```

### <a id="only"></a>Only - immutable - chainable

Only returns a new slice of values in the requested key order. It skips
missing keys, repeats duplicates and keeps present zero values.

```go
names := collection.Map[int, string]{1: "Ada", 2: "Lin"}
fmt.Println(names.Only(2, 9, 1, 2))
// [Lin Ada Lin]
```

### <a id="tomap"></a>ToMap - readonly - terminal

ToMap reduces this collection into a map using the provided key and value functions.
If multiple items produce the same key, the value derived from the last item wins.

```go
words := collection.New([]string{"go", "forj"})
lengths := words.ToMap(
	func(word string) string { return word },
	func(word string) int { return len(word) },
)
collection.Dump(lengths)
// #map[string]int {
//   forj => 4 #int
//   go => 2 #int
// }
```

## Ordered selectors

### <a id="asc"></a>Asc - readonly

Asc returns an ascending comparator for SortBy or slices.SortFunc.
It uses cmp.Compare, which orders NaN before other numbers in ascending order.

```go
words := collection.New([]string{"go", "a", "map"})
length := collection.OrderedBy(func(s string) int { return len(s) })
fmt.Println(words.SortBy(length.Asc()))
// [a go map]
```

### <a id="desc"></a>Desc - readonly

Desc returns a descending comparator for SortBy or slices.SortFunc.
It uses cmp.Compare, which orders NaN before other numbers in ascending order.

```go
words := collection.New([]string{"go", "a", "map"})
length := collection.OrderedBy(func(s string) int { return len(s) })
fmt.Println(words.SortBy(length.Desc()))
// [map go a]
```

### <a id="gt"></a>Gt - readonly - chainable

Gt matches values greater than the threshold.

```go
words := collection.New([]string{"a", "go", "map"})
length := collection.OrderedBy(func(s string) int { return len(s) })
fmt.Println(words.Filter(length.Gt(2)))
// [map]
```

### <a id="gte"></a>Gte - readonly - chainable

Gte matches values greater than or equal to the threshold.

```go
words := collection.New([]string{"a", "go", "map"})
length := collection.OrderedBy(func(s string) int { return len(s) })
fmt.Println(words.Filter(length.Gte(2)))
// [go map]
```

### <a id="lt"></a>Lt - readonly - chainable

Lt matches values less than the threshold.

```go
words := collection.New([]string{"a", "go", "map"})
length := collection.OrderedBy(func(s string) int { return len(s) })
fmt.Println(words.Filter(length.Lt(2)))
// [a]
```

### <a id="lte"></a>Lte - readonly - chainable

Lte matches values less than or equal to the threshold.

```go
words := collection.New([]string{"a", "go", "map"})
length := collection.OrderedBy(func(s string) int { return len(s) })
fmt.Println(words.Filter(length.Lte(2)))
// [a go]
```

### <a id="orderedby"></a>OrderedBy - readonly - chainable

OrderedBy builds a selector for a string or numeric value. Use By for
other comparable values such as booleans or structs.

```go
type User struct{ Salary int }
users := collection.New([]User{{80000}, {100000}, {125000}, {150000}})
salary := collection.OrderedBy(func(u User) int { return u.Salary })
inRange := salary.Gte(100000).And(salary.Lt(150000))
fmt.Println(users.Filter(inRange).Map(salary))
// [100000 125000]
```

### <a id="orderedfield.in"></a>OrderedField.In - readonly - chainable

In matches any value in a shallow copy of the supplied list.

```go
words := collection.New([]string{"a", "go", "map"})
length := collection.OrderedBy(func(s string) int { return len(s) })
fmt.Println(words.Filter(length.In(1, 3)))
// [a map]
```

### <a id="orderedfield.is"></a>OrderedField.Is - readonly - chainable

Is matches the specified value.

```go
words := collection.New([]string{"a", "go", "map"})
length := collection.OrderedBy(func(s string) int { return len(s) })
fmt.Println(words.Filter(length.Is(2)))
// [go]
```

### <a id="orderedfield.isnot"></a>OrderedField.IsNot - readonly - chainable

IsNot excludes the specified value.

```go
words := collection.New([]string{"a", "go", "map"})
length := collection.OrderedBy(func(s string) int { return len(s) })
fmt.Println(words.Filter(length.IsNot(2)))
// [a map]
```

### <a id="orderedfield.notin"></a>OrderedField.NotIn - readonly - chainable

NotIn excludes values in a shallow copy of the supplied list.

```go
words := collection.New([]string{"a", "go", "map"})
length := collection.OrderedBy(func(s string) int { return len(s) })
fmt.Println(words.Filter(length.NotIn(1, 3)))
// [go]
```

### <a id="orderedfield.where"></a>OrderedField.Where - readonly - chainable

Where tests the selected value with match.

```go
words := collection.New([]string{"a", "go", "map"})
length := collection.OrderedBy(func(s string) int { return len(s) })
fmt.Println(words.Filter(length.Where(func(n int) bool { return n%2 == 0 })))
// [go]
```

## Ordering

### <a id="after"></a>After - immutable - chainable

After returns all items after the first element for which pred returns true.
If no element matches, an empty collection is returned.

NOTE: returns a view (shares backing array). Use Clone() to detach.

```go
collection.New([]int{1, 2, 3, 4, 5}).After(func(v int) bool { return v == 3 }).Dump()
// #[]int [
//  0 => 4 #int
//  1 => 5 #int
// ]
```

### <a id="reverse"></a>Reverse - mutable - chainable

Reverse reverses the order of items in the collection in place
and returns the same collection for chaining.

This operation performs no allocations.

_Example: integers_

```go
c := collection.New([]int{1, 2, 3, 4})
c.Reverse()
collection.Dump(c)
// #[]int [
//   0 => 4 #int
//   1 => 3 #int
//   2 => 2 #int
//   3 => 1 #int
// ]
```

_Example: strings - chaining_

```go
out := collection.New([]string{"a", "b", "c"}).
	Reverse().
	Concat([]string{"d"})

collection.Dump(out)
// #[]string [
//   0 => "c" #string
//   1 => "b" #string
//   2 => "a" #string
//   3 => "d" #string
// ]
```

_Example: structs_

```go
type User struct {
	ID int
}

users := collection.New([]User{
	{ID: 1},
	{ID: 2},
	{ID: 3},
})

users.Reverse()
collection.Dump(users)
// #[]main.User [
//   0 => #main.User {
//     +ID => 3 #int
//   }
//   1 => #main.User {
//     +ID => 2 #int
//   }
//   2 => #main.User {
//     +ID => 1 #int
//   }
// ]
```

### <a id="shuffle"></a>Shuffle - mutable - chainable

Shuffle shuffles the collection in place and returns the same collection.

This operation mutates the receiver's backing slice.

_Example: integers_

```go
c := collection.New([]int{1, 2, 3, 4, 5})
c.Shuffle()
fmt.Println(len(c), collection.Sum(c))
// 5 15
```

_Example: strings - chaining_

```go
out2 := collection.New([]string{"a", "b", "c"}).
	Shuffle().
	Concat([]string{"d"})

fmt.Println(len(out2))
// 4
```

_Example: structs_

```go
type User struct {
	ID int
}

users := collection.New([]User{
	{ID: 1},
	{ID: 2},
	{ID: 3},
	{ID: 4},
})

users.Shuffle()
fmt.Println(len(users))
// 4
```

### <a id="sort"></a>Sort - mutable - chainable

Sort sorts the collection in place using the provided comparison function and
returns the same collection for chaining.

The comparison function `less(a, b)` should return true if `a` should come
before `b` in the sorted order.

This operation mutates the underlying slice and does not allocate a new
element backing slice. The underlying sort implementation may make small
internal allocations.

_Example: integers_

```go
c := collection.New([]int{5, 1, 4, 2})
c.Sort(func(a, b int) bool { return a < b })
collection.Dump(c)
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 4 #int
//   3 => 5 #int
// ]
```

_Example: strings (descending)_

```go
c2 := collection.New([]string{"apple", "banana", "cherry"})
c2.Sort(func(a, b string) bool { return a > b })
collection.Dump(c2)
// #[]string [
//   0 => "cherry" #string
//   1 => "banana" #string
//   2 => "apple" #string
// ]
```

_Example: structs_

```go
type User struct {
	Name string
	Age  int
}

users := collection.New([]User{
	{Name: "Alice", Age: 30},
	{Name: "Bob", Age: 25},
	{Name: "Carol", Age: 40},
})

// Sort by age ascending
users.Sort(func(a, b User) bool {
	return a.Age < b.Age
})
collection.Dump(users)
// #[]main.User [
//   0 => #main.User {
//     +Name => "Bob" #string
//     +Age  => 25 #int
//   }
//   1 => #main.User {
//     +Name => "Alice" #string
//     +Age  => 30 #int
//   }
//   2 => #main.User {
//     +Name => "Carol" #string
//     +Age  => 40 #int
//   }
// ]
```

### <a id="sortby"></a>SortBy - mutable - chainable

SortBy mutates the backing slice and returns it. Comparisons follow
slices.SortStableFunc conventions. The first nonzero comparison decides
the order. Equal elements retain their input order. Use Clone to sort a copy.

```go
type Player struct {
	Team  string
	Score int
}
players := collection.New([]Player{{"B", 8}, {"A", 5}, {"A", 9}})
team := collection.OrderedBy(func(p Player) string { return p.Team })
score := collection.OrderedBy(func(p Player) int { return p.Score })
fmt.Println(players.Clone().SortBy(team.Asc(), score.Desc()))
// [{A 9} {A 5} {B 8}]
fmt.Println(players)
// [{B 8} {A 5} {A 9}]
```

## Predicates

### <a id="and"></a>And - readonly - chainable

And tests next only when the current predicate matches.

```go
positive := collection.Where(func(n int) bool { return n > 0 })
even := func(n int) bool { return n%2 == 0 }
fmt.Println(collection.New([]int{-2, 1, 2, 4}).Filter(positive.And(even)))
// [2 4]
```

### <a id="not"></a>Not - readonly - chainable

Not negates the entire predicate built so far.

```go
blank := collection.Where(func(s string) bool { return strings.TrimSpace(s) == "" })
fmt.Println(collection.New([]string{"a", " ", "b"}).Filter(blank.Not()))
// [a b]
```

### <a id="or"></a>Or - readonly - chainable

Or tests next only when the current predicate does not match.

```go
local := collection.Where(func(s string) bool { return strings.HasPrefix(s, "local/") })
cache := func(s string) bool { return strings.HasPrefix(s, "cache/") }
fmt.Println(collection.New([]string{"local/a", "tmp/b", "cache/c"}).Filter(local.Or(cache)))
// [local/a cache/c]
```

### <a id="collection.where"></a>Where - readonly - chainable

Where starts a predicate chain from a function or method expression.

```go
positive := collection.Where(func(n int) bool { return n > 0 })
fmt.Println(positive(3))
// true
```

## Querying

### <a id="all"></a>All - readonly - terminal

All returns true if fn returns true for every item in the collection.
If the collection is empty, All returns true (vacuously true).

_Example: integers - all even_

```go
collection.Dump(collection.New([]int{2, 4, 6}).All(func(v int) bool { return v%2 == 0 }))
// true #bool
```

_Example: integers - not all even_

```go
collection.Dump(collection.New([]int{2, 3, 4}).All(func(v int) bool { return v%2 == 0 }))
// false #bool
```

_Example: strings - all non-empty_

```go
collection.Dump(collection.New([]string{"a", "b", "c"}).All(func(s string) bool { return s != "" }))
// true #bool
```

_Example: empty collection (vacuously true)_

```go
collection.Dump(collection.New([]int{}).All(func(v int) bool { return v > 0 }))
// true #bool
```

### <a id="any"></a>Any - readonly - terminal

Any returns true if at least one item satisfies fn.

```go
collection.Dump(collection.New([]int{1, 2, 3, 4}).Any(func(v int) bool { return v%2 == 0 }))
// true #bool
```

### <a id="at"></a>At - readonly - terminal

At returns the item at the given index and a boolean indicating
whether the index was within bounds.

This method is safe and does not panic for out-of-range indices.

_Example: integers_

```go
c := collection.New([]int{10, 20, 30})
v, ok := c.At(1)
collection.Dump(v, ok)
// 20 #int
// true #bool
```

_Example: out of bounds_

```go
v2, ok2 := c.At(10)
collection.Dump(v2, ok2)
// 0 #int
// false #bool
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

users := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
})

u, ok3 := users.At(0)
collection.Dump(u, ok3)
// #main.User {
//   +ID   => 1 #int
//   +Name => "Alice" #string
// }
// true #bool
```

### <a id="first"></a>First - readonly - terminal

First returns the first element in the collection.
If the collection is empty, ok will be false.

_Example: integers_

```go
c := collection.New([]int{10, 20, 30})

v, ok := c.First()
collection.Dump(v, ok)
// 10 #int
// true #bool
```

_Example: strings_

```go
c2 := collection.New([]string{"alpha", "beta", "gamma"})

v2, ok2 := c2.First()
collection.Dump(v2, ok2)
// "alpha" #string
// true #bool
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

users := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
})

u, ok3 := users.First()
collection.Dump(u, ok3)
// #main.User {
//   +ID   => 1 #int
//   +Name => "Alice" #string
// }
// true #bool
```

_Example: integers - empty collection_

```go
c3 := collection.New([]int{})
v3, ok4 := c3.First()
collection.Dump(v3, ok4)
// 0 #int
// false #bool
```

### <a id="firstwhere"></a>FirstWhere - readonly - terminal

FirstWhere returns the first item in the collection for which the provided
predicate function returns true. If no items match, ok=false is returned
along with the zero value of T.

This method is equivalent to Laravel's collection->first(fn) and mirrors
the behavior found in functional collections in other languages.

```go
nums := collection.New([]int{1, 2, 3, 4, 5})
v, ok := nums.FirstWhere(func(n int) bool {
	return n%2 == 0
})
collection.Dump(v, ok)
// 2 #int
// true #bool

v, ok = nums.FirstWhere(func(n int) bool {
	return n > 10
})
collection.Dump(v, ok)
// 0 #int
// false #bool
```

### <a id="indexwhere"></a>IndexWhere - readonly - terminal

IndexWhere returns the index of the first item in the collection
for which the provided predicate function returns true.
If no item matches, it returns (0, false).

This operation performs no allocations and short-circuits
on the first match.

_Example: integers_

```go
c := collection.New([]int{10, 20, 30, 40})
idx, ok := c.IndexWhere(func(v int) bool { return v == 30 })
collection.Dump(idx, ok)
// 2 #int
// true #bool
```

_Example: not found_

```go
idx2, ok2 := c.IndexWhere(func(v int) bool { return v == 99 })
collection.Dump(idx2, ok2)
// 0 #int
// false #bool
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

users := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
	{ID: 3, Name: "Carol"},
})

idx3, ok3 := users.IndexWhere(func(u User) bool {
	return u.Name == "Bob"
})

collection.Dump(idx3, ok3)
// 1 #int
// true #bool
```

### <a id="last"></a>Last - readonly - terminal

Last returns the last element in the collection.
If the collection is empty, ok will be false.

_Example: integers_

```go
c := collection.New([]int{10, 20, 30})

v, ok := c.Last()
collection.Dump(v, ok)
// 30 #int
// true #bool
```

_Example: strings_

```go
c2 := collection.New([]string{"alpha", "beta", "gamma"})

v2, ok2 := c2.Last()
collection.Dump(v2, ok2)
// "gamma" #string
// true #bool
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

users := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
	{ID: 3, Name: "Charlie"},
})

u, ok3 := users.Last()
collection.Dump(u, ok3)
// #main.User {
//   +ID   => 3 #int
//   +Name => "Charlie" #string
// }
// true #bool
```

_Example: empty collection_

```go
c3 := collection.New([]int{})

v3, ok4 := c3.Last()
collection.Dump(v3, ok4)
// 0 #int
// false #bool
```

### <a id="lastwhere"></a>LastWhere - readonly - terminal

LastWhere returns the last element in the collection that satisfies the predicate fn.
If fn is nil, LastWhere returns the final element in the underlying slice.
If the collection is empty or no element matches, ok will be false.

_Example: integers_

```go
c := collection.New([]int{1, 2, 3, 4})

v, ok := c.LastWhere(func(v int, i int) bool {
	return v < 3
})
collection.Dump(v, ok)
// 2 #int
// true #bool
```

_Example: integers without predicate (equivalent to Last())_

```go
c2 := collection.New([]int{10, 20, 30, 40})

v2, ok2 := c2.LastWhere(nil)
collection.Dump(v2, ok2)
// 40 #int
// true #bool
```

_Example: strings_

```go
c3 := collection.New([]string{"alpha", "beta", "gamma", "delta"})

v3, ok3 := c3.LastWhere(func(s string, i int) bool {
	return strings.HasPrefix(s, "g")
})
collection.Dump(v3, ok3)
// "gamma" #string
// true #bool
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

users := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
	{ID: 3, Name: "Alex"},
	{ID: 4, Name: "Brian"},
})

u, ok4 := users.LastWhere(func(u User, i int) bool {
	return strings.HasPrefix(u.Name, "A")
})
collection.Dump(u, ok4)
// #main.User {
//   +ID   => 3 #int
//   +Name => "Alex" #string
// }
// true #bool
```

_Example: no matching element_

```go
c4 := collection.New([]int{5, 6, 7})

v4, ok5 := c4.LastWhere(func(v int, i int) bool {
	return v > 10
})
collection.Dump(v4, ok5)
// 0 #int
// false #bool
```

_Example: empty collection_

```go
c5 := collection.New([]int{})

v5, ok6 := c5.LastWhere(nil)
collection.Dump(v5, ok6)
// 0 #int
// false #bool
```

### <a id="none"></a>None - readonly - terminal

None returns true if fn returns false for every item in the collection.
If the collection is empty, None returns true.

_Example: integers - none even_

```go
collection.Dump(collection.New([]int{1, 3, 5}).None(func(v int) bool { return v%2 == 0 }))
// true #bool
```

_Example: integers - some even_

```go
collection.Dump(collection.New([]int{1, 2, 3}).None(func(v int) bool { return v%2 == 0 }))
// false #bool
```

_Example: empty collection_

```go
collection.Dump(collection.New([]int{}).None(func(v int) bool { return v > 0 }))
// true #bool
```

## Set Operations

### <a id="difference"></a>Difference - immutable - chainable

Difference returns a new collection containing elements from the first collection
that are not present in the second. Order follows the first collection, and
duplicates are removed.

_Example: integers_

```go
a := collection.New([]int{1, 2, 2, 3, 4})
b := collection.New([]int{2, 4})

collection.Dump(collection.Difference(a, b))
// #[]int [
//   0 => 1 #int
//   1 => 3 #int
// ]
```

_Example: strings_

```go
left := collection.New([]string{"apple", "banana", "cherry"})
right := collection.New([]string{"banana"})

collection.Dump(collection.Difference(left, right))
// #[]string [
//   0 => "apple" #string
//   1 => "cherry" #string
// ]
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

groupA := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
	{ID: 3, Name: "Carol"},
})

groupB := collection.New([]User{
	{ID: 2, Name: "Bob"},
})

collection.Dump(collection.Difference(groupA, groupB))
// #[]main.User [
//   0 => #main.User {
//     +ID   => 1 #int
//     +Name => "Alice" #string
//   }
//   1 => #main.User {
//     +ID   => 3 #int
//     +Name => "Carol" #string
//   }
// ]
```

### <a id="intersect"></a>Intersect - immutable - chainable

Intersect returns a new collection containing elements from the second
collection that are also present in the first.

Order follows the second collection.
Duplicates are preserved based on the second collection.

_Example: integers_

```go
a := collection.New([]int{1, 2, 2, 3, 4})
b := collection.New([]int{2, 4, 4, 5})

collection.Dump(collection.Intersect(a, b))
// #[]int [
//   0 => 2 #int
//   1 => 4 #int
//   2 => 4 #int
// ]
```

_Example: strings_

```go
left := collection.New([]string{"apple", "banana", "cherry"})
right := collection.New([]string{"banana", "date", "cherry", "banana"})

collection.Dump(collection.Intersect(left, right))
// #[]string [
//   0 => "banana" #string
//   1 => "cherry" #string
//   2 => "banana" #string
// ]
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

groupA := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
	{ID: 3, Name: "Carol"},
})

groupB := collection.New([]User{
	{ID: 2, Name: "Bob"},
	{ID: 3, Name: "Carol"},
	{ID: 4, Name: "Dave"},
})

collection.Dump(collection.Intersect(groupA, groupB))
// #[]main.User [
//   0 => #main.User {
//     +ID   => 2 #int
//     +Name => "Bob" #string
//   }
//   1 => #main.User {
//     +ID   => 3 #int
//     +Name => "Carol" #string
//   }
// ]
```

### <a id="symmetricdifference"></a>SymmetricDifference - immutable - chainable

SymmetricDifference returns a new collection containing elements that appear
in exactly one of the two collections. Order follows the first collection for
its unique items, then the second for its unique items. Duplicates are removed.

_Example: integers_

```go
a := collection.New([]int{1, 2, 3, 3})
b := collection.New([]int{3, 4, 4, 5})

collection.Dump(collection.SymmetricDifference(a, b))
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 4 #int
//   3 => 5 #int
// ]
```

_Example: strings_

```go
left := collection.New([]string{"apple", "banana"})
right := collection.New([]string{"banana", "date"})

collection.Dump(collection.SymmetricDifference(left, right))
// #[]string [
//   0 => "apple" #string
//   1 => "date" #string
// ]
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

groupA := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
})

groupB := collection.New([]User{
	{ID: 2, Name: "Bob"},
	{ID: 3, Name: "Carol"},
})

collection.Dump(collection.SymmetricDifference(groupA, groupB))
// #[]main.User [
//   0 => #main.User {
//     +ID   => 1 #int
//     +Name => "Alice" #string
//   }
//   1 => #main.User {
//     +ID   => 3 #int
//     +Name => "Carol" #string
//   }
// ]
```

### <a id="union"></a>Union - immutable - chainable

Union returns a new collection containing the unique elements from both collections.
Items from the first collection are kept in order, followed by items from the second
that were not already present.

_Example: integers_

```go
a := collection.New([]int{1, 2, 2, 3})
b := collection.New([]int{3, 4, 4, 5})

collection.Dump(collection.Union(a, b))
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 3 #int
//   3 => 4 #int
//   4 => 5 #int
// ]
```

_Example: strings_

```go
left := collection.New([]string{"apple", "banana"})
right := collection.New([]string{"banana", "date"})

collection.Dump(collection.Union(left, right))
// #[]string [
//   0 => "apple" #string
//   1 => "banana" #string
//   2 => "date" #string
// ]
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

groupA := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
})

groupB := collection.New([]User{
	{ID: 2, Name: "Bob"},
	{ID: 3, Name: "Carol"},
})

collection.Dump(collection.Union(groupA, groupB))
// #[]main.User [
//   0 => #main.User {
//     +ID   => 1 #int
//     +Name => "Alice" #string
//   }
//   1 => #main.User {
//     +ID   => 2 #int
//     +Name => "Bob" #string
//   }
//   2 => #main.User {
//     +ID   => 3 #int
//     +Name => "Carol" #string
//   }
// ]
```

### <a id="unique"></a>Unique - immutable - chainable

Unique returns a new collection with duplicate items removed, based on the
equality function `eq`. The first occurrence of each unique value is kept,
and order is preserved.

The `eq` function should return true when two values are considered equal.

_Example: integers_

```go
c1 := collection.New([]int{1, 2, 2, 3, 4, 4, 5})
collection.Dump(c1.Unique(func(a, b int) bool { return a == b }))
// #[]int [
//	0 => 1 #int
//	1 => 2 #int
//	2 => 3 #int
//	3 => 4 #int
//	4 => 5 #int
// ]
```

_Example: strings (case-insensitive uniqueness)_

```go
c2 := collection.New([]string{"A", "a", "B", "b", "A"})
out2 := c2.Unique(func(a, b string) bool {
	return strings.EqualFold(a, b)
})
collection.Dump(out2)
// #[]string [
//	0 => "A" #string
//	1 => "B" #string
// ]
```

_Example: structs (unique by ID)_

```go
type User struct {
	ID   int
	Name string
}

c3 := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
	{ID: 1, Name: "Alice Duplicate"},
})

out3 := c3.Unique(func(a, b User) bool {
	return a.ID == b.ID
})

collection.Dump(out3)
// #[]main.User [
//  0 => #main.User {
//    +ID   => 1 #int
//    +Name => "Alice" #string
//  }
//  1 => #main.User {
//    +ID   => 2 #int
//    +Name => "Bob" #string
//  }
// ]
```

### <a id="uniqueby"></a>UniqueBy - immutable - chainable

UniqueBy returns a collection containing the first item for each extracted key.

```go
words := collection.New([]string{"go", "up", "forj", "code"})
unique := words.UniqueBy(func(word string) int {
	return len(word)
})
collection.Dump(unique)
// #[]string [
//   0 => "go" #string
//   1 => "forj" #string
// ]
```

### <a id="uniquecomparable"></a>UniqueComparable - immutable - chainable

UniqueComparable returns a new collection with duplicate comparable items removed.
The first occurrence of each value is kept, and order is preserved.
It uses a map to track seen values, so it has expected linear time and allocates
storage for both the map and the result.

_Example: integers_

```go
collection.Dump(collection.UniqueComparable([]int{1, 2, 2, 3, 4, 4, 5}))
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 3 #int
//   3 => 4 #int
//   4 => 5 #int
// ]
```

_Example: strings_

```go
collection.Dump(collection.UniqueComparable([]string{"A", "a", "B", "B"}))
// #[]string [
//   0 => "A" #string
//   1 => "a" #string
//   2 => "B" #string
// ]
```

## Slicing

### <a id="chunk"></a>Chunk - readonly - terminal

Chunk splits the collection into chunks of the given size.
The final chunk may be smaller if len(items) is not divisible by size.

If size <= 0, nil is returned.

Chunk allocates the outer result slice. Each chunk is a capacity-capped view
that shares the backing array with the source collection.

_Example: integers_

```go
collection.Dump(collection.New([]int{1, 2, 3, 4, 5}).Chunk(2))
// #[][]int [
//  0 => #[]int [
//    0 => 1 #int
//    1 => 2 #int
//  ]
//  1 => #[]int [
//    0 => 3 #int
//    1 => 4 #int
//  ]
//  2 => #[]int [
//    0 => 5 #int
//  ]
//]
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

users := []User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
	{ID: 3, Name: "Carol"},
	{ID: 4, Name: "Dave"},
}

userChunks := collection.New(users).Chunk(2)
collection.Dump(userChunks)
// #[][]main.User [
//  0 => #[]main.User [
//    0 => #main.User {
//      +ID   => 1 #int
//      +Name => "Alice" #string
//    }
//    1 => #main.User {
//      +ID   => 2 #int
//      +Name => "Bob" #string
//    }
//  ]
//  1 => #[]main.User [
//    0 => #main.User {
//      +ID   => 3 #int
//      +Name => "Carol" #string
//    }
//    1 => #main.User {
//      +ID   => 4 #int
//      +Name => "Dave" #string
//    }
//  ]
//]
```

### <a id="filter"></a>Filter - immutable - chainable

Filter keeps only the elements for which fn returns true.

Filter allocates a new Slice and leaves c and its backing storage unchanged.

_Example: integers_

```go
source := collection.New([]int{1, 2, 3, 4})
filtered := source.Filter(func(v int) bool {
	return v%2 == 0
})
collection.Dump(filtered)
// #[]int [
//   0 => 2 #int
//   1 => 4 #int
// ]
fmt.Println(source[0])
// 1
```

_Example: strings_

```go
c2 := collection.New([]string{"apple", "banana", "cherry", "avocado"})
c2 = c2.Filter(func(v string) bool {
	return strings.HasPrefix(v, "a")
})
collection.Dump(c2)
// #[]string [
//   0 => "apple" #string
//   1 => "avocado" #string
// ]
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

users := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
	{ID: 3, Name: "Andrew"},
	{ID: 4, Name: "Carol"},
})

users = users.Filter(func(u User) bool {
	return strings.HasPrefix(u.Name, "A")
})

collection.Dump(users)
// #[]main.User [
//   0 => #main.User {
//     +ID   => 1 #int
//     +Name => "Alice" #string
//   }
//   1 => #main.User {
//     +ID   => 3 #int
//     +Name => "Andrew" #string
//   }
// ]
```

### <a id="partition"></a>Partition - immutable - terminal

Partition splits the collection into two new slices based on predicate fn.
The first slice contains items where fn returns true; the second contains
items where fn returns false. Order is preserved within each partition.

_Example: integers - even/odd_

```go
nums := collection.New([]int{1, 2, 3, 4, 5})
evens, odds := nums.Partition(func(n int) bool {
	return n%2 == 0
})
collection.Dump(evens, odds)
// #[]int [
//   0 => 2 #int
//   1 => 4 #int
// ]
// #[]int [
//   0 => 1 #int
//   1 => 3 #int
//   2 => 5 #int
// ]
```

_Example: strings - prefix match_

```go
words := collection.New([]string{"go", "gopher", "rust", "ruby"})
goWords, other := words.Partition(func(s string) bool {
	return strings.HasPrefix(s, "go")
})
collection.Dump(goWords, other)
// #[]string [
//   0 => "go" #string
//   1 => "gopher" #string
// ]
// #[]string [
//   0 => "rust" #string
//   1 => "ruby" #string
// ]
```

_Example: structs - active vs inactive_

```go
type User struct {
	Name   string
	Active bool
}

users := collection.New([]User{
	{Name: "Alice", Active: true},
	{Name: "Bob", Active: false},
	{Name: "Carol", Active: true},
})

active, inactive := users.Partition(func(u User) bool {
	return u.Active
})

collection.Dump(active, inactive)
// #[]main.User [
//   0 => #main.User {
//     +Name   => "Alice" #string
//     +Active => true #bool
//   }
//   1 => #main.User {
//     +Name   => "Carol" #string
//     +Active => true #bool
//   }
// ]
// #[]main.User [
//   0 => #main.User {
//     +Name   => "Bob" #string
//     +Active => false #bool
//   }
// ]
```

### <a id="retain"></a>Retain - mutable - chainable

Retain keeps items for which fn returns true in c's existing backing array.

Retain returns a capacity-capped, shortened slice header, so callers should
retain its result when subsequent operations must observe the new length.

```go
values := collection.New([]int{1, 2, 3, 4})
evens := values.Retain(func(value int) bool { return value%2 == 0 })
collection.Dump(evens)
// #[]int [
//   0 => 2 #int
//   1 => 4 #int
// ]
fmt.Println(values)
// [2 4 0 0]
```

### <a id="skip"></a>Skip - immutable - chainable

Skip returns a new collection with the first n items skipped.
If n is less than or equal to zero, Skip returns the full collection.
If n is greater than or equal to the collection length, Skip returns
an empty collection.

This operation performs no element allocations; it re-slices the
underlying slice.

NOTE: returns a view (shares backing array). Use Clone() to detach.

_Example: integers_

```go
c := collection.New([]int{1, 2, 3, 4, 5})
out := c.Skip(2)
collection.Dump(out)
// #[]int [
//   0 => 3 #int
//   1 => 4 #int
//   2 => 5 #int
// ]
```

_Example: skip none_

```go
out2 := c.Skip(0)
collection.Dump(out2)
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 3 #int
//   3 => 4 #int
//   4 => 5 #int
// ]
```

_Example: skip all_

```go
out3 := c.Skip(10)
collection.Dump(out3)
// #[]int [
// ]
```

_Example: structs_

```go
type User struct {
	ID int
}

users := collection.New([]User{
	{ID: 1},
	{ID: 2},
	{ID: 3},
})

out4 := users.Skip(1)
collection.Dump(out4)
// #[]main.User [
//  0 => #main.User {
//    +ID => 2 #int
//  }
//  1 => #main.User {
//    +ID => 3 #int
//  }
// ]
```

### <a id="skiplast"></a>SkipLast - immutable - chainable

SkipLast returns a new collection with the last n items skipped.
If n is less than or equal to zero, SkipLast returns the full collection.
If n is greater than or equal to the collection length, SkipLast returns
an empty collection.

This operation performs no element allocations; it re-slices the
underlying slice.

NOTE: returns a view (shares backing array). Use Clone() to detach.

_Example: integers_

```go
c := collection.New([]int{1, 2, 3, 4, 5})
out := c.SkipLast(2)
collection.Dump(out)
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 3 #int
// ]
```

_Example: skip none_

```go
out2 := c.SkipLast(0)
collection.Dump(out2)
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 3 #int
//   3 => 4 #int
//   4 => 5 #int
// ]
```

_Example: skip all_

```go
out3 := c.SkipLast(10)
collection.Dump(out3)
// #[]int [
// ]
```

_Example: structs_

```go
type User struct {
	ID int
}

users := collection.New([]User{
	{ID: 1},
	{ID: 2},
	{ID: 3},
})

out4 := users.SkipLast(1)
collection.Dump(out4)
// #[]main.User [
//  0 => #main.User {
//    +ID => 1 #int
//  }
//  1 => #main.User {
//    +ID => 2 #int
//  }
// ]
```

### <a id="take"></a>Take - immutable - chainable

Take returns a capacity-capped view containing the first n items.

If n exceeds the collection length, the entire collection is returned.
If n == 0, an empty collection is returned.

NOTE: returns a view (shares backing array). Use Clone() to detach.

_Example: integers - take first 3_

```go
c1 := collection.New([]int{0, 1, 2, 3, 4, 5})
out1 := c1.Take(3)
collection.Dump(out1)
// #[]int [
//	0 => 0 #int
//	1 => 1 #int
//	2 => 2 #int
// ]
```

_Example: integers - n exceeds length → whole collection_

```go
c3 := collection.New([]int{10, 20})
out3 := c3.Take(10)
collection.Dump(out3)
// #[]int [
//	0 => 10 #int
//	1 => 20 #int
// ]
```

_Example: integers - zero → empty_

```go
c4 := collection.New([]int{1, 2, 3})
out4 := c4.Take(0)
collection.Dump(out4)
// #[]int [
// ]
```

### <a id="takelast"></a>TakeLast - immutable - chainable

TakeLast returns a capacity-capped view containing the last n items.
If n is less than or equal to zero, TakeLast returns an empty collection.
If n is greater than or equal to the collection length, TakeLast returns
the full collection.

This operation performs no element allocations; it re-slices the
underlying slice.

NOTE: returns a view (shares backing array). Use Clone() to detach.

_Example: integers_

```go
c := collection.New([]int{1, 2, 3, 4, 5})
out := c.TakeLast(2)
collection.Dump(out)
// #[]int [
//   0 => 4 #int
//   1 => 5 #int
// ]
```

_Example: take none_

```go
out2 := c.TakeLast(0)
collection.Dump(out2)
// #[]int [
// ]
```

_Example: take all_

```go
out3 := c.TakeLast(10)
collection.Dump(out3)
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 3 #int
//   3 => 4 #int
//   4 => 5 #int
// ]
```

_Example: structs_

```go
type User struct {
	ID int
}

users := collection.New([]User{
	{ID: 1},
	{ID: 2},
	{ID: 3},
})

out4 := users.TakeLast(1)
collection.Dump(out4)
// #[]main.User [
//  0 => #main.User {
//    +ID => 3 #int
//  }
// ]
```

### <a id="takeuntil"></a>TakeUntil - immutable - chainable

TakeUntil returns items until the predicate function returns true.
The matching item is NOT included.

NOTE: returns a view (shares backing array). Use Clone() to detach.

_Example: integers - stop when value >= 3_

```go
c1 := collection.New([]int{1, 2, 3, 4})
out1 := c1.TakeUntil(func(v int) bool { return v >= 3 })
collection.Dump(out1)
// #[]int [
//	0 => 1 #int
//	1 => 2 #int
// ]
```

_Example: integers - predicate immediately true → empty result_

```go
c2 := collection.New([]int{10, 20, 30})
out2 := c2.TakeUntil(func(v int) bool { return v < 50 })
collection.Dump(out2)
// #[]int [
// ]
```

_Example: integers - no match → full list returned_

```go
c3 := collection.New([]int{1, 2, 3})
out3 := c3.TakeUntil(func(v int) bool { return v == 99 })
collection.Dump(out3)
// #[]int [
//	0 => 1 #int
//	1 => 2 #int
//	2 => 3 #int
// ]
```

### <a id="window"></a>Window - readonly - terminal

Window returns overlapping (or stepped) windows of the collection.
Each window is a slice of length size; iteration advances by step (default 1 if step <= 0).
Windows that are shorter than size are omitted.

Window allocates the outer result slice. Each window is a capacity-capped view
that shares the backing array with the source collection.

_Example: integers - step 1_

```go
collection.Dump(collection.New([]int{1, 2, 3, 4, 5}).Window(3, 1))
// #[][]int [
//   0 => #[]int [
//     0 => 1 #int
//     1 => 2 #int
//     2 => 3 #int
//   ]
//   1 => #[]int [
//     0 => 2 #int
//     1 => 3 #int
//     2 => 4 #int
//   ]
//   2 => #[]int [
//     0 => 3 #int
//     1 => 4 #int
//     2 => 5 #int
//   ]
// ]
```

_Example: strings - step 2_

```go
collection.Dump(collection.New([]string{"a", "b", "c", "d", "e"}).Window(2, 2))
// #[][]string [
//   0 => #[]string [
//     0 => "a" #string
//     1 => "b" #string
//   ]
//   1 => #[]string [
//     0 => "c" #string
//     1 => "d" #string
//   ]
// ]
```

_Example: structs_

```go
type Point struct {
	X int
	Y int
}

points := collection.New([]Point{
	{X: 0, Y: 0},
	{X: 1, Y: 1},
	{X: 2, Y: 4},
	{X: 3, Y: 9},
})

win3 := points.Window(2, 1)
collection.Dump(win3)
// #[][]main.Point [
//   0 => #[]main.Point [
//     0 => #main.Point {
//       +X => 0 #int
//       +Y => 0 #int
//     }
//     1 => #main.Point {
//       +X => 1 #int
//       +Y => 1 #int
//     }
//   ]
//   1 => #[]main.Point [
//     0 => #main.Point {
//       +X => 1 #int
//       +Y => 1 #int
//     }
//     1 => #main.Point {
//       +X => 2 #int
//       +Y => 4 #int
//     }
//   ]
//   2 => #[]main.Point [
//     0 => #main.Point {
//       +X => 2 #int
//       +Y => 4 #int
//     }
//     1 => #main.Point {
//       +X => 3 #int
//       +Y => 9 #int
//     }
//   ]
// ]
```

## Transformation

### <a id="concat"></a>Concat - immutable - chainable

Concat returns an independent collection containing c followed by values.

Callers must capture the returned Slice because a value receiver cannot extend
c's slice header. The returned collection never shares backing storage with c.

_Example: strings_

```go
c := collection.New([]string{"John Doe"})
concatenated := c.
	Concat([]string{"Jane Doe"}).
	Concat([]string{"Johnny Doe"})
collection.Dump(concatenated)
// #[]string [
//  0 => "John Doe" #string
//  1 => "Jane Doe" #string
//  2 => "Johnny Doe" #string
// ]
```

_Example: spare capacity_

```go
backing := make([]int, 2, 4)
copy(backing, []int{1, 2})
values := collection.New(backing)
values = values.Concat([]int{3, 4})
fmt.Println(values)
// [1 2 3 4]
```

### <a id="each"></a>Each - readonly - chainable

Each runs fn for every item in the collection and returns the same collection,
so it can be used in chains for side effects (logging, debugging, etc.).

_Example: integers_

```go
c := collection.New([]int{1, 2, 3})

sum := 0
c.Each(func(v int) {
	sum += v
})

collection.Dump(sum)
// 6 #int
```

_Example: strings_

```go
c2 := collection.New([]string{"apple", "banana", "cherry"})

var out []string
c2.Each(func(s string) {
	out = append(out, strings.ToUpper(s))
})

collection.Dump(out)
// #[]string [
//   0 => "APPLE" #string
//   1 => "BANANA" #string
//   2 => "CHERRY" #string
// ]
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

users := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
	{ID: 3, Name: "Charlie"},
})

var names []string
users.Each(func(u User) {
	names = append(names, u.Name)
})

collection.Dump(names)
// #[]string [
//   0 => "Alice" #string
//   1 => "Bob" #string
//   2 => "Charlie" #string
// ]
```

### <a id="filtermap"></a>FilterMap - immutable - chainable

FilterMap calls fn once per element and collects the values returned
with true in input order. A zero value is kept when fn returns true.

```go
names := map[int]string{1: "Ada", 2: "Lin"}
users := collection.New([]int{2, 9, 1}).FilterMap(func(id int) (string, bool) {
	name, ok := names[id]
	return name, ok
})
fmt.Println(users)
// [Lin Ada]
```

### <a id="flatmap"></a>FlatMap - immutable - chainable

FlatMap calls fn once per element and copies the returned slices into
a new slice in input order. Nil and empty slices contribute no elements.

```go
lines := collection.New([]string{"Blue sky", "", "Red sun"})
words := lines.FlatMap(strings.Fields).Map(strings.ToLower)
fmt.Println(words)
// [blue sky red sun]
```

### <a id="map"></a>Map - immutable - chainable

Map maps this Slice to a newly allocated Slice with a potentially different
element type.

```go
numbers := collection.New([]int{1, 2, 3, 4})
labels := numbers.Map(func(number int) string {
	if number%2 == 0 {
		return "even"
	}
	return "odd"
})
collection.Dump(labels)
// #[]string [
//   0 => "odd" #string
//   1 => "even" #string
//   2 => "odd" #string
//   3 => "even" #string
// ]
fmt.Println(numbers[0])
// 1
```

### <a id="multiply"></a>Multiply - immutable - chainable

Multiply creates `n` copies of all items in the collection
and returns a new collection.

_Example: integers_

```go
ints := collection.New([]int{1, 2})
collection.Dump(ints.Multiply(3))
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 1 #int
//   3 => 2 #int
//   4 => 1 #int
//   5 => 2 #int
// ]
```

_Example: strings_

```go
collection.Dump(collection.New([]string{"a", "b"}).Multiply(2))
// #[]string [
//   0 => "a" #string
//   1 => "b" #string
//   2 => "a" #string
//   3 => "b" #string
// ]
```

_Example: structs_

```go
type User struct {
	Name string
}

users := collection.New([]User{{Name: "Alice"}, {Name: "Bob"}})
collection.Dump(users.Multiply(2))
// #[]main.User [
//   0 => #main.User {
//     +Name => "Alice" #string
//   }
//   1 => #main.User {
//     +Name => "Bob" #string
//   }
//   2 => #main.User {
//     +Name => "Alice" #string
//   }
//   3 => #main.User {
//     +Name => "Bob" #string
//   }
// ]
```

_Example: multiplying by zero or negative returns empty_

```go
collection.Dump(ints.Multiply(0))
// #[]int [
// ]
```

### <a id="prepend"></a>Prepend - immutable - chainable

Prepend returns an independently backed Slice containing values followed by c.

It allocates exactly enough storage for the result and leaves c unchanged.

_Example: integers_

```go
c := collection.New([]int{3, 4})
result := c.Prepend(1, 2)
collection.Dump(result)
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
//   2 => 3 #int
//   3 => 4 #int
// ]
```

_Example: strings_

```go
letters := collection.New([]string{"c", "d"})
result2 := letters.Prepend("a", "b")
collection.Dump(result2)
// #[]string [
//   0 => "a" #string
//   1 => "b" #string
//   2 => "c" #string
//   3 => "d" #string
// ]
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

users := collection.New([]User{
	{ID: 2, Name: "Bob"},
})

result3 := users.Prepend(User{ID: 1, Name: "Alice"})
collection.Dump(result3)
// #[]main.User [
//   0 => #main.User {
//     +ID   => 1 #int
//     +Name => "Alice" #string
//   }
//   1 => #main.User {
//     +ID   => 2 #int
//     +Name => "Bob" #string
//   }
// ]
```

_Example: integers - Prepending into an empty collection_

```go
empty := collection.New([]int{})
result4 := empty.Prepend(9, 8)
collection.Dump(result4)
// #[]int [
//   0 => 9 #int
//   1 => 8 #int
// ]
```

_Example: integers - Prepending no values → no change_

```go
c2 := collection.New([]int{1, 2})
result5 := c2.Prepend()
collection.Dump(result5)
// #[]int [
//   0 => 1 #int
//   1 => 2 #int
// ]
```

### <a id="tap"></a>Tap - mutable - chainable

Tap invokes fn with the Slice value for side effects such as logging,
debugging, or inspection, then returns the Slice to allow chaining.

The callback receives a borrowed Slice and may mutate its elements. Use Clone
before Tap when the original backing array must remain isolated.
The slice header is passed by value, so reslicing, appending, or assigning a
shortened Slice inside fn does not change the header returned by Tap.

_Example: integers - capture intermediate state during a chain_

```go
captured1 := []int{}
c1 := collection.New([]int{3, 1, 2}).
	Sort(func(a, b int) bool { return a < b }). // → [1, 2, 3]
	Tap(func(col collection.Slice[int]) {
		captured1 = append([]int(nil), col...) // snapshot copy
	}).
	Filter(func(v int) bool { return v >= 2 }).
	Dump()
	// #[]int [
	//  0 => 2 #int
	//  1 => 3 #int
	// ]

// Use BOTH variables so nothing is "declared and not used"
collection.Dump(c1)
collection.Dump(captured1)
// #[]int [
//  0 => 2 #int
//  1 => 3 #int
// ]
// #[]int [
//  0 => 1 #int
//  1 => 2 #int
//  2 => 3 #int
// ]
```

_Example: integers - tap for debugging without changing flow_

```go
c2 := collection.New([]int{10, 20, 30}).
	Tap(func(col collection.Slice[int]) {
		collection.Dump(col)
		// #[]int [
		//  0 => 10 #int
		//  1 => 20 #int
		//  2 => 30 #int
		// ]
	}).
	Filter(func(v int) bool { return v > 10 })

collection.Dump(c2) // ensures c2 is used
// #[]int [
//  0 => 20 #int
//  1 => 30 #int
// ]
```

_Example: structs - Tap with struct collection_

```go
type User struct {
	ID   int
	Name string
}

users := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
})

users2 := users.Tap(func(col collection.Slice[User]) {
	collection.Dump(col)
	// #[]main.User [
	//  0 => #main.User {
	//    +ID   => 1 #int
	//    +Name => "Alice" #string
	//  }
	//  1 => #main.User {
	//    +ID   => 2 #int
	//    +Name => "Bob" #string
	//  }
	// ]
})

collection.Dump(users2) // ensures users2 is used
// #[]main.User [
//  0 => #main.User {
//    +ID   => 1 #int
//    +Name => "Alice" #string
//  }
//  1 => #main.User {
//    +ID   => 2 #int
//    +Name => "Bob" #string
//  }
// ]
```

### <a id="times"></a>Times - immutable - chainable

Times creates a new collection by calling fn(i) for i = 1..count.
This mirrors Laravel's Collection::times(), which is 1-indexed.

If count <= 0, an empty collection is returned.

_Example: integers - double each index_

```go
cTimes1 := collection.Times(5, func(i int) int {
	return i * 2
})
collection.Dump(cTimes1)
// #[]int [
//	0 => 2 #int
//	1 => 4 #int
//	2 => 6 #int
//	3 => 8 #int
//	4 => 10 #int
// ]
```

_Example: strings_

```go
cTimes2 := collection.Times(3, func(i int) string {
	return fmt.Sprintf("item-%d", i)
})
collection.Dump(cTimes2)
// #[]string [
//	0 => "item-1" #string
//	1 => "item-2" #string
//	2 => "item-3" #string
// ]
```

_Example: structs_

```go
type Point struct {
	X int
	Y int
}

cTimes3 := collection.Times(4, func(i int) Point {
	return Point{X: i, Y: i * i}
})
collection.Dump(cTimes3)
// #[]main.Point [
//	0 => #main.Point {
//		+X => 1 #int
//		+Y => 1 #int
//	}
//	1 => #main.Point {
//		+X => 2 #int
//		+Y => 4 #int
//	}
//	2 => #main.Point {
//		+X => 3 #int
//		+Y => 9 #int
//	}
//	3 => #main.Point {
//		+X => 4 #int
//		+Y => 16 #int
//	}
// ]
```

### <a id="transform"></a>Transform - mutable - chainable

Transform applies a same-type transformation in place and returns the same collection.

Transform mutates the receiver's backing slice. Use Clone() if you need isolation.

_Example: integers_

```go
c := collection.New([]int{1, 2, 3})

c.Transform(func(v int) int {
	return v * 10
})

collection.Dump(c)
// #[]int [
//   0 => 10 #int
//   1 => 20 #int
//   2 => 30 #int
// ]
```

_Example: strings_

```go
c2 := collection.New([]string{"apple", "banana", "cherry"})

upper := c2.Transform(func(s string) string {
	return strings.ToUpper(s)
})

collection.Dump(upper)
// #[]string [
//   0 => "APPLE" #string
//   1 => "BANANA" #string
//   2 => "CHERRY" #string
// ]
```

_Example: structs_

```go
type User struct {
	ID   int
	Name string
}

users := collection.New([]User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
})

updated := users.Transform(func(u User) User {
	u.Name = strings.ToUpper(u.Name)
	return u
})

collection.Dump(updated)
// #[]main.User [
//   0 => #main.User {
//     +ID   => 1 #int
//     +Name => "ALICE" #string
//   }
//   1 => #main.User {
//     +ID   => 2 #int
//     +Name => "BOB" #string
//   }
// ]
```

### <a id="trymap"></a>TryMap - immutable - terminal

TryMap applies fn in order and returns a new slice of results.
It stops at the first error and returns a nil slice. The error wraps
the callback error with the zero-based index of the failing element.

```go
fields := collection.New(strings.Split("42, 7, 19", ","))
ids, err := fields.Map(strings.TrimSpace).TryMap(strconv.Atoi)
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(ids)
// [42 7 19]
```

### <a id="zip"></a>Zip - immutable - terminal

Zip combines this collection with values element-wise into pairs.
The resulting length is the smaller of the two inputs.

```go
nums := collection.New([]int{1, 2, 3})
words := []string{"one", "two"}

out := nums.Zip(words)
collection.Dump(out)
// #[]collection.Pair[int,string] [
//   0 => #collection.Pair[int,string] {
//     +First  => 1 #int
//     +Second => "one" #string
//   }
//   1 => #collection.Pair[int,string] {
//     +First  => 2 #int
//     +Second => "two" #string
//   }
// ]
```

### <a id="zipwith"></a>ZipWith - immutable - chainable

ZipWith combines this collection with a slice using fn up to the shorter length.

```go
left := collection.New([]int{1, 2, 3})
right := collection.New([]int{10, 20})
sums := left.ZipWith(right, func(a, b int) int {
	return a + b
})
collection.Dump(sums)
// #[]int [
//   0 => 11 #int
//   1 => 22 #int
// ]
```
<!-- api:embed:end -->

## Development

Use `make test` for the root module, `make vet` for static checks, and `make generate` to refresh the generated README API reference. The `docs` and `examples` directories are separate Go modules and can be tested from their own directories when changed.
