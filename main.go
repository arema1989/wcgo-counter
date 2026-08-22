package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

const usageText = `Usage: wcgo [flags] [file]

Count unique words and print the most frequent ones. Reads standard input
when no file is given or when the file is "-".

Examples:
  wcgo notes.txt --top 10
  cat notes.txt | wcgo --top 5 --json

Flags:
`

// run executes the command and returns the process exit code.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("wcgo", flag.ContinueOnError)
	fs.SetOutput(stderr)
	top := fs.Int("top", 10, "number of words to print")
	minLen := fs.Int("min-len", 1, "minimum word length in runes")
	caseSensitive := fs.Bool("case-sensitive", false, "keep the original casing")
	asJSON := fs.Bool("json", false, "print a JSON array instead of a table")
	fs.Usage = func() {
		fmt.Fprint(stderr, usageText)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *top < 1 {
		fmt.Fprintln(stderr, "wcgo: --top must be at least 1")
		return 2
	}
	if *minLen < 1 {
		fmt.Fprintln(stderr, "wcgo: --min-len must be at least 1")
		return 2
	}

	rest := fs.Args()
	if len(rest) > 1 {
		fmt.Fprintln(stderr, "wcgo: expected at most one file argument")
		return 2
	}

	reader := stdin
	if len(rest) == 1 && rest[0] != "-" {
		file, err := os.Open(rest[0])
		if err != nil {
			fmt.Fprintf(stderr, "wcgo: %v\n", err)
			return 1
		}
		defer file.Close()
		reader = file
	}

	opts := Options{Top: *top, MinLen: *minLen, CaseSensitive: *caseSensitive}
	ranked, err := CountReader(reader, opts)
	if err != nil {
		fmt.Fprintf(stderr, "wcgo: %v\n", err)
		return 1
	}

	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(ranked); err != nil {
			fmt.Fprintf(stderr, "wcgo: %v\n", err)
			return 1
		}
		return 0
	}

	for i, item := range ranked {
		fmt.Fprintf(stdout, "%2d. %-20s %d\n", i+1, item.Word, item.Count)
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
