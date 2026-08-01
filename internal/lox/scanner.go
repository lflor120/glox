package lox

import (
	"fmt"
	"io"
	"strconv"
)

type Scanner struct {
	// full source code
	source string
	// all the tokens in the above source code
	tokens []Token
	// the first character of lexeme being scanned
	start int
	// the current character of the lexeme that is being scanned
	current int
	// the line in which we are at within the entire source
	line    int
	stdErr  io.Writer
}

func NewScanner(source string, stdErr io.Writer) *Scanner {
	return &Scanner{
		source: source,
		stdErr: stdErr,
	}
}

func (s *Scanner) ScanTokens() []Token {
	for !s.isAtEnd() {
		s.start = s.current
		s.scanToken()
	}
	return s.tokens
}

func (s *Scanner) scanToken() {
	c := s.advance()
	switch c {
	case '(':
		s.addToken(LeftParen, nil)
	case ')':
		s.addToken(RightParen, nil)
	case '{':
		s.addToken(LeftBrace, nil)
	case '}':
		s.addToken(RightBrace, nil)
	case ',':
		s.addToken(Comma, nil)
	case '.':
		s.addToken(Dot, nil)
	case '-':
		s.addToken(Minus, nil)
	case '+':
		s.addToken(Plus, nil)
	case ';':
		s.addToken(Semicolon, nil)
	case '*':
		s.addToken(Star, nil)

	// double char case
	case '!':
		if s.match('=') {
			s.addToken(BangEqual, nil)
		} else {
			s.addToken(Bang, nil)
		}
	case '=':
		if s.match('=') {
			s.addToken(EqualEqual, nil)
		} else {
			s.addToken(Equal, nil)
		}
	case '<':
		if s.match('=') {
			s.addToken(LessEqual, nil)
		} else {
			s.addToken(Less, nil)
		}
	case '>':
		if s.match('=') {
			s.addToken(GreaterEqual, nil)
		} else {
			s.addToken(Greater, nil)
		}

	// ignore comments
	case '/':
		if s.match('/') {
			for s.peek() != '\n' && !s.isAtEnd() {
				s.advance()
			}
		} else {
			s.addToken(Slash, nil)
		}

	// ignore whitespace
	case '\t':
	case ' ':
	case '\r':

	// new lines are a special case because we increment line
	case '\n':
		s.line++

	// string literal
	case '"':
		s.string()

	default:
		if s.isDigit(c) {
			s.number()
		} else if s.isAlpha(c) {
			s.identifier()
		} else {
			s.error(s.line, "Unexpected error.")
		}
	}
}

// parses out the lexeme from start:current
// and adds a token with parsed lexeme and passed token type
func (s *Scanner) addToken(t TokenType, lit any) {
	lex := s.source[s.start:s.current]
	s.tokens = append(s.tokens, Token{
		TokenType: t,
		Lexeme:    lex,
		Literal:   lit,
		Line:      s.line,
	})
}

// returns the current character and increments our s.current to the next char
func (s *Scanner) advance() rune {
	curr := rune(s.source[s.current])
	s.current++
	return curr
}

func (s *Scanner) isAtEnd() bool {
	return s.current >= len(s.source)
}

func (s *Scanner) error(line int, msg string) {
	stdErr := fmt.Sprintf("line %d: %s", line, msg)
	s.stdErr.Write([]byte(stdErr))
}

// checks if the "next" character is equal to expected. If so
// we return true and increment our current marker
func (s *Scanner) match(expected rune) bool {
	if s.isAtEnd() {
		return false
	}
	if rune(s.source[s.current]) != expected {
		return false
	}
	s.current++
	return true
}

// get the "next" character but do not increment s.current
func (s *Scanner) peek() rune {
	if s.isAtEnd() {
		return 0
	}
	return rune(s.source[s.current])
}

// loops through source until we reach the closing " symbol
func (s *Scanner) string() {
	// loop until the next character is "
	for s.peek() != '"' && !s.isAtEnd() {
		if s.peek() == '\n' {
			s.line++
		}
		s.advance()
	}

	if s.isAtEnd() {
		s.error(s.line, "unterminated string.")
		return
	}

	s.advance()
	// skip the " at both the start and end of the string
	strLit := s.source[s.start+1 : s.current-1]
	s.addToken(String, strLit)
}

func (s *Scanner) isDigit(n rune) bool {
	return n >= '0' && n <= '9'
}

// scans the source from start until we reach the end of a number
func (s *Scanner) number() {
	// loop as long as the next character is a digit
	for s.isDigit(s.peek()) {
		s.advance()
	}
	
	// if we are parsing a float, get the remaining numbers after decimal
	if s.peek() == '.' && s.isDigit(s.peekNext()) {
		s.advance()

		for s.isDigit(s.peek()) {
			s.advance()
		}
	}
	num, _ := strconv.ParseFloat(s.source[s.start:s.current], 64)
	s.addToken(Number, num)
}

func (s *Scanner) peekNext() rune {
	if s.current+1 >= len(s.source) {
		return 0
	}
	return rune(s.source[s.current+1])
}

func (s *Scanner) isAlpha(c rune) bool {
	return (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') ||
		(c == '_')
}

func (s *Scanner) isAlphaNumeric(c rune) bool {
	return s.isAlpha(c) || s.isDigit(c)
}

var keywords = map[string]TokenType{
	"and":    And,
	"class":  Class,
	"else":   Else,
	"false":  False,
	"for":    For,
	"fun":    Fun,
	"if":     If,
	"nil":    Nil,
	"or":     Or,
	"print":  Print,
	"return": Return,
	"Super":  Super,
	"this":   This,
	"true":   True,
	"var":    Var,
	"while":  While,
}

// parses stream of text that does not match a single or double symbol.
// in this case we parse the lexeme and identify if it is a reserved keyword
// or an identifier.
func (s *Scanner) identifier() {
	for s.isAlphaNumeric(s.peek()) {
		s.advance()
	}

	text := s.source[s.start:s.current]
	tokenType, found := keywords[text]
	if !found {
		tokenType = Identifier
	}
	s.addToken(tokenType, nil)
}
