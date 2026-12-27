package parser

import (
	"fmt"
	"strconv"

	"lullaby/internal/ast"
	"lullaby/internal/lexer"
)

const (
	_ int = iota
	LOWEST
	EQUALS      // == or !=
	LESSGREATER // > or <
	SUM         // + or -
	PRODUCT     // * or /
	PREFIX      // -X or !X
	CALL        // myFunction(X)
	INDEX       // array[index]
)

var precedences = map[lexer.TokenType]int{
	lexer.EQ:       EQUALS,
	lexer.NOT_EQ:   EQUALS,
	lexer.LT:       LESSGREATER,
	lexer.GT:       LESSGREATER,
	lexer.PLUS:     SUM,
	lexer.MINUS:    SUM,
	lexer.SLASH:    PRODUCT,
	lexer.ASTERISK: PRODUCT,
	lexer.LPAREN:   CALL,
	lexer.LBRACKET: INDEX,
}

type Parser struct {
	l      *lexer.Lexer
	cur    lexer.Token
	peek   lexer.Token
	Errors []string
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{l: l}
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) nextToken() {
	p.cur = p.peek
	p.peek = p.l.NextToken()
}

func (p *Parser) ParseProgram() *ast.Program {
	prog := &ast.Program{}
	for p.cur.Type != lexer.EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			prog.Statements = append(prog.Statements, stmt)
		}
		p.nextToken()
	}
	return prog
}

func (p *Parser) parseStatement() ast.Statement {
	switch p.cur.Type {
	case lexer.LET:
		return p.parseLetStmt()
	case lexer.IDENT:
		if p.peek.Type == lexer.ASSIGN {
			return p.parseAssignStmt()
		}
		if p.peek.Type == lexer.LBRACKET {
			return p.parseIdentBracketStmt()
		}
		return p.parseExprStmt()
	case lexer.PRINT:
		return p.parsePrintStmt()
	case lexer.IF:
		return p.parseIfStmt()
	case lexer.WHILE:
		return p.parseWhileStmt()
	case lexer.FN:
		return p.parseFnStmt()
	case lexer.EXTERN:
		return p.parseExternFnStmt()
	case lexer.IMPORT_C:
		return p.parseImportCStmt()
	case lexer.RETURN:
		return p.parseReturnStmt()
	default:
		return p.parseExprStmt()
	}
}

func (p *Parser) parseIdentBracketStmt() ast.Statement {
	name := p.cur.Literal
	p.nextToken() // '['
	p.nextToken() // index expr start
	idx := p.parseExpression(LOWEST)
	if !p.expectPeek(lexer.RBRACKET) {
		return nil
	}
	if p.peek.Type == lexer.ASSIGN {
		p.nextToken() // '='
		p.nextToken() // value expr start
		val := p.parseExpression(LOWEST)
		if p.peek.Type == lexer.SEMICOLON {
			p.nextToken()
		}
		return &ast.IndexAssignStmt{Name: name, Index: idx, Value: val}
	}
	// Otherwise it's a standalone index expression statement
	expr := &ast.IndexExpr{Left: &ast.IdentExpr{Value: name}, Index: idx}
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.ExprStmt{Expr: expr}
}

func (p *Parser) parseImportCStmt() *ast.ImportCStmt {
	if !p.expectPeek(lexer.STRING) {
		return nil
	}
	header := p.cur.Literal
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.ImportCStmt{Header: header}
}

func (p *Parser) parseExprStmt() *ast.ExprStmt {
	expr := p.parseExpression(LOWEST)
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	if expr == nil {
		return nil
	}
	return &ast.ExprStmt{Expr: expr}
}

func (p *Parser) parseLetStmt() *ast.LetStmt {
	if !p.expectPeek(lexer.IDENT) {
		return nil
	}
	name := p.cur.Literal

	if !p.expectPeek(lexer.ASSIGN) {
		return nil
	}
	p.nextToken()

	val := p.parseExpression(LOWEST)
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.LetStmt{Name: name, Value: val}
}

