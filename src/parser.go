package main

import (
	"fmt"
	"strconv"
)

// Parser parses tokens into an AST
type Parser struct {
	lexer     *Lexer
	curToken  Token
	peekToken Token
	errors    []string
}

// NewParser creates a new parser
func NewParser(l *Lexer) *Parser {
	p := &Parser{lexer: l, errors: []string{}}
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
	// Skip newlines for now (they're optional statement terminators)
	for p.peekToken.Type == TOKEN_NEWLINE {
		p.peekToken = p.lexer.NextToken()
	}
}

func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) addError(msg string) {
	p.errors = append(p.errors, fmt.Sprintf("Line %d, Col %d: %s", p.curToken.Line, p.curToken.Column, msg))
}

// ParseProgram parses the entire program
func (p *Parser) ParseProgram() *Program {
	program := &Program{}

	for p.curToken.Type != TOKEN_EOF {
		if p.curToken.Type == TOKEN_NEWLINE {
			p.nextToken()
			continue
		}
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}

	return program
}

func (p *Parser) parseStatement() Statement {
	switch p.curToken.Type {
	case TOKEN_LET:
		return p.parseLetStatement()
	case TOKEN_STRUCT:
		return p.parseStructDefinition()
	case TOKEN_FUNC:
		return p.parseFunctionStatement()
	case TOKEN_RETURN:
		return p.parseReturnStatement()
	case TOKEN_IF:
		return p.parseIfStatement()
	case TOKEN_FOR:
		return p.parseForStatement()
	case TOKEN_FOREACH:
		return p.parseForeachStatement()
	case TOKEN_WHILE:
		return p.parseWhileStatement()
	case TOKEN_TRY:
		return p.parseTryStatement()
	case TOKEN_ECHO:
		return p.parseEchoStatement()
	case TOKEN_EXIT:
		return p.parseExitStatement()
	case TOKEN_IDENT:
		return p.parseIdentifierStatement()
	default:
		return p.parseExpressionStatement()
	}
}

func (p *Parser) parseLetStatement() *LetStatement {
	stmt := &LetStatement{Token: p.curToken}

	if !p.expectPeek(TOKEN_IDENT) {
		return nil
	}
	stmt.Name = &Identifier{Token: p.curToken, Value: p.curToken.Literal}

	if !p.expectPeek(TOKEN_COLON) {
		return nil
	}

	p.nextToken()
	stmt.Type = p.parseTypeAnnotation()

	if !p.expectPeek(TOKEN_ASSIGN) {
		return nil
	}

	p.nextToken()
	stmt.Value = p.parseExpression(LOWEST)

	return stmt
}

func (p *Parser) parseTypeAnnotation() *TypeAnnotation {
	ta := &TypeAnnotation{}

	switch p.curToken.Type {
	case TOKEN_TYPE_STRING:
		ta.Name = "string"
	case TOKEN_TYPE_INT:
		ta.Name = "int"
	case TOKEN_TYPE_BOOL:
		ta.Name = "bool"
	case TOKEN_TYPE_ARRAY:
		ta.Name = "array"
		if p.peekToken.Type == TOKEN_LT {
			p.nextToken() // <
			p.nextToken() // element type
			ta.ElemType = p.parseTypeAnnotation()
			if !p.expectPeek(TOKEN_GT) {
				return nil
			}
		}
	case TOKEN_IDENT:
		// User-defined struct type
		ta.Name = p.curToken.Literal
	default:
		p.addError(fmt.Sprintf("expected type, got %s", p.curToken.Literal))
		return nil
	}

	return ta
}

func (p *Parser) parseFunctionStatement() *FunctionStatement {
	stmt := &FunctionStatement{Token: p.curToken}

	if !p.expectPeek(TOKEN_IDENT) {
		return nil
	}
	stmt.Name = p.curToken.Literal

	if !p.expectPeek(TOKEN_LPAREN) {
		return nil
	}

	stmt.Parameters = p.parseFunctionParameters()

	// Optional return type
	if p.peekToken.Type == TOKEN_COLON {
		p.nextToken()
		p.nextToken()
		stmt.ReturnType = p.parseTypeAnnotation()
	}

	if !p.expectPeek(TOKEN_LBRACE) {
		return nil
	}

	stmt.Body = p.parseBlockStatement()

	return stmt
}

