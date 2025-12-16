package main

import (
	"fmt"
)

// CompileError represents a compilation error
type CompileError struct {
	Line    int
	Column  int
	Message string
	Phase   string // "lexer", "parser", "typechecker"
}

func (e *CompileError) Error() string {
	return fmt.Sprintf("%s error at line %d, col %d: %s", e.Phase, e.Line, e.Column, e.Message)
}

// ErrorList is a collection of errors
type ErrorList struct {
	errors []*CompileError
}

func NewErrorList() *ErrorList {
	return &ErrorList{errors: []*CompileError{}}
}

func (el *ErrorList) Add(phase string, line, col int, msg string) {
	el.errors = append(el.errors, &CompileError{
		Line:    line,
		Column:  col,
		Message: msg,
		Phase:   phase,
	})
}

func (el *ErrorList) HasErrors() bool {
	return len(el.errors) > 0
}

func (el *ErrorList) Errors() []*CompileError {
	return el.errors
}

func (el *ErrorList) Print() {
	for _, err := range el.errors {
		fmt.Println(err.Error())
	}
}
