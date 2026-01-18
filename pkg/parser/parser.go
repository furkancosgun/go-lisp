package parser

import (
	"fmt"
	"go-lisp/pkg/core"
	"strconv"
)

// Parser parses tokens into an AST
type Parser struct {
	l         *Lexer
	curToken  Token
	peekToken Token
}

// NewParser creates a new parser
func NewParser(l *Lexer) *Parser {
	p := &Parser{l: l}
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

// Parse parses the input and returns a list of expressions
func (p *Parser) Parse() ([]core.Expression, error) {
	var exprs []core.Expression
	for p.curToken.Type != TokenEOF {
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		exprs = append(exprs, expr)
		p.nextToken() // Move past the processed token if necessary, though parseExpression usually handles this
	}
	return exprs, nil
}

// ParseSingle parses a single expression (useful for REPL)
func (p *Parser) ParseSingle() (core.Expression, error) {
	if p.curToken.Type == TokenEOF {
		return nil, nil
	}
	return p.parseExpression()
}

func (p *Parser) parseExpression() (core.Expression, error) {
	switch p.curToken.Type {
	case TokenNumber:
		return p.parseNumber()
	case TokenString:
		return p.parseString()
	case TokenSymbol:
		return p.parseSymbol()
	case TokenLParen:
		return p.parseList()
	case TokenRParen:
		return nil, core.NewSyntaxError("Unexpected )", p.curToken.Line, p.curToken.Col)
	default:
		return nil, core.NewSyntaxError(fmt.Sprintf("Unexpected token: %s", p.curToken.Literal), p.curToken.Line, p.curToken.Col)
	}
}

func (p *Parser) parseNumber() (core.Expression, error) {
	val, err := strconv.ParseFloat(p.curToken.Literal, 64)
	if err != nil {
		return nil, core.NewSyntaxError(fmt.Sprintf("Invalid number: %s", p.curToken.Literal), p.curToken.Line, p.curToken.Col)
	}
	return &core.NumberValue{Val: val}, nil
}

func (p *Parser) parseString() (core.Expression, error) {
	return &core.StringValue{Val: p.curToken.Literal}, nil
}

func (p *Parser) parseSymbol() (core.Expression, error) {
	// Symbols parse into SymbolValue initially, but evaluate to their looked-up value
	// However, the Core Expression needs to support Evaluation.
	// For a symbol, Evaluation means looking up in env.
	return &core.SymbolExpression{Name: p.curToken.Literal}, nil
}

func (p *Parser) parseList() (core.Expression, error) {
	p.nextToken() // consume '('
	var elements []core.Expression

	for p.curToken.Type != TokenRParen && p.curToken.Type != TokenEOF {
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if expr != nil {
			elements = append(elements, expr)
		}
		p.nextToken()
	}

	if p.curToken.Type != TokenRParen {
		return nil, core.NewSyntaxError("Expected )", p.curToken.Line, p.curToken.Col)
	}

	return &core.ListExpression{Elements: elements}, nil
}

// --- AST Node Implementations for Parsing ---
// Moved to pkg/core/types.go
