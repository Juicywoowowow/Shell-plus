package main

import (
	"fmt"
)

// Type represents a Shell++ type
type Type struct {
	Name     string
	ElemType *Type            // for arrays
	Fields   map[string]*Type // for structs
}

func (t *Type) String() string {
	if t.Name == "array" && t.ElemType != nil {
		return fmt.Sprintf("array<%s>", t.ElemType.String())
	}
	return t.Name
}

func (t *Type) Equals(other *Type) bool {
	if t.Name != other.Name {
		return false
	}
	if t.Name == "array" {
		if t.ElemType == nil && other.ElemType == nil {
			return true
		}
		if t.ElemType == nil || other.ElemType == nil {
			return false
		}
		return t.ElemType.Equals(other.ElemType)
	}
	return true
}

// Symbol represents a variable or function in the symbol table
type Symbol struct {
	Name         string
	Type         *Type
	IsFunction   bool
	IsStruct     bool
	Parameters   []*Type
	ReturnType   *Type
	StructFields map[string]*Type
}

// SymbolTable holds variable and function bindings
type SymbolTable struct {
	symbols map[string]*Symbol
	parent  *SymbolTable
}

func NewSymbolTable(parent *SymbolTable) *SymbolTable {
	return &SymbolTable{
		symbols: make(map[string]*Symbol),
		parent:  parent,
	}
}

func (st *SymbolTable) Define(name string, sym *Symbol) {
	st.symbols[name] = sym
}

func (st *SymbolTable) Resolve(name string) (*Symbol, bool) {
	sym, ok := st.symbols[name]
	if !ok && st.parent != nil {
		return st.parent.Resolve(name)
	}
	return sym, ok
}

// TypeChecker performs type checking on the AST
type TypeChecker struct {
	errors      []string
	scope       *SymbolTable
	structTypes map[string]*StructDefinition
}

// NewTypeChecker creates a new type checker
func NewTypeChecker() *TypeChecker {
	return &TypeChecker{
		errors:      []string{},
		scope:       NewSymbolTable(nil),
		structTypes: make(map[string]*StructDefinition),
	}
}

func (tc *TypeChecker) Errors() []string {
	return tc.errors
}

func (tc *TypeChecker) addError(line int, msg string) {
	tc.errors = append(tc.errors, fmt.Sprintf("Type error at line %d: %s", line, msg))
}

func (tc *TypeChecker) enterScope() {
	tc.scope = NewSymbolTable(tc.scope)
}

func (tc *TypeChecker) exitScope() {
	tc.scope = tc.scope.parent
}

// Check performs type checking on the program
func (tc *TypeChecker) Check(program *Program) {
	for _, stmt := range program.Statements {
		tc.checkStatement(stmt)
	}
}

func (tc *TypeChecker) checkStatement(stmt Statement) {
	switch s := stmt.(type) {
	case *LetStatement:
		tc.checkLetStatement(s)
	case *FunctionStatement:
		tc.checkFunctionStatement(s)
	case *ReturnStatement:
		tc.checkExpression(s.Value)
	case *IfStatement:
		tc.checkIfStatement(s)
	case *ForStatement:
		tc.checkForStatement(s)
	case *ForeachStatement:
		tc.checkForeachStatement(s)
	case *WhileStatement:
		tc.checkWhileStatement(s)
	case *TryStatement:
		tc.checkTryStatement(s)
	case *EchoStatement:
		tc.checkExpression(s.Value)
	case *ExitStatement:
		if s.Code != nil {
			exprType := tc.checkExpression(s.Code)
			if exprType != nil && exprType.Name != "int" {
				tc.addError(s.Token.Line, "exit code must be an integer")
			}
		}
	case *AssignStatement:
		tc.checkAssignStatement(s)
	case *IncrementStatement:
		tc.checkIncrementStatement(s)
	case *ExpressionStatement:
		tc.checkExpression(s.Expression)
	case *StructDefinition:
		tc.checkStructDefinition(s)
	}
}

func (tc *TypeChecker) checkLetStatement(s *LetStatement) {
	declaredType := tc.annotationToType(s.Type)
	exprType := tc.checkExpression(s.Value)

	if exprType != nil && declaredType != nil && !declaredType.Equals(exprType) {
		tc.addError(s.Token.Line, fmt.Sprintf(
			"cannot assign %s to variable of type %s",
			exprType.String(), declaredType.String(),
		))
	}

	tc.scope.Define(s.Name.Value, &Symbol{
		Name: s.Name.Value,
		Type: declaredType,
	})
}

