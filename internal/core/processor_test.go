package core

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestDetectDominantDeterministic guards against the previous behaviour where
// file attribution and tie-breaking depended on random Go map iteration order,
// which could flip the detected type between runs.
func TestDetectDominantDeterministic(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 2; i++ {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("a%d.js", i)), []byte("x"), 0o644)
	}
	for i := 0; i < 2; i++ {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("b%d.ts", i)), []byte("x"), 0o644)
	}
	for i := 0; i < 4; i++ {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("c%d.json", i)), []byte("x"), 0o644)
	}

	first, err := DetectDominantType(dir, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if first != "json" {
		t.Fatalf("expected dominant type json (json files count toward the json preset), got %q", first)
	}
	for i := 0; i < 20; i++ {
		got, err := DetectDominantType(dir, true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != first {
			t.Fatalf("detection is non-deterministic: got %q, want %q", got, first)
		}
	}
}

// TestIsIgnoredFile verifies the generated/lock file filtering used by the
// 'all' subcommand: exact lock file names and generated-file suffixes.
func TestIsIgnoredFile(t *testing.T) {
	ignored := []string{
		"package-lock.json",
		"yarn.lock",
		"go.sum",
		"Cargo.lock",
		"app.min.js",
		"styles.min.css",
		"bundle.js.map",
		"tsconfig.tsbuildinfo",
	}
	for _, name := range ignored {
		if !isIgnoredFile(name) {
			t.Errorf("expected %q to be ignored", name)
		}
	}

	kept := []string{
		"main.go",
		"go.mod",
		"app.js",
		"app.ts",
		"config.json",
		"README.md",
		"package.json",
		"not-a-lock.txt",
	}
	for _, name := range kept {
		if isIgnoredFile(name) {
			t.Errorf("expected %q to NOT be ignored", name)
		}
	}
}

// TestProcessDirectoryAllIgnoreGenerated verifies the generated-file filter
// is applied by default and disabled via the option.
func TestProcessDirectoryAllIgnoreGenerated(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"main.go":         "package main",
		"package-lock.json": "{}",
		"app.min.js":      "console.log(1)",
	}
	for name, content := range files {
		os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
	}

	out := filepath.Join(dir, "out.txt")

	if err := ProcessDirectoryAll(dir, out, Options{UseIgnoreDirs: true, IgnoreGenerated: true}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, _ := os.ReadFile(out)
	if !contains(t, string(got), "package main") {
		t.Errorf("expected main.go content in output")
	}
	if contains(t, string(got), "package-lock.json") {
		t.Errorf("expected package-lock.json to be filtered out")
	}
	if contains(t, string(got), "app.min.js") {
		t.Errorf("expected app.min.js to be filtered out")
	}

	if err := ProcessDirectoryAll(dir, out, Options{UseIgnoreDirs: true, IgnoreGenerated: false}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, _ = os.ReadFile(out)
	if !contains(t, string(got), "app.min.js") {
		t.Errorf("expected app.min.js to be included when IgnoreGenerated is disabled")
	}
}

func contains(t *testing.T, haystack, needle string) bool {
	t.Helper()
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
