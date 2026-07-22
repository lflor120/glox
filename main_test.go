package main

import (
	"bytes"
	"strings"
	"testing"
)

// this will change since right now we are just printing out tokens
func TestRun(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "simple print statement",
			input: `print "hello world"`,
			// not crazy about using the backticks here since the string indenetation would
			// be flushed to the left
			want: strings.Join([]string{
				`Token type: Print Lexeme: print Literal: <nil>`,
				`Token type: String Lexeme: "hello world" Literal: hello world`,
				"",
			}, "\n"),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			buf := bytes.Buffer{}
			errBuff := bytes.Buffer{}
			run(&buf, &errBuff, c.input)
			got := buf.String()
			if got != c.want {
				t.Errorf("got %q want %q", got, c.want)
			}
		})
	}
}