func (tc *TypeChecker) checkFunctionStatement(s *FunctionStatement) {
	paramTypes := []*Type{}
	for _, p := range s.Parameters {
		paramTypes = append(paramTypes, tc.annotationToType(p.Type))
	}

	returnType := tc.annotationToType(s.ReturnType)

	tc.scope.Define(s.Name, &Symbol{
		Name:       s.Name,
		IsFunction: true,
		Parameters: paramTypes,
		ReturnType: returnType,
	})

	tc.enterScope()
	for i, p := range s.Parameters {
		tc.scope.Define(p.Name, &Symbol{
			Name: p.Name,
			Type: paramTypes[i],
		})
	}
	tc.checkBlockStatement(s.Body)
	tc.exitScope()
}

func (tc *TypeChecker) checkIfStatement(s *IfStatement) {
	condType := tc.checkExpression(s.Condition)
	if condType != nil && condType.Name != "bool" {
		tc.addError(s.Token.Line, "if condition must be a boolean")
	}

	tc.enterScope()
	tc.checkBlockStatement(s.Consequence)
	tc.exitScope()

	for _, elif := range s.ElifBlocks {
		elifCondType := tc.checkExpression(elif.Condition)
		if elifCondType != nil && elifCondType.Name != "bool" {
			tc.addError(s.Token.Line, "elif condition must be a boolean")
		}
		tc.enterScope()
		tc.checkBlockStatement(elif.Consequence)
		tc.exitScope()
	}

	if s.Alternative != nil {
		tc.enterScope()
		tc.checkBlockStatement(s.Alternative)
		tc.exitScope()
	}
}

func (tc *TypeChecker) checkForStatement(s *ForStatement) {
	tc.enterScope()
	if s.Init != nil {
		tc.checkStatement(s.Init)
	}
	if s.Condition != nil {
		condType := tc.checkExpression(s.Condition)
		if condType != nil && condType.Name != "bool" {
			tc.addError(s.Token.Line, "for condition must be a boolean")
		}
	}
	if s.Post != nil {
		tc.checkStatement(s.Post)
	}
	tc.checkBlockStatement(s.Body)
	tc.exitScope()
}

func (tc *TypeChecker) checkForeachStatement(s *ForeachStatement) {
	collType := tc.checkExpression(s.Collection)

	tc.enterScope()

	var elemType *Type
	if collType != nil && collType.Name == "array" && collType.ElemType != nil {
		elemType = collType.ElemType
	} else {
		elemType = &Type{Name: "string"}
	}

	tc.scope.Define(s.Variable, &Symbol{
		Name: s.Variable,
		Type: elemType,
	})

	tc.checkBlockStatement(s.Body)
	tc.exitScope()
}

func (tc *TypeChecker) checkWhileStatement(s *WhileStatement) {
	condType := tc.checkExpression(s.Condition)
	if condType != nil && condType.Name != "bool" {
		tc.addError(s.Token.Line, "while condition must be a boolean")
	}

	tc.enterScope()
	tc.checkBlockStatement(s.Body)
	tc.exitScope()
}

func (tc *TypeChecker) checkTryStatement(s *TryStatement) {
	tc.enterScope()
	tc.checkBlockStatement(s.TryBlock)
	tc.exitScope()

	tc.enterScope()
	tc.scope.Define(s.CatchVar, &Symbol{
		Name: s.CatchVar,
		Type: &Type{Name: "string"},
	})
	tc.checkBlockStatement(s.CatchBlock)
	tc.exitScope()

	if s.FinallyBlock != nil {
		tc.enterScope()
		tc.checkBlockStatement(s.FinallyBlock)
		tc.exitScope()
	}
}

func (tc *TypeChecker) checkAssignStatement(s *AssignStatement) {
	sym, ok := tc.scope.Resolve(s.Name)
	if !ok {
		tc.addError(s.Token.Line, fmt.Sprintf("undefined variable: %s", s.Name))
		return
	}

	exprType := tc.checkExpression(s.Value)

	if s.Operator == "+=" || s.Operator == "-=" {
		if sym.Type.Name != "int" {
			tc.addError(s.Token.Line, fmt.Sprintf("%s operator requires integer variable", s.Operator))
		}
		if exprType != nil && exprType.Name != "int" {
			tc.addError(s.Token.Line, fmt.Sprintf("%s operator requires integer operand", s.Operator))
		}
	} else if exprType != nil && sym.Type != nil && !sym.Type.Equals(exprType) {
		tc.addError(s.Token.Line, fmt.Sprintf(
			"cannot assign %s to variable of type %s",
			exprType.String(), sym.Type.String(),
		))
	}
}

