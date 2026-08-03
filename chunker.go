package main

import (
	"regexp"
	"strings"
)

// Chunk is one Markdown section or part of an oversized section.
type Chunk struct {
	Heading string `json:"heading"`
	Level   int    `json:"level"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Text    string `json:"text"`
}

var headingPattern = regexp.MustCompile(`(?m)^(#{1,6})[ \t]+(.+?)[ \t]*$`)

// SplitDocument cuts markdown at heading boundaries and then breaks sections
// that exceed maxChars at paragraph or line boundaries.
func SplitDocument(markdown string, maxChars int) []Chunk {
	if markdown == "" {
		return nil
	}
	if maxChars < 1 {
		maxChars = 1500
	}
	matches := headingPattern.FindAllStringSubmatchIndex(markdown, -1)
	if len(matches) == 0 {
		return splitSection(markdown, 0, len(markdown), "", 0, maxChars)
	}
	var chunks []Chunk
	if matches[0][0] > 0 {
		chunks = append(chunks, splitSection(markdown, 0, matches[0][0], "", 0, maxChars)...)
	}
	for i, match := range matches {
		start := match[0]
		end := len(markdown)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		level := match[3] - match[2]
		heading := strings.TrimSpace(markdown[match[4]:match[5]])
		chunks = append(chunks, splitSection(markdown, start, end, heading, level, maxChars)...)
	}
	return chunks
}

func splitSection(markdown string, start, end int, heading string, level, maxChars int) []Chunk {
	if start >= end {
		return nil
	}
	var chunks []Chunk
	for start < end {
		if end-start <= maxChars {
			chunks = append(chunks, Chunk{
				Heading: heading,
				Level:   level,
				Start:   start,
				End:     end,
				Text:    markdown[start:end],
			})
			break
		}
		limit := start + maxChars
		window := markdown[start:limit]
		cut := strings.LastIndex(window, "\n\n")
		sep := 2
		if cut < 1 {
			cut = strings.LastIndex(window, "\n")
			sep = 1
		}
		if cut < 1 {
			cut = limit - start
			sep = 0
		}
		chunkEnd := start + cut
		if chunkEnd <= start {
			chunkEnd = limit
		}
		chunks = append(chunks, Chunk{
			Heading: heading,
			Level:   level,
			Start:   start,
			End:     chunkEnd,
			Text:    markdown[start:chunkEnd],
		})
		next := chunkEnd + sep
		if next <= start {
			next = limit
		}
		start = next
	}
	return chunks
}