func (p *Parser) parseFunctionParameters() []*Parameter {
	params := []*Parameter{}

	if p.peekToken.Type == TOKEN_RPAREN {
		p.nextToken()
		return params
	}

	p.nextToken()

	param := &Parameter{Name: p.curToken.Literal}
	if p.peekToken.Type == TOKEN_COLON {
		p.nextToken()
		p.nextToken()
		param.Type = p.parseTypeAnnotation()
	}
	params = append(params, param)

	for p.peekToken.Type == TOKEN_COMMA {
		p.nextToken()
		p.nextToken()
		param := &Parameter{Name: p.curToken.Literal}
		if p.peekToken.Type == TOKEN_COLON {
			p.nextToken()
			p.nextToken()
			param.Type = p.parseTypeAnnotation()
		}
		params = append(params, param)
	}

	if !p.expectPeek(TOKEN_RPAREN) {
		return nil
	}

	return params
}

func (p *Parser) parseBlockStatement() *BlockStatement {
	block := &BlockStatement{Token: p.curToken}
	p.nextToken()

	for p.curToken.Type != TOKEN_RBRACE && p.curToken.Type != TOKEN_EOF {
		if p.curToken.Type == TOKEN_NEWLINE {
			p.nextToken()
			continue
		}
		stmt := p.parseStatement()
		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}
		p.nextToken()
	}

	return block
}

func (p *Parser) parseReturnStatement() *ReturnStatement {
	stmt := &ReturnStatement{Token: p.curToken}
	p.nextToken()
	stmt.Value = p.parseExpression(LOWEST)
	return stmt
}

func (p *Parser) parseIfStatement() *IfStatement {
	stmt := &IfStatement{Token: p.curToken}

	if !p.expectPeek(TOKEN_LPAREN) {
		return nil
	}

	p.nextToken()
	stmt.Condition = p.parseExpression(LOWEST)

	if !p.expectPeek(TOKEN_RPAREN) {
		return nil
	}

	if !p.expectPeek(TOKEN_LBRACE) {
		return nil
	}

	stmt.Consequence = p.parseBlockStatement()

	// Parse elif blocks
	for p.peekToken.Type == TOKEN_ELIF {
		p.nextToken()
		elif := &ElifBlock{}

		if !p.expectPeek(TOKEN_LPAREN) {
			return nil
		}
		p.nextToken()
		elif.Condition = p.parseExpression(LOWEST)

		if !p.expectPeek(TOKEN_RPAREN) {
			return nil
		}

		if !p.expectPeek(TOKEN_LBRACE) {
			return nil
		}

		elif.Consequence = p.parseBlockStatement()
		stmt.ElifBlocks = append(stmt.ElifBlocks, elif)
	}

	// Parse else block
	if p.peekToken.Type == TOKEN_ELSE {
		p.nextToken()

		if !p.expectPeek(TOKEN_LBRACE) {
			return nil
		}

		stmt.Alternative = p.parseBlockStatement()
	}

	return stmt
}

func (p *Parser) parseForStatement() *ForStatement {
	stmt := &ForStatement{Token: p.curToken}

	if !p.expectPeek(TOKEN_LPAREN) {
		return nil
	}

	// Init
	p.nextToken()
	stmt.Init = p.parseForInit()

	if !p.expectPeek(TOKEN_SEMI) {
		return nil
	}

	// Condition
	p.nextToken()
	stmt.Condition = p.parseExpression(LOWEST)

	if !p.expectPeek(TOKEN_SEMI) {
		return nil
	}

	// Post
	p.nextToken()
	stmt.Post = p.parseForPost()

	if !p.expectPeek(TOKEN_RPAREN) {
		return nil
	}

	if !p.expectPeek(TOKEN_LBRACE) {
		return nil
	}

	stmt.Body = p.parseBlockStatement()

	return stmt
}

func (p *Parser) parseForInit() Statement {
	if p.curToken.Type == TOKEN_IDENT {
		name := p.curToken.Literal
		if p.peekToken.Type == TOKEN_DECLARE {
			p.nextToken()
			p.nextToken()
			return &LetStatement{
				Token: p.curToken,
				Name:  &Identifier{Value: name},
				Type:  &TypeAnnotation{Name: "int"},
				Value: p.parseExpression(LOWEST),
			}
		}
	}
	return nil
}

