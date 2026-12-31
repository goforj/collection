//go:build ignore
// +build ignore

// Package main demonstrates the employee directory in the Collection README.
package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"goforj.dev/collection/v4"
)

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

// main uses one directory for every example so the results can be compared.
func main() {
	users := Users{
		{ID: 1, Name: "Alice", Team: "Engineering", Salary: 120000, Active: true},
		{ID: 2, Name: "Bob", Team: "Sales", Salary: 85000, Active: true},
		{ID: 3, Name: "Charlie", Team: "Engineering", Salary: 140000, Active: false},
		{ID: 4, Name: "Diana", Team: "Operations", Salary: 110000, Active: true},
	}

	ID := collection.By(func(u User) int { return u.ID })
	Name := collection.OrderedBy(func(u User) string { return u.Name })
	Team := collection.OrderedBy(func(u User) string { return u.Team })
	Salary := collection.OrderedBy(func(u User) int { return u.Salary })

	engineers := users.
		Filter(Team.Is("Engineering")).
		SortBy(Salary.Desc()).
		Map(Name)
	fmt.Println(engineers)
	// [Charlie Alice]

	fmt.Println(len(users), users[0].Name)
	// 4 Alice
	fmt.Println(users.Filter(User.IsActive).Map(Name))
	// [Alice Bob Diana]
	fmt.Println(users.Filter(Salary.Gte(100_000)).Map(Name))
	// [Alice Charlie Diana]

	eligible := Team.In("Engineering", "Operations").And(User.IsActive)
	fmt.Println(users.Filter(eligible).Map(Name))
	// [Alice Diana]
	fmt.Println(users.Filter(eligible.Not()).Map(Name))
	// [Bob Charlie]
	fmt.Println(users.Any(eligible), users.All(eligible))
	// true false

	fmt.Println(eligible(users[0]))
	// true
	fmt.Println(slices.IndexFunc(users, eligible))
	// 0

	reviewers := Team.Is("Sales").Or(Salary.Gte(130_000))
	fmt.Println(users.Filter(reviewers).Map(Name))
	// [Bob Charlie]

	fmt.Println(users.Clone().SortBy(Salary.Desc()).Map(Name))
	// [Charlie Alice Diana Bob]
	fmt.Println(users.Clone().SortBy(Team.Asc(), Salary.Asc()).Map(Name))
	// [Alice Charlie Diana Bob]
	fmt.Println(users.Map(Name))
	// [Alice Bob Charlie Diana]

	fmt.Println(users.CountBy(Team))
	// map[Engineering:2 Operations:1 Sales:1]
	fmt.Println(collection.Sum(users.Map(Salary)))
	// 455000
	fmt.Println(collection.Avg(users.Map(Salary)))
	// 113750

	byID := users.KeyBy(ID)
	fmt.Println(byID[2].Name)
	// Bob
	fmt.Println(byID.Only(4, 99, 1, 4).Map(Name))
	// [Diana Alice Diana]
	names := map[int]string{1: "Alice", 2: "Bob"}
	fmt.Println(collection.New([]int{2, 99, 1}).FilterMap(collection.Lookup(names)))
	// [Bob Alice]

	lines := collection.New([]string{"4 2", "3 1 99"})
	ids, err := lines.FlatMap(strings.Fields).TryMap(strconv.Atoi)
	fmt.Println(ids, err)
	// [4 2 3 1 99] <nil>
	if err != nil {
		return
	}

	roster := byID.Only(ids...).
		Filter(eligible).
		SortBy(Team.Asc(), Salary.Desc())
	fmt.Println(roster.Map(Name))
	// [Alice Diana]

	invalid, err := collection.New([]string{"42", "oops", "99"}).TryMap(strconv.Atoi)
	fmt.Println(invalid == nil)
	// true
	fmt.Println(err)
	// collection.TryMap: index 1: strconv.Atoi: parsing "oops": invalid syntax
}
