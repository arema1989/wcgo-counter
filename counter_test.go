package main

import (
	"reflect"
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
