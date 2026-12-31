package examples

import (
	"os"
	"strings"
	"testing"
)

// TestDirectoryGuide keeps the README snippets tied to the executable output audit.
func TestDirectoryGuide(t *testing.T) {
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("domain/main.go")
	if err != nil {
		t.Fatal(err)
	}
	_, guide, ok := strings.Cut(string(readme), "## Quick start")
	if !ok {
		t.Fatal("missing quick start")
	}
	guide, _, ok = strings.Cut(guide, "## Features")
	if !ok {
		t.Fatal("missing features section")
	}
	example := strings.ReplaceAll(string(source), "\n\t", "\n")
	blocks := strings.Split(guide, "```go\n")[1:]
	if len(blocks) == 0 {
		t.Fatal("missing directory examples")
	}
	for _, block := range blocks {
		code, _, closed := strings.Cut(block, "\n```")
		if !closed || (!strings.Contains(example, code) && !strings.Contains(string(source), code)) {
			t.Errorf("snippet missing from domain/main.go:\n%s", code)
		}
	}
}

// TestSelectorExamplePaths keeps published URLs tied to their original operations.
func TestSelectorExamplePaths(t *testing.T) {
	for _, method := range []string{"Is", "IsNot", "In", "NotIn", "Where"} {
		path := strings.ToLower(method) + "/main.go"
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(src), "collection.By(") || !strings.Contains(string(src), "."+method+"(") {
			t.Errorf("%s should demonstrate Field.%s", path, method)
		}
	}
}
