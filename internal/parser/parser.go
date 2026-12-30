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
	LOGICAL     // && or ||
	EQUALS      // == or !=
	LESSGREATER // > or <
	SUM         // + or -
	PRODUCT     // * or /
	PREFIX      // -X or !X
	CALL        // myFunction(X)
	INDEX       // array[index] or obj.field
)

var precedences = map[lexer.TokenType]int{
	lexer.AND:      LOGICAL,
	lexer.OR:       LOGICAL,
	lexer.EQ:       EQUALS,
	lexer.NOT_EQ:   EQUALS,
	lexer.LT:       LESSGREATER,
	lexer.GT:       LESSGREATER,
	lexer.LTE:      LESSGREATER,
	lexer.GTE:      LESSGREATER,
	lexer.PLUS:     SUM,
	lexer.MINUS:    SUM,
	lexer.SLASH:    PRODUCT,
	lexer.ASTERISK: PRODUCT,
	lexer.PERCENT:  PRODUCT,
	lexer.LPAREN:   CALL,
	lexer.LBRACKET: INDEX,
	lexer.DOT:      INDEX,
}

type Parser struct {
	l           *lexer.Lexer
	cur         lexer.Token
	peek        lexer.Token
	structNames map[string]bool
	Errors      []string
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		l:           l,
		structNames: make(map[string]bool),
	}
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

func compoundAssignOp(t lexer.TokenType) (string, bool) {
	switch t {
	case lexer.PLUS_EQ:
		return "+", true
	case lexer.MINUS_EQ:
		return "-", true
	case lexer.STAR_EQ:
		return "*", true
	case lexer.SLASH_EQ:
		return "/", true
	case lexer.PERCENT_EQ:
		return "%", true
	default:
		return "", false
	}
}

func isSimpleIndexExpr(e ast.Expression) bool {
	switch e.(type) {
	case *ast.IntExpr, *ast.IdentExpr:
		return true
	default:
		return false
	}
}

func (p *Parser) parseStatement() ast.Statement {
	switch p.cur.Type {
	case lexer.STRUCT:
		return p.parseStructStmt()
	case lexer.LET:
		return p.parseLetStmt()
	case lexer.IDENT:
		if p.peek.Type == lexer.ASSIGN {
			return p.parseAssignStmt()
		}
		if _, ok := compoundAssignOp(p.peek.Type); ok {
			return p.parseAssignStmt()
		}
		if p.peek.Type == lexer.LBRACKET {
			return p.parseIdentBracketStmt()
		}
		if p.peek.Type == lexer.DOT {
			return p.parseIdentDotStmt()
		}
		return p.parseExprStmt()
	case lexer.PRINT:
		return p.parsePrintStmt()
	case lexer.IF:
		return p.parseIfStmt()
	case lexer.WHILE:
		return p.parseWhileStmt()
	case lexer.FOR:
		return p.parseForStmt()
	case lexer.FN:
		return p.parseFnStmt()
	case lexer.EXTERN:
		return p.parseExternFnStmt()
	case lexer.IMPORT_C:
		return p.parseImportCStmt()
	case lexer.RETURN:
		return p.parseReturnStmt()
	case lexer.BREAK:
		return p.parseBreakStmt()
	case lexer.CONTINUE:
		return p.parseContinueStmt()
	default:
		return p.parseExprStmt()
	}
}

func (p *Parser) parseBreakStmt() *ast.BreakStmt {
	line := p.cur.Line
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.BreakStmt{Line: line}
}

func (p *Parser) parseContinueStmt() *ast.ContinueStmt {
	line := p.cur.Line
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.ContinueStmt{Line: line}
}

func (p *Parser) parseStructStmt() *ast.StructStmt {
	line := p.cur.Line
	if !p.expectPeek(lexer.IDENT) {
		return nil
	}
	name := p.cur.Literal
	p.structNames[name] = true

	if !p.expectPeek(lexer.LBRACE) {
		return nil
	}

	var fields []ast.Param
	for p.peek.Type != lexer.RBRACE && p.peek.Type != lexer.EOF {
		if !p.expectPeek(lexer.IDENT) {
			return nil
		}
		field := ast.Param{Name: p.cur.Literal, Type: "int"}
		if p.peek.Type == lexer.COLON {
			p.nextToken() // ':'
			if !p.expectPeek(lexer.IDENT) {
				return nil
			}
			field.Type = p.cur.Literal
		}
		fields = append(fields, field)
		if p.peek.Type == lexer.COMMA || p.peek.Type == lexer.SEMICOLON {
			p.nextToken()
		}
	}

	if !p.expectPeek(lexer.RBRACE) {
		return nil
	}
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.StructStmt{Name: name, Fields: fields, Line: line}
}

