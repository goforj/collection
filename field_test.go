package collection_test

import (
	"slices"
	"strings"
	"testing"

	"goforj.dev/collection/v4"
)

// member includes a slice so the tests cannot rely on comparing entire records.
type member struct {
	name string
	team string
	tags []string
}

// teamKey normalizes team names for grouping.
func (m member) teamKey() string { return strings.ToLower(m.team) }

// TestBy checks that the same selector can be called, passed to generic methods
// and used to build predicates on a domain slice.
func TestBy(t *testing.T) {
	type members = collection.Slice[member]
	raw := []member{
		{name: "Ada", team: "Ops"},
		{name: "Lin", team: "Sales"},
		{name: "Sam", team: "OPS"},
	}
	var users members = raw
	team := collection.By(member.teamKey)
	name := collection.By(func(m member) string { return m.name })
	if team(users[0]) != "ops" || users.CountBy(team)["ops"] != 2 {
		t.Fatal("selector should normalize both Ops spellings")
	}
	if got := users.GroupBy(team)["ops"]; len(got) != 2 || got[1].name != "Sam" {
		t.Fatalf("Ops group = %v", got)
	}
	if got := users.Filter(team.Is("ops")).Map(name); !slices.Equal(got, []string{"Ada", "Sam"}) {
		t.Fatalf("Ops names = %v", got)
	}
	if got := users.UniqueBy(team).Map(name); !slices.Equal(got, []string{"Ada", "Lin"}) {
		t.Fatalf("first members = %v", got)
	}
	if m, ok := users.FirstWhere(team.IsNot("ops")); !ok || m.name != "Lin" {
		t.Fatalf("first outside Ops = %v, %v", m, ok)
	}
}

// TestFieldMembership checks that saved predicates keep a snapshot of their choices.
func TestFieldMembership(t *testing.T) {
	type id int
	key := collection.By(func(v id) id { return v })
	values := collection.Slice[id]{0, 1, 2, 3}
	choices := []id{0, 2, 2}
	in, out := key.In(choices...), key.NotIn(choices...)
	choices[0] = 1
	if got := values.Filter(in); !slices.Equal(got, []id{0, 2}) {
		t.Fatalf("In = %v", got)
	}
	if got := values.Filter(out); !slices.Equal(got, []id{1, 3}) {
		t.Fatalf("NotIn = %v", got)
	}
	if values.Any(key.In()) || !values.All(key.NotIn()) {
		t.Fatal("empty choices should match nothing with In and everything with NotIn")
	}
}

// TestFieldWhere verifies that custom tests see the selected value and stop with the caller.
func TestFieldWhere(t *testing.T) {
	users := collection.Slice[*member]{{name: "Ada"}, {name: "Lin"}, {name: "Sam"}}
	var reads, tests int
	name := collection.By(func(m *member) string {
		reads++
		return m.name
	})
	match := name.Where(func(s string) bool {
		tests++
		return strings.HasPrefix(s, "L")
	})
	got, ok := users.FirstWhere(match)
	if !ok || got != users[1] || reads != 2 || tests != 2 {
		t.Fatalf("got %v, %v after %d reads and %d tests", got, ok, reads, tests)
	}
}

// TestFieldBoolean checks direct predicate use without comparing against true.
func TestFieldBoolean(t *testing.T) {
	tagged := collection.By(func(m member) bool { return len(m.tags) > 0 })
	users := collection.Slice[member]{{name: "Ada"}, {name: "Lin", tags: []string{"on-call"}}}
	if got, ok := users.FirstWhere(tagged); !ok || got.name != "Lin" {
		t.Fatalf("first tagged member = %v, %v", got, ok)
	}
}
