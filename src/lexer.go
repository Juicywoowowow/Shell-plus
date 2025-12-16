package main

// Lexer tokenizes Shell++ source code
type Lexer struct {
	input   string
	pos     int
	readPos int
	ch      byte
	line    int
	column  int
}

// NewLexer creates a new lexer for the given input
func NewLexer(input string) *Lexer {
	l := &Lexer{input: input, line: 1, column: 0}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.readPos >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPos]
	}
	l.pos = l.readPos
	l.readPos++
	l.column++
	if l.ch == '\n' {
		l.line++
		l.column = 0
	}
}

func (l *Lexer) peekChar() byte {
	if l.readPos >= len(l.input) {
		return 0
	}
	return l.input[l.readPos]
}

// NextToken returns the next token from the input
func (l *Lexer) NextToken() Token {
	var tok Token

	l.skipWhitespace()

	tok.Line = l.line
	tok.Column = l.column

	switch l.ch {
	case '=':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: TOKEN_EQ, Literal: "==", Line: tok.Line, Column: tok.Column}
		} else {
			tok = Token{Type: TOKEN_ASSIGN, Literal: "=", Line: tok.Line, Column: tok.Column}
		}
	case '+':
		if l.peekChar() == '+' {
			l.readChar()
			tok = Token{Type: TOKEN_PLUSPLUS, Literal: "++", Line: tok.Line, Column: tok.Column}
		} else if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: TOKEN_PLUSASSIGN, Literal: "+=", Line: tok.Line, Column: tok.Column}
		} else {
			tok = Token{Type: TOKEN_PLUS, Literal: "+", Line: tok.Line, Column: tok.Column}
		}
	case '-':
		if l.peekChar() == '-' {
			l.readChar()
			tok = Token{Type: TOKEN_MINUSMINUS, Literal: "--", Line: tok.Line, Column: tok.Column}
		} else if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: TOKEN_MINUSASSIGN, Literal: "-=", Line: tok.Line, Column: tok.Column}
		} else {
			tok = Token{Type: TOKEN_MINUS, Literal: "-", Line: tok.Line, Column: tok.Column}
		}
	case '*':
		tok = Token{Type: TOKEN_STAR, Literal: "*", Line: tok.Line, Column: tok.Column}
	case '/':
		if l.peekChar() == '/' {
			l.skipLineComment()
			return l.NextToken()
		}
		tok = Token{Type: TOKEN_SLASH, Literal: "/", Line: tok.Line, Column: tok.Column}
	case '%':
		tok = Token{Type: TOKEN_PERCENT, Literal: "%", Line: tok.Line, Column: tok.Column}
	case '<':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: TOKEN_LE, Literal: "<=", Line: tok.Line, Column: tok.Column}
		} else {
			tok = Token{Type: TOKEN_LT, Literal: "<", Line: tok.Line, Column: tok.Column}
		}
	case '>':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: TOKEN_GE, Literal: ">=", Line: tok.Line, Column: tok.Column}
		} else {
			tok = Token{Type: TOKEN_GT, Literal: ">", Line: tok.Line, Column: tok.Column}
		}
	case '!':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: TOKEN_NE, Literal: "!=", Line: tok.Line, Column: tok.Column}
		} else {
			tok = Token{Type: TOKEN_NOT, Literal: "!", Line: tok.Line, Column: tok.Column}
		}
	case '&':
		if l.peekChar() == '&' {
			l.readChar()
			tok = Token{Type: TOKEN_AND, Literal: "&&", Line: tok.Line, Column: tok.Column}
		} else {
			tok = Token{Type: TOKEN_ILLEGAL, Literal: string(l.ch), Line: tok.Line, Column: tok.Column}
		}
	case '|':
		if l.peekChar() == '|' {
			l.readChar()
			tok = Token{Type: TOKEN_OR, Literal: "||", Line: tok.Line, Column: tok.Column}
		} else {
			tok = Token{Type: TOKEN_ILLEGAL, Literal: string(l.ch), Line: tok.Line, Column: tok.Column}
		}
	case '(':
		tok = Token{Type: TOKEN_LPAREN, Literal: "(", Line: tok.Line, Column: tok.Column}
	case ')':
		tok = Token{Type: TOKEN_RPAREN, Literal: ")", Line: tok.Line, Column: tok.Column}
	case '{':
		tok = Token{Type: TOKEN_LBRACE, Literal: "{", Line: tok.Line, Column: tok.Column}
	case '}':
		tok = Token{Type: TOKEN_RBRACE, Literal: "}", Line: tok.Line, Column: tok.Column}
	case '[':
		tok = Token{Type: TOKEN_LBRACKET, Literal: "[", Line: tok.Line, Column: tok.Column}
	case ']':
		tok = Token{Type: TOKEN_RBRACKET, Literal: "]", Line: tok.Line, Column: tok.Column}
	case ',':
		tok = Token{Type: TOKEN_COMMA, Literal: ",", Line: tok.Line, Column: tok.Column}
	case ':':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: TOKEN_DECLARE, Literal: ":=", Line: tok.Line, Column: tok.Column}
		} else {
			tok = Token{Type: TOKEN_COLON, Literal: ":", Line: tok.Line, Column: tok.Column}
		}
	case ';':
		tok = Token{Type: TOKEN_SEMI, Literal: ";", Line: tok.Line, Column: tok.Column}
	case '$':
		tok = Token{Type: TOKEN_DOLLAR, Literal: "$", Line: tok.Line, Column: tok.Column}
	case '.':
		tok = Token{Type: TOKEN_DOT, Literal: ".", Line: tok.Line, Column: tok.Column}
	case '"':
		tok.Type = TOKEN_STRING
		tok.Literal = l.readString()
	case '\n':
		tok = Token{Type: TOKEN_NEWLINE, Literal: "\\n", Line: tok.Line, Column: tok.Column}
	case 0:
		tok = Token{Type: TOKEN_EOF, Literal: "", Line: tok.Line, Column: tok.Column}
	default:
		if isLetter(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = LookupIdent(tok.Literal)
			return tok
		} else if isDigit(l.ch) {
			tok.Type = TOKEN_INT
			tok.Literal = l.readNumber()
			return tok
		} else {
			tok = Token{Type: TOKEN_ILLEGAL, Literal: string(l.ch), Line: tok.Line, Column: tok.Column}
		}
	}

	l.readChar()
	return tok
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\r' {
		l.readChar()
	}
}

func (l *Lexer) skipLineComment() {
	for l.ch != '\n' && l.ch != 0 {
		l.readChar()
	}
}

func (l *Lexer) readIdentifier() string {
	pos := l.pos
	for isLetter(l.ch) || isDigit(l.ch) || l.ch == '_' {
		l.readChar()
	}
	return l.input[pos:l.pos]
}

func (l *Lexer) readNumber() string {
	pos := l.pos
	for isDigit(l.ch) {
		l.readChar()
	}
	return l.input[pos:l.pos]
}

func (l *Lexer) readString() string {
	l.readChar() // skip opening quote
	pos := l.pos
	for l.ch != '"' && l.ch != 0 {
		if l.ch == '\\' {
			l.readChar() // skip escape char
		}
		l.readChar()
	}
	return l.input[pos:l.pos]
}

func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}
