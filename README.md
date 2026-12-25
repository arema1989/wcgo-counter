# wcgo-counter

Counts unique words in a text file and prints the most frequent ones. The
implementation uses only the Go standard library, so the module builds
without any network access.

## Quick start

```sh
go run . notes.txt --top 10
```

Build the binary and run the tests:

```sh
go build -o wcgo .
go test ./...
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--top N` | `10` | Print at most N words, highest count first. |
| `--min-len N` | `1` | Ignore words shorter than N runes. |
| `--case-sensitive` | `false` | Keep the original casing instead of lowercasing. |
| `--json` | `false` | Emit a JSON array instead of a table. |

The single positional argument is an optional file path. With no argument,
or with `-`, the tool reads standard input.

## Sample input

`notes.txt`:

```text
The audit checked the logs. The logs were clean and audit passed.
```

```sh
wcgo notes.txt --top 3
```

```text
 1. the                  3
 2. audit                2
 3. logs                 2
```

Equal counts are ordered alphabetically, so the table is stable across runs.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | The table or JSON was printed. |
| `1` | The input file could not be read. |
| `2` | A flag or argument was rejected. |

## Known limits

The whole input is read into memory before counting, so very large files are
bounded by available RAM. An apostrophe counts as a word character, which
keeps contractions such as `don't` together.

## Development and tests

The tests are table-driven and rely on the `testing` package only:

```sh
go vet ./...
go test ./...
```

Source: https://github.com/arema1989/wcgo-counter
