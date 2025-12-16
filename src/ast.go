package main

// Node is the interface for all AST nodes
type Node interface {
	TokenLiteral() string
}

// Statement represents a statement node
type Statement interface {
	Node
	statementNode()
}

// Expression represents an expression node
type Expression interface {
	Node
	expressionNode()
}

// Program is the root of every AST
type Program struct {
	Statements []Statement
}

func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	}
	return ""
}

// TypeAnnotation represents a type annotation
type TypeAnnotation struct {
	Name     string          // "string", "int", "bool", "array"
	ElemType *TypeAnnotation // for array<T>
}

// LetStatement represents: let x: type = value
type LetStatement struct {
	Token Token
	Name  *Identifier
	Type  *TypeAnnotation
	Value Expression
}

func (ls *LetStatement) statementNode()       {}
func (ls *LetStatement) TokenLiteral() string { return ls.Token.Literal }

// Identifier represents a variable name
type Identifier struct {
	Token Token
	Value string
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }

// IntegerLiteral represents an integer
type IntegerLiteral struct {
	Token Token
	Value int64
}

func (il *IntegerLiteral) expressionNode()      {}
func (il *IntegerLiteral) TokenLiteral() string { return il.Token.Literal }

// StringLiteral represents a string
type StringLiteral struct {
	Token Token
	Value string
}

func (sl *StringLiteral) expressionNode()      {}
func (sl *StringLiteral) TokenLiteral() string { return sl.Token.Literal }

// BooleanLiteral represents true/false
type BooleanLiteral struct {
	Token Token
	Value bool
}

func (bl *BooleanLiteral) expressionNode()      {}
func (bl *BooleanLiteral) TokenLiteral() string { return bl.Token.Literal }

// ArrayLiteral represents [a, b, c]
type ArrayLiteral struct {
	Token    Token
	Elements []Expression
}

func (al *ArrayLiteral) expressionNode()      {}
func (al *ArrayLiteral) TokenLiteral() string { return al.Token.Literal }

// VariableRef represents $variable
type VariableRef struct {
	Token Token
	Name  string
}

func (vr *VariableRef) expressionNode()      {}
func (vr *VariableRef) TokenLiteral() string { return vr.Token.Literal }

// BinaryExpression represents: left op right
type BinaryExpression struct {
	Token    Token
	Left     Expression
	Operator string
	Right    Expression
}

func (be *BinaryExpression) expressionNode()      {}
func (be *BinaryExpression) TokenLiteral() string { return be.Token.Literal }

// UnaryExpression represents: op expr
type UnaryExpression struct {
	Token    Token
	Operator string
	Right    Expression
}

func (ue *UnaryExpression) expressionNode()      {}
func (ue *UnaryExpression) TokenLiteral() string { return ue.Token.Literal }

// CallExpression represents: function(args)
type CallExpression struct {
	Token     Token
	Function  string
	Arguments []Expression
}

func (ce *CallExpression) expressionNode()      {}
func (ce *CallExpression) TokenLiteral() string { return ce.Token.Literal }

// CommandSubstitution represents: $(command)
type CommandSubstitution struct {
	Token   Token
	Command string
}

func (cs *CommandSubstitution) expressionNode()      {}
func (cs *CommandSubstitution) TokenLiteral() string { return cs.Token.Literal }

// FunctionStatement represents: func name(params): returnType { body }
type FunctionStatement struct {
	Token      Token
	Name       string
	Parameters []*Parameter
	ReturnType *TypeAnnotation
	Body       *BlockStatement
}

func (fs *FunctionStatement) statementNode()       {}
func (fs *FunctionStatement) TokenLiteral() string { return fs.Token.Literal }

// Parameter represents a function parameter
type Parameter struct {
	Name string
	Type *TypeAnnotation
}

// BlockStatement represents { statements }
type BlockStatement struct {
	Token      Token
	Statements []Statement
}

func (bs *BlockStatement) statementNode()       {}
func (bs *BlockStatement) TokenLiteral() string { return bs.Token.Literal }

// ReturnStatement represents: return expr
type ReturnStatement struct {
	Token Token
	Value Expression
}