func (p *Parser) parseForPost() Statement {
	if p.curToken.Type == TOKEN_IDENT {
		name := p.curToken.Literal
		if p.peekToken.Type == TOKEN_PLUSPLUS {
			p.nextToken()
			return &IncrementStatement{Token: p.curToken, Name: name, Operator: "++"}
		} else if p.peekToken.Type == TOKEN_MINUSMINUS {
			p.nextToken()
			return &IncrementStatement{Token: p.curToken, Name: name, Operator: "--"}
		}
	}
	return nil
}

func (p *Parser) parseForeachStatement() *ForeachStatement {
	stmt := &ForeachStatement{Token: p.curToken}

	if !p.expectPeek(TOKEN_IDENT) {
		return nil
	}
	stmt.Variable = p.curToken.Literal

	if !p.expectPeek(TOKEN_IN) {
		return nil
	}

	p.nextToken()
	stmt.Collection = p.parseExpression(LOWEST)

	if !p.expectPeek(TOKEN_LBRACE) {
		return nil
	}

	stmt.Body = p.parseBlockStatement()

	return stmt
}

func (p *Parser) parseWhileStatement() *WhileStatement {
	stmt := &WhileStatement{Token: p.curToken}

	if !p.expectPeek(TOKEN_LPAREN) {
		return nil
	}

	p.nextToken()
	stmt.Condition = p.parseExpression(LOWEST)

	if !p.expectPeek(TOKEN_RPAREN) {
		return nil
	}

	if !p.expectPeek(TOKEN_LBRACE) {
		return nil
	}

	stmt.Body = p.parseBlockStatement()

	return stmt
}

func (p *Parser) parseTryStatement() *TryStatement {
	stmt := &TryStatement{Token: p.curToken}

	if !p.expectPeek(TOKEN_LBRACE) {
		return nil
	}

	stmt.TryBlock = p.parseBlockStatement()

	if !p.expectPeek(TOKEN_CATCH) {
		return nil
	}

	if !p.expectPeek(TOKEN_LPAREN) {
		return nil
	}

	if !p.expectPeek(TOKEN_IDENT) {
		return nil
	}
	stmt.CatchVar = p.curToken.Literal

	if !p.expectPeek(TOKEN_RPAREN) {
		return nil
	}

	if !p.expectPeek(TOKEN_LBRACE) {
		return nil
	}

	stmt.CatchBlock = p.parseBlockStatement()

	// Optional finally
	if p.peekToken.Type == TOKEN_FINALLY {
		p.nextToken()

		if !p.expectPeek(TOKEN_LBRACE) {
			return nil
		}

		stmt.FinallyBlock = p.parseBlockStatement()
	}

	return stmt
}

func (p *Parser) parseEchoStatement() *EchoStatement {
	stmt := &EchoStatement{Token: p.curToken}
	p.nextToken()
	stmt.Value = p.parseExpression(LOWEST)
	return stmt
}

func (p *Parser) parseExitStatement() *ExitStatement {
	stmt := &ExitStatement{Token: p.curToken}
	p.nextToken()
	stmt.Code = p.parseExpression(LOWEST)
	return stmt
}

func (p *Parser) parseIdentifierStatement() Statement {
	name := p.curToken.Literal

	switch p.peekToken.Type {
	case TOKEN_ASSIGN:
		p.nextToken()
		p.nextToken()
		return &AssignStatement{
			Token:    p.curToken,
			Name:     name,
			Operator: "=",
			Value:    p.parseExpression(LOWEST),
		}
	case TOKEN_PLUSASSIGN:
		p.nextToken()
		p.nextToken()
		return &AssignStatement{
			Token:    p.curToken,
			Name:     name,
			Operator: "+=",
			Value:    p.parseExpression(LOWEST),
		}
	case TOKEN_MINUSASSIGN:
		p.nextToken()
		p.nextToken()
		return &AssignStatement{
			Token:    p.curToken,
			Name:     name,
			Operator: "-=",
			Value:    p.parseExpression(LOWEST),
		}
	case TOKEN_PLUSPLUS:
		p.nextToken()
		return &IncrementStatement{Token: p.curToken, Name: name, Operator: "++"}
	case TOKEN_MINUSMINUS:
		p.nextToken()
		return &IncrementStatement{Token: p.curToken, Name: name, Operator: "--"}
	case TOKEN_LPAREN:
		return p.parseExpressionStatement()
	default:
		return p.parseExpressionStatement()
	}
}

