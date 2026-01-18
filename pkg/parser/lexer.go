package parser

import (
	"strings"
	"unicode"
)

// TokenType represents the type of a token
type TokenType int

const (
	TokenLParen TokenType = iota
	TokenRParen
	TokenSymbol
	TokenNumber
	TokenString
	TokenEOF
	TokenError
)

// Token represents a lexical token
type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Col     int
}

// Lexer breaks down input into tokens
type Lexer struct {
	input   []rune
	pos     int
	line    int
	col     int
	current rune
}

// NewLexer creates a new lexer for the given input
func NewLexer(input string) *Lexer {
	l := &Lexer{
		input: []rune(input),
		line:  1,
		col:   0,
	}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.pos >= len(l.input) {
		l.current = 0
	} else {
		l.current = l.input[l.pos]
		l.pos++
		l.col++
	}
}

func (l *Lexer) peekChar() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	return l.input[l.pos]
}

// NextToken returns the next token from the input
func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	var tok Token
	tok.Line = l.line
	tok.Col = l.col

	switch l.current {
	case '(':
		tok = Token{Type: TokenLParen, Literal: "(", Line: l.line, Col: l.col}
		l.readChar()
	case ')':
		tok = Token{Type: TokenRParen, Literal: ")", Line: l.line, Col: l.col}
		l.readChar()
	case '"':
		tok = l.readString()
	case ';': // Comment
		l.skipComment()
		return l.NextToken()
	case 0:
		tok = Token{Type: TokenEOF, Literal: "", Line: l.line, Col: l.col}
	default:
		if isDigit(l.current) || (l.current == '-' && isDigit(l.peekChar())) {
			tok = l.readNumber()
		} else if isSymbolStart(l.current) {
			tok = l.readSymbol()
		} else {
			tok = Token{Type: TokenError, Literal: string(l.current), Line: l.line, Col: l.col}
			l.readChar()
		}
	}

	return tok
}

func (l *Lexer) skipWhitespace() {
	for unicode.IsSpace(l.current) {
		if l.current == '\n' {
			l.line++
			l.col = 0
		}
		l.readChar()
	}
}

func (l *Lexer) skipComment() {
	for l.current != '\n' && l.current != 0 {
		l.readChar()
	}
	l.skipWhitespace()
}

func (l *Lexer) readString() Token {
	line := l.line
	col := l.col
	l.readChar() // skip opening quote
	var sb strings.Builder
	for l.current != '"' && l.current != 0 {
		if l.current == '\\' {
			l.readChar() // skip backslash
			switch l.current {
			case '"':
				sb.WriteRune('"')
			case 'n':
				sb.WriteRune('\n')
			case 't':
				sb.WriteRune('\t')
			case '\\':
				sb.WriteRune('\\')
			default:
				sb.WriteRune('\\')
				sb.WriteRune(l.current)
			}
		} else {
			sb.WriteRune(l.current)
		}
		l.readChar()
	}

	if l.current == 0 {
		return Token{Type: TokenError, Literal: "Unterminated string", Line: line, Col: col}
	}

	l.readChar() // skip closing quote
	return Token{Type: TokenString, Literal: sb.String(), Line: line, Col: col}
}

func (l *Lexer) readNumber() Token {
	line := l.line
	col := l.col
	var sb strings.Builder

	if l.current == '-' {
		sb.WriteRune(l.current)
		l.readChar()
	}

	for isDigit(l.current) || l.current == '.' {
		sb.WriteRune(l.current)
		l.readChar()
	}

	return Token{Type: TokenNumber, Literal: sb.String(), Line: line, Col: col}
}

func (l *Lexer) readSymbol() Token {
	line := l.line
	col := l.col
	var sb strings.Builder

	for isSymbolChar(l.current) {
		sb.WriteRune(l.current)
		l.readChar()
	}

	return Token{Type: TokenSymbol, Literal: sb.String(), Line: line, Col: col}
}

func isDigit(ch rune) bool {
	return unicode.IsDigit(ch)
}

func isSymbolStart(ch rune) bool {
	return !unicode.IsSpace(ch) && ch != '(' && ch != ')' && ch != '"' && ch != 0 && !unicode.IsDigit(ch)
}

func isSymbolChar(ch rune) bool {
	return !unicode.IsSpace(ch) && ch != '(' && ch != ')' && ch != '"' && ch != 0
}
