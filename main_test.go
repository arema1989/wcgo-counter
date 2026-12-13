package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		input      string
		wantCode   int
		wantOutput string
	}{
		{name: "prints top words from stdin", args: []string{"--top", "2"}, input: "a a b c", wantCode: 0, wantOutput: "1. a"},
		{name: "json output", args: []string{"--json", "--top", "1"}, input: "x x y", wantCode: 0, wantOutput: "\"word\": \"x\""},
		{name: "min length filters short words", args: []string{"--min-len", "3"}, input: "ab abc abcd", wantCode: 0, wantOutput: "abcd"},
		{name: "rejects zero top", args: []string{"--top", "0"}, input: "a", wantCode: 2},
		{name: "rejects two files", args: []string{"a.txt", "b.txt"}, input: "", wantCode: 2},
		{name: "missing file", args: []string{"testdata/absent.txt"}, input: "", wantCode: 1},
		{name: "unknown flag", args: []string{"--nope"}, input: "", wantCode: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, strings.NewReader(tt.input), &stdout, &stderr)
			if code != tt.wantCode {
				t.Fatalf("run(%v) code = %d, want %d (stderr: %s)", tt.args, code, tt.wantCode, stderr.String())
			}
			if !strings.Contains(stdout.String(), tt.wantOutput) {
				t.Fatalf("run(%v) stdout = %q, want substring %q", tt.args, stdout.String(), tt.wantOutput)
			}
		})
	}
}
