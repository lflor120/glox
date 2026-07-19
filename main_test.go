package main

import (
	"bytes"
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
			name:  "simple stream of input",
			input: "hello world",
			want:  "hello\nworld\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			buf := bytes.Buffer{}
			run(&buf, c.input)
			got := buf.String()
			if got != c.want {
				t.Errorf("got %q want %q", got, c.want)
			}
		})
	}
}