func (p *Parser) parseIdentDotStmt() ast.Statement {
	line := p.cur.Line
	objName := p.cur.Literal
	p.nextToken() // '.'
	if !p.expectPeek(lexer.IDENT) {
		return nil
	}
	fieldName := p.cur.Literal

	if p.peek.Type == lexer.ASSIGN {
		p.nextToken() // '='
		p.nextToken() // value start
		val := p.parseExpression(LOWEST)
		if p.peek.Type == lexer.SEMICOLON {
			p.nextToken()
		}
		return &ast.FieldAssignStmt{Object: objName, Field: fieldName, Value: val, Line: line}
	}

	if op, ok := compoundAssignOp(p.peek.Type); ok {
		p.nextToken() // compound op
		p.nextToken() // value start
		rhs := p.parseExpression(LOWEST)
		if p.peek.Type == lexer.SEMICOLON {
			p.nextToken()
		}
		val := &ast.InfixExpr{
			Left:     &ast.FieldExpr{Left: &ast.IdentExpr{Value: objName}, Field: fieldName},
			Operator: op,
			Right:    rhs,
		}
		return &ast.FieldAssignStmt{Object: objName, Field: fieldName, Value: val, Line: line}
	}

	expr := &ast.FieldExpr{Left: &ast.IdentExpr{Value: objName}, Field: fieldName}
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.ExprStmt{Expr: expr, Line: line}
}

func (p *Parser) parseIdentBracketStmt() ast.Statement {
	line := p.cur.Line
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
		return &ast.IndexAssignStmt{Name: name, Index: idx, Value: val, Line: line}
	}
	if op, ok := compoundAssignOp(p.peek.Type); ok {
		p.nextToken() // compound op
		p.nextToken() // value expr start
		rhs := p.parseExpression(LOWEST)
		if p.peek.Type == lexer.SEMICOLON {
			p.nextToken()
		}
		if !isSimpleIndexExpr(idx) {
			p.Errors = append(p.Errors, fmt.Sprintf("line %d: compound assignment on array requires simple index (identifier or integer literal)", line))
			return nil
		}
		val := &ast.InfixExpr{
			Left:     &ast.IndexExpr{Left: &ast.IdentExpr{Value: name}, Index: idx},
			Operator: op,
			Right:    rhs,
		}
		return &ast.IndexAssignStmt{Name: name, Index: idx, Value: val, Line: line}
	}
	expr := &ast.IndexExpr{Left: &ast.IdentExpr{Value: name}, Index: idx}
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.ExprStmt{Expr: expr, Line: line}
}

func (p *Parser) parseImportCStmt() *ast.ImportCStmt {
	line := p.cur.Line
	if !p.expectPeek(lexer.STRING) {
		return nil
	}
	header := p.cur.Literal
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.ImportCStmt{Header: header, Line: line}
}

func (p *Parser) parseExprStmt() *ast.ExprStmt {
	line := p.cur.Line
	expr := p.parseExpression(LOWEST)
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	if expr == nil {
		return nil
	}
	return &ast.ExprStmt{Expr: expr, Line: line}
}

func (p *Parser) parseLetStmt() *ast.LetStmt {
	line := p.cur.Line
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
	return &ast.LetStmt{Name: name, Value: val, Line: line}
}

func (p *Parser) parseAssignStmt() *ast.AssignStmt {
	line := p.cur.Line
	name := p.cur.Literal
	p.nextToken() // '=' or compound assign op
	op, isCompound := compoundAssignOp(p.cur.Type)
	p.nextToken() // expression start

	val := p.parseExpression(LOWEST)
	if isCompound {
		val = &ast.InfixExpr{
			Left:     &ast.IdentExpr{Value: name},
			Operator: op,
			Right:    val,
		}
	}
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.AssignStmt{Name: name, Value: val, Line: line}
}

func (p *Parser) parsePrintStmt() *ast.PrintStmt {
	line := p.cur.Line
	p.nextToken()
	values := []ast.Expression{p.parseExpression(LOWEST)}
	for p.peek.Type == lexer.COMMA {
		p.nextToken() // ','
		p.nextToken() // next expr start
		values = append(values, p.parseExpression(LOWEST))
	}
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.PrintStmt{Values: values, Line: line}
}

func (p *Parser) parseReturnStmt() *ast.ReturnStmt {
	line := p.cur.Line
	p.nextToken()
	val := p.parseExpression(LOWEST)
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.ReturnStmt{Value: val, Line: line}
}

func (p *Parser) parseOneParam() (ast.Param, bool) {
	if p.cur.Type != lexer.IDENT {
		p.Errors = append(p.Errors, fmt.Sprintf("line %d: expected parameter name, got %s", p.cur.Line, p.cur.Type))
		return ast.Param{}, false
	}
	param := ast.Param{Name: p.cur.Literal, Type: "int"}
	if p.peek.Type == lexer.COLON {
		p.nextToken() // ':'
		if !p.expectPeek(lexer.IDENT) {
			return ast.Param{}, false
		}
		param.Type = p.cur.Literal
	}
	return param, true
}

