package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name          string
		text          string
		minLen        int
		caseSensitive bool
		want          []string
	}{
		{name: "punctuation separates words", text: "One, two. Three!", minLen: 1, want: []string{"one", "two", "three"}},
		{name: "keeps inner apostrophes", text: "don't stop", minLen: 1, want: []string{"don't", "stop"}},
		{name: "trims outer apostrophes", text: "'quoted' word", minLen: 1, want: []string{"quoted", "word"}},
		{name: "drops short words", text: "a bb ccc", minLen: 2, want: []string{"bb", "ccc"}},
		{name: "case sensitive keeps casing", text: "Go go GO", minLen: 1, caseSensitive: true, want: []string{"Go", "go", "GO"}},
		{name: "blank text yields no tokens", text: "   ", minLen: 1, want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Tokenize(tt.text, tt.minLen, tt.caseSensitive)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Tokenize(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}

func TestCountWords(t *testing.T) {
	tests := []struct {
		name   string
		tokens []string
		want   map[string]int
	}{
		{name: "counts repeats", tokens: []string{"a", "b", "a"}, want: map[string]int{"a": 2, "b": 1}},
		{name: "no tokens", tokens: nil, want: map[string]int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CountWords(tt.tokens)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("CountWords(%v) = %v, want %v", tt.tokens, got, tt.want)
			}
		})
	}
}

func TestTopN(t *testing.T) {
	tests := []struct {
		name   string
		counts map[string]int
		n      int
		want   []Count
	}{
		{name: "orders by count", counts: map[string]int{"a": 3, "b": 1}, n: 2, want: []Count{{Word: "a", Count: 3}, {Word: "b", Count: 1}}},
		{name: "ties break alphabetically", counts: map[string]int{"z": 2, "a": 2}, n: 2, want: []Count{{Word: "a", Count: 2}, {Word: "z", Count: 2}}},
		{name: "n larger than map", counts: map[string]int{"a": 1}, n: 5, want: []Count{{Word: "a", Count: 1}}},
		{name: "zero n returns nothing", counts: map[string]int{"a": 1}, n: 0, want: []Count{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TopN(tt.counts, tt.n)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("TopN(%v, %d) = %v, want %v", tt.counts, tt.n, got, tt.want)
			}
		})
	}
}

func TestCountReader(t *testing.T) {
	got, err := CountReader(strings.NewReader("b a b c"), Options{Top: 2, MinLen: 1})
	if err != nil {
		t.Fatalf("CountReader returned error: %v", err)
	}
	want := []Count{{Word: "b", Count: 2}, {Word: "a", Count: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CountReader = %v, want %v", got, want)
	}
}
