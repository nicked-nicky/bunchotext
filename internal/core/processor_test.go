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

	first, err := DetectDominantType(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if first != "json" {
		t.Fatalf("expected dominant type json (json files count toward the json preset), got %q", first)
	}
	for i := 0; i < 20; i++ {
		got, err := DetectDominantType(dir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != first {
			t.Fatalf("detection is non-deterministic: got %q, want %q", got, first)
		}
	}
}
