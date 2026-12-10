package main

import "testing"

func TestEmptyDocument(t *testing.T) {
	if chunks := SplitDocument("", 100); len(chunks) != 0 {
		t.Fatalf("got %d chunks, want 0", len(chunks))
	}
}

func TestUnheadedOffsets(t *testing.T) {
	md := "alpha\n\nbeta\n"
	chunks := SplitDocument(md, 100)
	if len(chunks) != 1 {
		t.Fatalf("got %d chunks, want 1", len(chunks))
	}
	if chunks[0].Start != 0 || chunks[0].End != len(md) {
		t.Fatalf("offsets = %d..%d, want 0..%d", chunks[0].Start, chunks[0].End, len(md))
	}
}

func TestParseArgsFlagAfterPath(t *testing.T) {
	maxChars, paths, err := parseArgs([]string{"docs/", "--max-chars", "800"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if maxChars != 800 {
		t.Fatalf("maxChars = %d, want 800", maxChars)
	}
	if len(paths) != 1 || paths[0] != "docs/" {
		t.Fatalf("paths = %v, want [docs/]", paths)
	}
}