func (p *Parser) parseExpressionStatement() *ExpressionStatement {
	stmt := &ExpressionStatement{Token: p.curToken}
	stmt.Expression = p.parseExpression(LOWEST)
	return stmt
}

// Operator precedence
const (
	_ int = iota
	LOWEST
	OR
	AND
	EQUALS
	LESSGREATER
	SUM
	PRODUCT
	PREFIX
	CALL
)

var precedences = map[TokenType]int{
	TOKEN_OR:      OR,
	TOKEN_AND:     AND,
	TOKEN_EQ:      EQUALS,
	TOKEN_NE:      EQUALS,
	TOKEN_LT:      LESSGREATER,
	TOKEN_GT:      LESSGREATER,
	TOKEN_LE:      LESSGREATER,
	TOKEN_GE:      LESSGREATER,
	TOKEN_PLUS:    SUM,
	TOKEN_MINUS:   SUM,
	TOKEN_STAR:    PRODUCT,
	TOKEN_SLASH:   PRODUCT,
	TOKEN_PERCENT: PRODUCT,
	TOKEN_LPAREN:  CALL,
	TOKEN_DOT:     CALL,
}

func (p *Parser) peekPrecedence() int {
	if pr, ok := precedences[p.peekToken.Type]; ok {
		return pr
	}
	return LOWEST
}

func (p *Parser) curPrecedence() int {
	if pr, ok := precedences[p.curToken.Type]; ok {
		return pr
	}
	return LOWEST
}

func (p *Parser) parseExpression(precedence int) Expression {
	var left Expression

	switch p.curToken.Type {
	case TOKEN_IDENT:
		ident := &Identifier{Token: p.curToken, Value: p.curToken.Literal}
		// Check if this is a struct literal: StructName { ... }
		if p.peekToken.Type == TOKEN_LBRACE {
			left = p.parseStructLiteral(ident.Value)
		} else {
			left = ident
		}
	case TOKEN_INT:
		val, _ := strconv.ParseInt(p.curToken.Literal, 10, 64)
		left = &IntegerLiteral{Token: p.curToken, Value: val}
	case TOKEN_STRING:
		left = &StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
	case TOKEN_TRUE:
		left = &BooleanLiteral{Token: p.curToken, Value: true}
	case TOKEN_FALSE:
		left = &BooleanLiteral{Token: p.curToken, Value: false}
	case TOKEN_DOLLAR:
		p.nextToken()
		if p.curToken.Type == TOKEN_LPAREN {
			// Command substitution $(...)
			p.nextToken()
			cmd := ""
			depth := 1
			for depth > 0 && p.curToken.Type != TOKEN_EOF {
				if p.curToken.Type == TOKEN_LPAREN {
					depth++
				} else if p.curToken.Type == TOKEN_RPAREN {
					depth--
					if depth == 0 {
						break
					}
				}
				cmd += p.curToken.Literal + " "
				p.nextToken()
			}
			left = &CommandSubstitution{Token: p.curToken, Command: cmd}
		} else {
			left = &VariableRef{Token: p.curToken, Name: p.curToken.Literal}
		}
	case TOKEN_LBRACKET:
		left = p.parseArrayLiteral()
	case TOKEN_LPAREN:
		p.nextToken()
		left = p.parseExpression(LOWEST)
		if !p.expectPeek(TOKEN_RPAREN) {
			return nil
		}
	case TOKEN_NOT, TOKEN_MINUS:
		op := p.curToken.Literal
		p.nextToken()
		left = &UnaryExpression{Token: p.curToken, Operator: op, Right: p.parseExpression(PREFIX)}
	default:
		return nil
	}

	for p.peekToken.Type != TOKEN_EOF && precedence < p.peekPrecedence() {
		switch p.peekToken.Type {
		case TOKEN_PLUS, TOKEN_MINUS, TOKEN_STAR, TOKEN_SLASH, TOKEN_PERCENT,
			TOKEN_LT, TOKEN_GT, TOKEN_LE, TOKEN_GE, TOKEN_EQ, TOKEN_NE,
			TOKEN_AND, TOKEN_OR:
			p.nextToken()
			left = p.parseInfixExpression(left)
		case TOKEN_LPAREN:
			if ident, ok := left.(*Identifier); ok {
				p.nextToken()
				left = p.parseCallExpression(ident.Value)
			} else {
				return left
			}
		case TOKEN_DOT:
			p.nextToken() // consume dot
			p.nextToken() // move to field name
			left = &FieldAccess{
				Token:  p.curToken,
				Object: left,
				Field:  p.curToken.Literal,
			}
		default:
			return left
		}
	}

	return left
}