func (p *Parser) parseFnParams() ([]ast.Param, bool) {
	var params []ast.Param
	if p.peek.Type == lexer.RPAREN {
		p.nextToken()
		return params, true
	}
	p.nextToken()
	param, ok := p.parseOneParam()
	if !ok {
		return nil, false
	}
	params = append(params, param)

	for p.peek.Type == lexer.COMMA {
		p.nextToken()
		p.nextToken()
		param, ok := p.parseOneParam()
		if !ok {
			return nil, false
		}
		params = append(params, param)
	}

	if !p.expectPeek(lexer.RPAREN) {
		return nil, false
	}
	return params, true
}

func (p *Parser) parseFnStmt() *ast.FnStmt {
	line := p.cur.Line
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
	retType := "int"
	if p.peek.Type == lexer.ARROW {
		p.nextToken() // '->'
		if !p.expectPeek(lexer.IDENT) {
			return nil
		}
		retType = p.cur.Literal
	}
	if !p.expectPeek(lexer.LBRACE) {
		return nil
	}

	return &ast.FnStmt{
		Name:       name,
		Params:     params,
		ReturnType: retType,
		Body:       p.parseBlockStmt(),
		Line:       line,
	}
}

func (p *Parser) parseExternFnStmt() *ast.ExternFnStmt {
	line := p.cur.Line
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
	retType := "int"
	if p.peek.Type == lexer.ARROW {
		p.nextToken() // '->'
		if !p.expectPeek(lexer.IDENT) {
			return nil
		}
		retType = p.cur.Literal
	}
	if p.peek.Type == lexer.SEMICOLON {
		p.nextToken()
	}
	return &ast.ExternFnStmt{Name: name, Params: params, ReturnType: retType, Line: line}
}

func (p *Parser) parseIfStmt() *ast.IfStmt {
	line := p.cur.Line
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
		Line:        line,
	}

	if p.peek.Type == lexer.ELSE {
		p.nextToken()
		if p.peek.Type == lexer.IF {
			p.nextToken()
			nestedIf := p.parseIfStmt()
			if nestedIf == nil {
				return nil
			}
			stmt.Alternative = &ast.BlockStmt{Statements: []ast.Statement{nestedIf}, Line: nestedIf.Line}
		} else {
			if !p.expectPeek(lexer.LBRACE) {
				return nil
			}
			stmt.Alternative = p.parseBlockStmt()
		}
	}
	return stmt
}

func (p *Parser) parseWhileStmt() *ast.WhileStmt {
	line := p.cur.Line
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
		Line:      line,
	}
}

func (p *Parser) parseBlockStmt() *ast.BlockStmt {
	block := &ast.BlockStmt{Line: p.cur.Line}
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
		if p.peek.Type == lexer.LBRACE && p.structNames[p.cur.Literal] {
			return p.parseStructLitExpr()
		}
		return &ast.IdentExpr{Value: p.cur.Literal}
	case lexer.INT:
		v, err := strconv.ParseInt(p.cur.Literal, 10, 64)
		if err != nil {
			p.Errors = append(p.Errors, fmt.Sprintf("line %d: invalid int %q", p.cur.Line, p.cur.Literal))
			return nil
		}
		return &ast.IntExpr{Value: v}
	case lexer.TRUE:
		return &ast.BoolExpr{Value: true}
	case lexer.FALSE:
		return &ast.BoolExpr{Value: false}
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

func (p *Parser) parseStructLitExpr() *ast.StructLitExpr {
	typeName := p.cur.Literal
	p.nextToken() // '{'

	var fields []ast.StructFieldInit
	for p.peek.Type != lexer.RBRACE && p.peek.Type != lexer.EOF {
		if !p.expectPeek(lexer.IDENT) {
			return nil
		}
		fname := p.cur.Literal
		if !p.expectPeek(lexer.COLON) {
			return nil
		}
		p.nextToken()
		val := p.parseExpression(LOWEST)
		fields = append(fields, ast.StructFieldInit{Name: fname, Value: val})
		if p.peek.Type == lexer.COMMA {
			p.nextToken()
		}
	}
	if !p.expectPeek(lexer.RBRACE) {
		return nil
	}
	return &ast.StructLitExpr{TypeName: typeName, Fields: fields}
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
	if p.cur.Type == lexer.DOT {
		if !p.expectPeek(lexer.IDENT) {
			return nil
		}
		return &ast.FieldExpr{Left: left, Field: p.cur.Literal}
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

func (p *Parser) parseForStmt() *ast.ForStmt {
	line := p.cur.Line
	if !p.expectPeek(lexer.LPAREN) {
		return nil
	}
	p.nextToken()
	init := p.parseStatement()
	p.nextToken()
	cond := p.parseExpression(LOWEST)
	if !p.expectPeek(lexer.SEMICOLON) {
		return nil
	}
	p.nextToken()
	post := p.parseStatement()
	if !p.expectPeek(lexer.RPAREN) {
		return nil
	}
	if !p.expectPeek(lexer.LBRACE) {
		return nil
	}
	return &ast.ForStmt{
		Init:      init,
		Condition: cond,
		Post:      post,
		Body:      p.parseBlockStmt(),
		Line:      line,
	}
}
