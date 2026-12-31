package main

import (
	"slices"
	"testing"
)

// TestPrintOutputBlock checks plain text across lines and both block boundaries.
func TestPrintOutputBlock(t *testing.T) {
	src := []byte(`package main
func main() {
fmt.Println("Alice\nBob")
// Alice
// Bob

// Explanatory prose.
fmt.Printf("%s\n\n%s\n", a, b)
// first
//
// last
work()
// More prose.
fmt.Print("done")
// done
fmt.Printf(
    "%s\n%s\n",
    strings.TrimSpace(" Alice "),
    "Bob",
)
// Alice
// Bob
}
`)
	want := []string{"Alice", "Bob", "first", "", "last", "done", "Alice", "Bob"}
	got, err := extractExpectedOutput(src)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("output = %q, want %q", got, want)
	}
}

// TestMalformedExample ensures broken source cannot silently skip the output audit.
func TestMalformedExample(t *testing.T) {
	if _, err := extractExpectedOutput([]byte("package main\nfunc main(")); err == nil {
		t.Fatal("expected parse error")
	}
}
