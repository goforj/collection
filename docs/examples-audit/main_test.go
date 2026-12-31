package main

import (
	"slices"
	"testing"
)

// TestPrintOutputBlock checks plain text across lines and both block boundaries.
func TestPrintOutputBlock(t *testing.T) {
	src := []byte(`fmt.Println("Alice\nBob")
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
`)
	want := []string{"Alice", "Bob", "first", "", "last", "done"}
	if got := extractExpectedOutput(src); !slices.Equal(got, want) {
		t.Errorf("output = %q, want %q", got, want)
	}
}
