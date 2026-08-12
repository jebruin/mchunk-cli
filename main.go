package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type record struct {
	Path    string `json:"path"`
	Heading string `json:"heading"`
	Level   int    `json:"level"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Text    string `json:"text"`
}

func main() {
	maxChars, paths, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)

	for _, root := range paths {
		info, err := os.Stat(root)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", root, err)
			os.Exit(1)
		}
		if !info.IsDir() {
			if err := emitFile(enc, root, maxChars); err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", root, err)
				os.Exit(1)
			}
			continue
		}
		err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			if !strings.EqualFold(filepath.Ext(path), ".md") {
				return nil
			}
			return emitFile(enc, path, maxChars)
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", root, err)
			os.Exit(1)
		}
	}
}

func parseArgs(args []string) (int, []string, error) {
	maxChars := 1500
	var paths []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--max-chars" || arg == "-max-chars":
			if i+1 >= len(args) {
				return 0, nil, fmt.Errorf("missing value for --max-chars")
			}
			i++
			value, err := strconv.Atoi(args[i])
			if err != nil {
				return 0, nil, fmt.Errorf("invalid --max-chars: %w", err)
			}
			maxChars = value
		case strings.HasPrefix(arg, "--max-chars="):
			value, err := strconv.Atoi(strings.TrimPrefix(arg, "--max-chars="))
			if err != nil {
				return 0, nil, fmt.Errorf("invalid --max-chars: %w", err)
			}
			maxChars = value
		case strings.HasPrefix(arg, "-"):
			return 0, nil, fmt.Errorf("unknown flag: %s", arg)
		default:
			paths = append(paths, arg)
		}
	}
	if maxChars < 100 {
		return 0, nil, fmt.Errorf("max-chars must be at least 100")
	}
	if len(paths) == 0 {
		return 0, nil, fmt.Errorf("usage: mchunk [--max-chars N] <file-or-dir>...")
	}
	return maxChars, paths, nil
}

func emitFile(enc *json.Encoder, path string, maxChars int) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	chunks := SplitDocument(string(data), maxChars)
	for _, chunk := range chunks {
		rec := record{
			Path:    filepath.ToSlash(path),
			Heading: chunk.Heading,
			Level:   chunk.Level,
			Start:   chunk.Start,
			End:     chunk.End,
			Text:    chunk.Text,
		}
		if err := enc.Encode(rec); err != nil {
			return err
		}
	}
	return nil
}