func (rs *ReturnStatement) statementNode()       {}
func (rs *ReturnStatement) TokenLiteral() string { return rs.Token.Literal }

// IfStatement represents: if (cond) { } elif (cond) { } else { }
type IfStatement struct {
	Token       Token
	Condition   Expression
	Consequence *BlockStatement
	ElifBlocks  []*ElifBlock
	Alternative *BlockStatement
}

func (is *IfStatement) statementNode()       {}
func (is *IfStatement) TokenLiteral() string { return is.Token.Literal }

// ElifBlock represents an elif clause
type ElifBlock struct {
	Condition   Expression
	Consequence *BlockStatement
}

// ForStatement represents: for (init; cond; post) { body }
type ForStatement struct {
	Token     Token
	Init      Statement
	Condition Expression
	Post      Statement
	Body      *BlockStatement
}

func (fs *ForStatement) statementNode()       {}
func (fs *ForStatement) TokenLiteral() string { return fs.Token.Literal }

// ForeachStatement represents: foreach item in collection { body }
type ForeachStatement struct {
	Token      Token
	Variable   string
	Collection Expression
	Body       *BlockStatement
}

func (fs *ForeachStatement) statementNode()       {}
func (fs *ForeachStatement) TokenLiteral() string { return fs.Token.Literal }

// WhileStatement represents: while (cond) { body }
type WhileStatement struct {
	Token     Token
	Condition Expression
	Body      *BlockStatement
}

func (ws *WhileStatement) statementNode()       {}
func (ws *WhileStatement) TokenLiteral() string { return ws.Token.Literal }

// TryStatement represents: try { } catch (err) { } finally { }
type TryStatement struct {
	Token        Token
	TryBlock     *BlockStatement
	CatchVar     string
	CatchBlock   *BlockStatement
	FinallyBlock *BlockStatement
}

func (ts *TryStatement) statementNode()       {}
func (ts *TryStatement) TokenLiteral() string { return ts.Token.Literal }

// ExpressionStatement wraps an expression as a statement
type ExpressionStatement struct {
	Token      Token
	Expression Expression
}

func (es *ExpressionStatement) statementNode()       {}
func (es *ExpressionStatement) TokenLiteral() string { return es.Token.Literal }

// EchoStatement represents: echo expr
type EchoStatement struct {
	Token Token
	Value Expression
}

func (es *EchoStatement) statementNode()       {}
func (es *EchoStatement) TokenLiteral() string { return es.Token.Literal }

// ExitStatement represents: exit code
type ExitStatement struct {
	Token Token
	Code  Expression
}

func (es *ExitStatement) statementNode()       {}
func (es *ExitStatement) TokenLiteral() string { return es.Token.Literal }

// AssignStatement represents: variable = value or variable += value
type AssignStatement struct {
	Token    Token
	Name     string
	Operator string // "=", "+=", "-="
	Value    Expression
}

func (as *AssignStatement) statementNode()       {}
func (as *AssignStatement) TokenLiteral() string { return as.Token.Literal }

// IncrementStatement represents: variable++ or variable--
type IncrementStatement struct {
	Token    Token
	Name     string
	Operator string // "++" or "--"
}

func (is *IncrementStatement) statementNode()       {}
func (is *IncrementStatement) TokenLiteral() string { return is.Token.Literal }

// StructField represents a field in a struct definition
type StructField struct {
	Name string
	Type *TypeAnnotation
}

// StructDefinition represents: struct Name { field: type, ... }
type StructDefinition struct {
	Token  Token
	Name   string
	Fields []*StructField
}

func (sd *StructDefinition) statementNode()       {}
func (sd *StructDefinition) TokenLiteral() string { return sd.Token.Literal }

// StructLiteral represents: StructName { field: value, ... }
type StructLiteral struct {
	Token      Token
	StructName string
	Fields     map[string]Expression
}

func (sl *StructLiteral) expressionNode()      {}
func (sl *StructLiteral) TokenLiteral() string { return sl.Token.Literal }

// FieldAccess represents: expr.field
type FieldAccess struct {
	Token  Token
	Object Expression
	Field  string
}

func (fa *FieldAccess) expressionNode()      {}
func (fa *FieldAccess) TokenLiteral() string { return fa.Token.Literal }
