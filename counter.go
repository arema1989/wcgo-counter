package main

import (
	"io"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Options holds the knobs that control tokenizing and ranking.
type Options struct {
	Top           int
	MinLen        int
	CaseSensitive bool
}

// Count pairs a single word with the number of times it occurred.
type Count struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

// Tokenize splits text into words. A word is a run of letters, digits and
// inner apostrophes; every other rune acts as a separator. Leading and
// trailing apostrophes are trimmed before the minimum length check.
func Tokenize(text string, minLen int, caseSensitive bool) []string {
	tokens := make([]string, 0, 32)
	var current strings.Builder

	flush := func() {
		if current.Len() == 0 {
			return
		}
		word := strings.Trim(current.String(), "'")
		current.Reset()
		if word == "" {
			return
		}
		if !caseSensitive {
			word = strings.ToLower(word)
		}
		if utf8.RuneCountInString(word) < minLen {
			return
		}
		tokens = append(tokens, word)
	}

	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' {
			current.WriteRune(r)
			continue
		}
		flush()
	}
	flush()
	return tokens
}

// CountWords tallies how often each token appears.
func CountWords(tokens []string) map[string]int {
	counts := make(map[string]int, len(tokens))
	for _, token := range tokens {
		counts[token]++
	}
	return counts
}

// TopN returns the n most frequent words, highest count first and ties
// broken alphabetically so repeated runs print the same table.
func TopN(counts map[string]int, n int) []Count {
	ranked := make([]Count, 0, len(counts))
	for word, count := range counts {
		ranked = append(ranked, Count{Word: word, Count: count})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].Count != ranked[j].Count {
			return ranked[i].Count > ranked[j].Count
		}
		return ranked[i].Word < ranked[j].Word
	})
	if n < 0 {
		n = 0
	}
	if n < len(ranked) {
		ranked = ranked[:n]
	}
	return ranked
}

// CountReader reads all of r, tokenizes it and returns the top words.
func CountReader(r io.Reader, opts Options) ([]Count, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	tokens := Tokenize(string(data), opts.MinLen, opts.CaseSensitive)
	return TopN(CountWords(tokens), opts.Top), nil
}
