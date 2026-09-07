# mchunk-cli

`mchunk-cli` scans Markdown files and emits one JSON object per chunk. Sections follow heading boundaries; long sections are split at paragraph or line breaks so each chunk stays under `--max-chars`.

## Quick start

```sh
git clone https://github.com/jebruin/mchunk-cli
cd mchunk-cli
go run . docs/ --max-chars 1500
```

Build a binary when you need to run it outside the module:

```sh
go build -o mchunk .
./mchunk docs/ --max-chars 800
```

## Sample output

```json
{"path":"docs/ssh-configs.md","heading":"Host blocks","level":2,"start":184,"end":932,"text":"## Host blocks ..."}
{"path":"docs/ssh-configs.md","heading":"Match blocks","level":2,"start":932,"end":1508,"text":"## Match blocks ..."}
```

## How it works

The parser finds ATX headings (`#` through `######`) with their byte offsets. Each heading starts a new chunk that continues until the next heading. If a section is larger than `--max-chars`, the splitter looks backward for a blank line, then a single newline, then falls back to a hard cut.

Offsets are byte positions in the original file, so they can be used with editors or downstream highlighters. A document without headings becomes one chunk, or several chunks when it is too large.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--max-chars` | `1500` | Upper bound for chunk text. Values below `100` exit with status 2. |

The command accepts files and directories. Directories are walked recursively; only `.md` files are processed.

## Output format

Each line is a JSON object with these fields:

- `path`: path as supplied on the command line, using forward slashes.
- `heading`: heading text, or an empty string for text before the first heading.
- `level`: heading level from 1 to 6, or 0 for untitled text.
- `start`, `end`: byte offsets into the source file.
- `text`: chunk body, including the heading line for the first chunk in a section.

## Development

```sh
go test ./...
go vet ./...
```

Tests cover heading boundaries, untitled documents, and oversized sections. The module uses only the Go standard library.

## Limitations

Setext headings (`===` and `---`) are not recognized. Fenced code blocks are split like ordinary text, so a fence may land across two chunks when a section is very large. The tool does not rewrite files or manage an index.
