package lox

import (
	"bytes"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestScanTokens(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []Token
	}{
		{
			name:  "one simple statement",
			input: `print "hello world"`,
			want: []Token{
				{
					TokenType: Print,
					Lexeme:    "print",
					Line:      0,
				},
				{
					TokenType: String,
					Lexeme:    `"hello world"`,
					Literal:   "hello world",
					Line:      0,
				},
			},
		},
		{
			name:  "defining a string variable",
			input: `var language = "lox"`,
			want: []Token{
				{
					TokenType: Var,
					Lexeme:    "var",
					Line:      0,
				},
				{
					TokenType: Identifier,
					Lexeme:    "language",
					Literal:   nil,
					Line:      0,
				},
				{
					TokenType: Equal,
					Lexeme:    "=",
					Literal:   nil,
					Line:      0,
				},
				{
					TokenType: String,
					Lexeme:    `"lox"`,
					Literal:   "lox",
					Line:      0,
				},
			},
		},
		{
			name:  "defining a integer variable",
			input: `var languages = 2`,
			want: []Token{
				{
					TokenType: Var,
					Lexeme:    "var",
					Line:      0,
				},
				{
					TokenType: Identifier,
					Lexeme:    "languages",
					Literal:   nil,
					Line:      0,
				},
				{
					TokenType: Equal,
					Lexeme:    "=",
					Literal:   nil,
					Line:      0,
				},
				{
					TokenType: Number,
					Lexeme:    `2`,
					Literal:   float64(2),
					Line:      0,
				},
			},
		},
		{
			name:  "defining a float variable",
			input: `var change = 2.5`,
			want: []Token{
				{
					TokenType: Var,
					Lexeme:    "var",
					Line:      0,
				},
				{
					TokenType: Identifier,
					Lexeme:    "change",
					Literal:   nil,
					Line:      0,
				},
				{
					TokenType: Equal,
					Lexeme:    "=",
					Literal:   nil,
					Line:      0,
				},
				{
					TokenType: Number,
					Lexeme:    `2.5`,
					Literal:   float64(2.5),
					Line:      0,
				},
			},
		},
	}
	for _, c := range cases {
		buf := bytes.Buffer{}
		scanner := Scanner{
			source: c.input,
			errW:   &buf,
		}
		got := scanner.scanTokens()
		if diff := cmp.Diff(c.want, got); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	}
}