func (tc *TypeChecker) checkIncrementStatement(s *IncrementStatement) {
	sym, ok := tc.scope.Resolve(s.Name)
	if !ok {
		tc.addError(s.Token.Line, fmt.Sprintf("undefined variable: %s", s.Name))
		return
	}
	if sym.Type.Name != "int" {
		tc.addError(s.Token.Line, fmt.Sprintf("%s requires integer variable", s.Operator))
	}
}

func (tc *TypeChecker) checkBlockStatement(block *BlockStatement) {
	for _, stmt := range block.Statements {
		tc.checkStatement(stmt)
	}
}

func (tc *TypeChecker) checkExpression(expr Expression) *Type {
	if expr == nil {
		return nil
	}

	switch e := expr.(type) {
	case *Identifier:
		sym, ok := tc.scope.Resolve(e.Value)
		if !ok {
			return nil
		}
		return sym.Type
	case *IntegerLiteral:
		return &Type{Name: "int"}
	case *StringLiteral:
		return &Type{Name: "string"}
	case *BooleanLiteral:
		return &Type{Name: "bool"}
	case *ArrayLiteral:
		var elemType *Type
		for _, elem := range e.Elements {
			t := tc.checkExpression(elem)
			if elemType == nil {
				elemType = t
			} else if t != nil && !elemType.Equals(t) {
				return &Type{Name: "array"}
			}
		}
		return &Type{Name: "array", ElemType: elemType}
	case *VariableRef:
		sym, ok := tc.scope.Resolve(e.Name)
		if !ok {
			return nil
		}
		return sym.Type
	case *BinaryExpression:
		return tc.checkBinaryExpression(e)
	case *UnaryExpression:
		return tc.checkUnaryExpression(e)
	case *CallExpression:
		return tc.checkCallExpression(e)
	case *CommandSubstitution:
		return &Type{Name: "string"}
	case *StructLiteral:
		return tc.checkStructLiteral(e)
	case *FieldAccess:
		return tc.checkFieldAccess(e)
	}

	return nil
}

func (tc *TypeChecker) checkBinaryExpression(e *BinaryExpression) *Type {
	leftType := tc.checkExpression(e.Left)
	rightType := tc.checkExpression(e.Right)

	switch e.Operator {
	case "+", "-", "*", "/", "%":
		if leftType != nil && leftType.Name != "int" {
			tc.addError(e.Token.Line, fmt.Sprintf("operator %s requires integer operands", e.Operator))
		}
		if rightType != nil && rightType.Name != "int" {
			tc.addError(e.Token.Line, fmt.Sprintf("operator %s requires integer operands", e.Operator))
		}
		return &Type{Name: "int"}
	case "<", ">", "<=", ">=":
		if leftType != nil && leftType.Name != "int" {
			tc.addError(e.Token.Line, fmt.Sprintf("operator %s requires integer operands", e.Operator))
		}
		if rightType != nil && rightType.Name != "int" {
			tc.addError(e.Token.Line, fmt.Sprintf("operator %s requires integer operands", e.Operator))
		}
		return &Type{Name: "bool"}
	case "==", "!=":
		if leftType != nil && rightType != nil && !leftType.Equals(rightType) {
			tc.addError(e.Token.Line, "cannot compare values of different types")
		}
		return &Type{Name: "bool"}
	case "&&", "||":
		if leftType != nil && leftType.Name != "bool" {
			tc.addError(e.Token.Line, fmt.Sprintf("operator %s requires boolean operands", e.Operator))
		}
		if rightType != nil && rightType.Name != "bool" {
			tc.addError(e.Token.Line, fmt.Sprintf("operator %s requires boolean operands", e.Operator))
		}
		return &Type{Name: "bool"}
	}

	return nil
}

