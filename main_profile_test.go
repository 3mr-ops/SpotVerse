package main

import (
	"path/filepath"
	"testing"
)

// A reusing official release and its relaunch must select the same existing
// isolated profile directory, never make a second nested account directory.
func TestPreviewDataRootIdempotent(t *testing.T) {
	root := t.TempDir()
	first, err := previewDataRoot(root)
	if err != nil || first != filepath.Join(root, "SpotVersePreview") {
		t.Fatalf("first %q %v", first, err)
	}
	next, err := previewDataRoot(first)
	if err != nil || next != first {
		t.Fatalf("relaunch %q %v", next, err)
	}
	if _, err := previewDataRoot("relative"); err == nil {
		t.Fatal("relative location accepted")
	}
}