func (p *Parser) parseAssignStmt() *ast.AssignStmt {
	name := p.cur.Literal
	p.nextToken() // '='
	p.nextToken() // expression start

	val := p.parseExpression(LOWEST)
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.AssignStmt{Name: name, Value: val}
}

func (p *Parser) parsePrintStmt() *ast.PrintStmt {
	p.nextToken()
	val := p.parseExpression(LOWEST)
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.PrintStmt{Value: val}
}

func (p *Parser) parseReturnStmt() *ast.ReturnStmt {
	p.nextToken()
	val := p.parseExpression(LOWEST)
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.ReturnStmt{Value: val}
}

func (p *Parser) parseFnParams() ([]string, bool) {
	var params []string
	if p.peek.Type == lexer.RPAREN {
		p.nextToken()
		return params, true
	}
	p.nextToken()
	if p.cur.Type != lexer.IDENT {
		p.Errors = append(p.Errors, fmt.Sprintf("line %d: expected parameter name, got %s", p.cur.Line, p.cur.Type))
		return nil, false
	}
	params = append(params, p.cur.Literal)

	for p.peek.Type == lexer.COMMA {
		p.nextToken()
		if !p.expectPeek(lexer.IDENT) {
			return nil, false
		}
		params = append(params, p.cur.Literal)
	}

	if !p.expectPeek(lexer.RPAREN) {
		return nil, false
	}
	return params, true
}

func (p *Parser) parseFnStmt() *ast.FnStmt {
	if !p.expectPeek(lexer.IDENT) {
		return nil
	}
	name := p.cur.Literal

	if !p.expectPeek(lexer.LPAREN) {
		return nil
	}
	params, ok := p.parseFnParams()
	if !ok {
		return nil
	}
	if !p.expectPeek(lexer.LBRACE) {
		return nil
	}

	return &ast.FnStmt{
		Name:   name,
		Params: params,
		Body:   p.parseBlockStmt(),
	}
}

func (p *Parser) parseExternFnStmt() *ast.ExternFnStmt {
	if !p.expectPeek(lexer.FN) {
		return nil
	}
	if !p.expectPeek(lexer.IDENT) {
		return nil
	}
	name := p.cur.Literal

	if !p.expectPeek(lexer.LPAREN) {
		return nil
	}
	params, ok := p.parseFnParams()
	if !ok {
		return nil
	}
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.ExternFnStmt{Name: name, Params: params}
}

func (p *Parser) parseIfStmt() *ast.IfStmt {
	if !p.expectPeek(lexer.LPAREN) {
		return nil
	}
	p.nextToken()
	cond := p.parseExpression(LOWEST)

	if !p.expectPeek(lexer.RPAREN) {
		return nil
	}
	if !p.expectPeek(lexer.LBRACE) {
		return nil
	}

	stmt := &ast.IfStmt{
		Condition:   cond,
		Consequence: p.parseBlockStmt(),
	}

	if p.peek.Type == lexer.ELSE {
		p.nextToken()
		if !p.expectPeek(lexer.LBRACE) {
			return nil
		}
		stmt.Alternative = p.parseBlockStmt()
	}
	return stmt
}

func (p *Parser) parseWhileStmt() *ast.WhileStmt {
	if !p.expectPeek(lexer.LPAREN) {
		return nil
	}
	p.nextToken()
	cond := p.parseExpression(LOWEST)

	if !p.expectPeek(lexer.RPAREN) {
		return nil
	}
	if !p.expectPeek(lexer.LBRACE) {
		return nil
	}

	return &ast.WhileStmt{
		Condition: cond,
		Body:      p.parseBlockStmt(),
	}
}