func (tc *TypeChecker) checkUnaryExpression(e *UnaryExpression) *Type {
	rightType := tc.checkExpression(e.Right)

	switch e.Operator {
	case "!":
		if rightType != nil && rightType.Name != "bool" {
			tc.addError(e.Token.Line, "operator ! requires boolean operand")
		}
		return &Type{Name: "bool"}
	case "-":
		if rightType != nil && rightType.Name != "int" {
			tc.addError(e.Token.Line, "unary - requires integer operand")
		}
		return &Type{Name: "int"}
	}

	return nil
}

func (tc *TypeChecker) checkCallExpression(e *CallExpression) *Type {
	sym, ok := tc.scope.Resolve(e.Function)
	if !ok {
		// Built-in functions - allow them
		return nil
	}

	if !sym.IsFunction {
		tc.addError(e.Token.Line, fmt.Sprintf("%s is not a function", e.Function))
		return nil
	}

	if len(e.Arguments) != len(sym.Parameters) {
		tc.addError(e.Token.Line, fmt.Sprintf(
			"function %s expects %d arguments, got %d",
			e.Function, len(sym.Parameters), len(e.Arguments),
		))
	}

	for i, arg := range e.Arguments {
		argType := tc.checkExpression(arg)
		if i < len(sym.Parameters) && argType != nil && sym.Parameters[i] != nil {
			if !sym.Parameters[i].Equals(argType) {
				tc.addError(e.Token.Line, fmt.Sprintf(
					"argument %d: expected %s, got %s",
					i+1, sym.Parameters[i].String(), argType.String(),
				))
			}
		}
	}

	return sym.ReturnType
}

func (tc *TypeChecker) annotationToType(ann *TypeAnnotation) *Type {
	if ann == nil {
		return nil
	}

	t := &Type{Name: ann.Name}
	if ann.ElemType != nil {
		t.ElemType = tc.annotationToType(ann.ElemType)
	}
	// For struct types, add field info
	if structDef, ok := tc.structTypes[ann.Name]; ok {
		t.Fields = make(map[string]*Type)
		for _, field := range structDef.Fields {
			t.Fields[field.Name] = tc.annotationToType(field.Type)
		}
	}
	return t
}

// checkStructDefinition registers a struct type
func (tc *TypeChecker) checkStructDefinition(s *StructDefinition) {
	tc.structTypes[s.Name] = s

	fields := make(map[string]*Type)
	for _, field := range s.Fields {
		fields[field.Name] = tc.annotationToType(field.Type)
	}

	tc.scope.Define(s.Name, &Symbol{
		Name:         s.Name,
		IsStruct:     true,
		StructFields: fields,
	})
}

// checkStructLiteral type-checks a struct literal
func (tc *TypeChecker) checkStructLiteral(e *StructLiteral) *Type {
	structDef, ok := tc.structTypes[e.StructName]
	if !ok {
		tc.addError(e.Token.Line, fmt.Sprintf("undefined struct type: %s", e.StructName))
		return nil
	}

	// Check field types
	fieldTypes := make(map[string]*Type)
	for _, field := range structDef.Fields {
		fieldTypes[field.Name] = tc.annotationToType(field.Type)
	}

	for name, value := range e.Fields {
		expectedType, ok := fieldTypes[name]
		if !ok {
			tc.addError(e.Token.Line, fmt.Sprintf("unknown field '%s' in struct %s", name, e.StructName))
			continue
		}
		actualType := tc.checkExpression(value)
		if actualType != nil && expectedType != nil && !expectedType.Equals(actualType) {
			tc.addError(e.Token.Line, fmt.Sprintf(
				"field '%s': expected %s, got %s",
				name, expectedType.String(), actualType.String(),
			))
		}
	}

	return &Type{Name: e.StructName, Fields: fieldTypes}
}

// checkFieldAccess type-checks field access (expr.field)
func (tc *TypeChecker) checkFieldAccess(e *FieldAccess) *Type {
	objType := tc.checkExpression(e.Object)
	if objType == nil {
		return nil
	}

	// Look up the struct type
	structDef, ok := tc.structTypes[objType.Name]
	if !ok {
		tc.addError(e.Token.Line, fmt.Sprintf("type %s has no fields", objType.Name))
		return nil
	}

	// Find the field
	for _, field := range structDef.Fields {
		if field.Name == e.Field {
			return tc.annotationToType(field.Type)
		}
	}

	tc.addError(e.Token.Line, fmt.Sprintf("struct %s has no field '%s'", objType.Name, e.Field))
	return nil
}
