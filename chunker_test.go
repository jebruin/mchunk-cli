package main

import (
	"strings"
	"testing"
)

func TestSplitByHeadings(t *testing.T) {
	md := "# Intro\nalpha\n\n## Setup\nbeta\n"
	chunks := SplitDocument(md, 200)
	if len(chunks) != 2 {
		t.Fatalf("got %d chunks, want 2", len(chunks))
	}
	if chunks[0].Heading != "Intro" || chunks[0].Level != 1 {
		t.Fatalf("first chunk heading = %q level %d", chunks[0].Heading, chunks[0].Level)
	}
	if chunks[1].Heading != "Setup" || chunks[1].Level != 2 {
		t.Fatalf("second chunk heading = %q level %d", chunks[1].Heading, chunks[1].Level)
	}
	want := strings.Index(md, "## Setup")
	if chunks[1].Start != want {
		t.Fatalf("second chunk start = %d, want %d", chunks[1].Start, want)
	}
}

func TestSplitOversizedSection(t *testing.T) {
	md := "# Long\n" + strings.Repeat("word ", 200)
	chunks := SplitDocument(md, 100)
	if len(chunks) < 2 {
		t.Fatalf("got %d chunks, want at least 2", len(chunks))
	}
	for i, chunk := range chunks {
		if len(chunk.Text) > 100 {
			t.Fatalf("chunk %d has %d bytes", i, len(chunk.Text))
		}
	}
}

func TestNoHeadings(t *testing.T) {
	md := "plain text\n\nsecond paragraph\n"
	chunks := SplitDocument(md, 200)
	if len(chunks) != 1 {
		t.Fatalf("got %d chunks, want 1", len(chunks))
	}
	if chunks[0].Heading != "" || chunks[0].Level != 0 {
		t.Fatalf("unexpected heading %q level %d", chunks[0].Heading, chunks[0].Level)
	}
	if chunks[0].End != len(md) {
		t.Fatalf("end = %d, want %d", chunks[0].End, len(md))
	}
}