func (p *Parser) parseInfixExpression(left Expression) Expression {
	expr := &BinaryExpression{
		Token:    p.curToken,
		Left:     left,
		Operator: p.curToken.Literal,
	}

	prec := p.curPrecedence()
	p.nextToken()
	expr.Right = p.parseExpression(prec)

	return expr
}

func (p *Parser) parseCallExpression(funcName string) *CallExpression {
	expr := &CallExpression{Token: p.curToken, Function: funcName}
	expr.Arguments = p.parseExpressionList(TOKEN_RPAREN)
	return expr
}

func (p *Parser) parseArrayLiteral() *ArrayLiteral {
	arr := &ArrayLiteral{Token: p.curToken}
	arr.Elements = p.parseExpressionList(TOKEN_RBRACKET)
	return arr
}

func (p *Parser) parseExpressionList(end TokenType) []Expression {
	list := []Expression{}

	if p.peekToken.Type == end {
		p.nextToken()
		return list
	}

	p.nextToken()
	list = append(list, p.parseExpression(LOWEST))

	for p.peekToken.Type == TOKEN_COMMA {
		p.nextToken()
		p.nextToken()
		list = append(list, p.parseExpression(LOWEST))
	}

	if !p.expectPeek(end) {
		return nil
	}

	return list
}

func (p *Parser) expectPeek(t TokenType) bool {
	if p.peekToken.Type == t {
		p.nextToken()
		return true
	}
	p.addError(fmt.Sprintf("expected %s, got %s", t.String(), p.peekToken.Literal))
	return false
}

// parseStructDefinition parses: struct Name { field: type, ... }
func (p *Parser) parseStructDefinition() *StructDefinition {
	stmt := &StructDefinition{Token: p.curToken}

	if !p.expectPeek(TOKEN_IDENT) {
		return nil
	}
	stmt.Name = p.curToken.Literal

	if !p.expectPeek(TOKEN_LBRACE) {
		return nil
	}

	stmt.Fields = []*StructField{}

	for p.peekToken.Type != TOKEN_RBRACE && p.peekToken.Type != TOKEN_EOF {
		p.nextToken()

		if p.curToken.Type == TOKEN_NEWLINE {
			continue
		}

		if p.curToken.Type != TOKEN_IDENT {
			p.addError(fmt.Sprintf("expected field name, got %s", p.curToken.Literal))
			return nil
		}

		field := &StructField{Name: p.curToken.Literal}

		if !p.expectPeek(TOKEN_COLON) {
			return nil
		}

		p.nextToken()
		field.Type = p.parseTypeAnnotation()
		stmt.Fields = append(stmt.Fields, field)

		// Optional comma
		if p.peekToken.Type == TOKEN_COMMA {
			p.nextToken()
		}
	}

	if !p.expectPeek(TOKEN_RBRACE) {
		return nil
	}

	return stmt
}

// parseStructLiteral parses: StructName { field: value, ... }
func (p *Parser) parseStructLiteral(structName string) *StructLiteral {
	lit := &StructLiteral{
		Token:      p.curToken,
		StructName: structName,
		Fields:     make(map[string]Expression),
	}

	if !p.expectPeek(TOKEN_LBRACE) {
		return nil
	}

	for p.peekToken.Type != TOKEN_RBRACE && p.peekToken.Type != TOKEN_EOF {
		p.nextToken()

		if p.curToken.Type == TOKEN_NEWLINE {
			continue
		}

		if p.curToken.Type != TOKEN_IDENT {
			p.addError(fmt.Sprintf("expected field name, got %s", p.curToken.Literal))
			return nil
		}

		fieldName := p.curToken.Literal

		if !p.expectPeek(TOKEN_COLON) {
			return nil
		}

		p.nextToken()
		lit.Fields[fieldName] = p.parseExpression(LOWEST)

		// Optional comma
		if p.peekToken.Type == TOKEN_COMMA {
			p.nextToken()
		}
	}

	if !p.expectPeek(TOKEN_RBRACE) {
		return nil
	}

	return lit
}
