package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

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