func (p *Parser) parseBlockStmt() *ast.BlockStmt {
	block := &ast.BlockStmt{}
	p.nextToken()
	for p.cur.Type != lexer.RBRACE && p.cur.Type != lexer.EOF {
		if s := p.parseStatement(); s != nil {
			block.Statements = append(block.Statements, s)
		}
		p.nextToken()
	}
	return block
}

func (p *Parser) parseExpression(precedence int) ast.Expression {
	left := p.parsePrefix()
	if left == nil {
		return nil
	}

	for p.peek.Type != lexer.SEMICOLON && precedence < p.peekPrecedence() {
		p.nextToken()
		left = p.parseInfix(left)
	}
	return left
}

func (p *Parser) parsePrefix() ast.Expression {
	switch p.cur.Type {
	case lexer.IDENT:
		return &ast.IdentExpr{Value: p.cur.Literal}
	case lexer.INT:
		v, err := strconv.ParseInt(p.cur.Literal, 10, 64)
		if err != nil {
			p.Errors = append(p.Errors, fmt.Sprintf("line %d: invalid int %q", p.cur.Line, p.cur.Literal))
			return nil
		}
		return &ast.IntExpr{Value: v}
	case lexer.STRING:
		return &ast.StringExpr{Value: p.cur.Literal}
	case lexer.MINUS, lexer.BANG:
		op := p.cur.Literal
		p.nextToken()
		return &ast.PrefixExpr{Operator: op, Right: p.parseExpression(PREFIX)}
	case lexer.LPAREN:
		p.nextToken()
		exp := p.parseExpression(LOWEST)
		if !p.expectPeek(lexer.RPAREN) {
			return nil
		}
		return exp
	case lexer.LBRACKET:
		return &ast.ArrayExpr{Elements: p.parseExprList(lexer.RBRACKET)}
	default:
		p.Errors = append(p.Errors, fmt.Sprintf("line %d: no prefix rule for %q", p.cur.Line, p.cur.Literal))
		return nil
	}
}

func (p *Parser) parseExprList(end lexer.TokenType) []ast.Expression {
	var list []ast.Expression
	if p.peek.Type == end {
		p.nextToken()
		return list
	}
	p.nextToken()
	list = append(list, p.parseExpression(LOWEST))

	for p.peek.Type == lexer.COMMA {
		p.nextToken()
		p.nextToken()
		list = append(list, p.parseExpression(LOWEST))
	}

	if !p.expectPeek(end) {
		return nil
	}
	return list
}

func (p *Parser) parseInfix(left ast.Expression) ast.Expression {
	if p.cur.Type == lexer.LPAREN {
		ident, ok := left.(*ast.IdentExpr)
		if !ok {
			p.Errors = append(p.Errors, fmt.Sprintf("line %d: expected function name before '('", p.cur.Line))
			return nil
		}
		return &ast.CallExpr{
			Function: ident.Value,
			Args:     p.parseExprList(lexer.RPAREN),
		}
	}

	if p.cur.Type == lexer.LBRACKET {
		p.nextToken()
		idx := p.parseExpression(LOWEST)
		if !p.expectPeek(lexer.RBRACKET) {
			return nil
		}
		return &ast.IndexExpr{Left: left, Index: idx}
	}

	op := p.cur.Literal
	prec := p.curPrecedence()
	p.nextToken()
	return &ast.InfixExpr{
		Left:     left,
		Operator: op,
		Right:    p.parseExpression(prec),
	}
}

func (p *Parser) expectPeek(t lexer.TokenType) bool {
	if p.peek.Type == t {
		p.nextToken()
		return true
	}
	p.Errors = append(p.Errors, fmt.Sprintf("line %d: expected %s, got %s", p.peek.Line, t, p.peek.Type))
	return false
}

func (p *Parser) peekPrecedence() int {
	if p, ok := precedences[p.peek.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) curPrecedence() int {
	if p, ok := precedences[p.cur.Type]; ok {
		return p
	}
	return LOWEST
}
