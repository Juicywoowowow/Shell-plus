package main

// TokenType represents the type of a token
type TokenType int

const (
	// Special tokens
	TOKEN_EOF TokenType = iota
	TOKEN_ILLEGAL

	// Identifiers and literals
	TOKEN_IDENT
	TOKEN_INT
	TOKEN_STRING
	TOKEN_BOOL

	// Operators
	TOKEN_ASSIGN      // =
	TOKEN_DECLARE     // :=
	TOKEN_PLUS        // +
	TOKEN_MINUS       // -
	TOKEN_STAR        // *
	TOKEN_SLASH       // /
	TOKEN_PERCENT     // %
	TOKEN_LT          // <
	TOKEN_GT          // >
	TOKEN_LE          // <=
	TOKEN_GE          // >=
	TOKEN_EQ          // ==
	TOKEN_NE          // !=
	TOKEN_AND         // &&
	TOKEN_OR          // ||
	TOKEN_NOT         // !
	TOKEN_PLUSPLUS    // ++
	TOKEN_MINUSMINUS  // --
	TOKEN_PLUSASSIGN  // +=
	TOKEN_MINUSASSIGN // -=

	// Delimiters
	TOKEN_LPAREN   // (
	TOKEN_RPAREN   // )
	TOKEN_LBRACE   // {
	TOKEN_RBRACE   // }
	TOKEN_LBRACKET // [
	TOKEN_RBRACKET // ]
	TOKEN_COMMA    // ,
	TOKEN_COLON    // :
	TOKEN_SEMI     // ;
	TOKEN_DOLLAR   // $
	TOKEN_DOT      // .
	TOKEN_NEWLINE  // \n

	// Keywords
	TOKEN_LET
	TOKEN_FUNC
	TOKEN_RETURN
	TOKEN_IF
	TOKEN_ELIF
	TOKEN_ELSE
	TOKEN_FOR
	TOKEN_FOREACH
	TOKEN_IN
	TOKEN_WHILE
	TOKEN_TRY
	TOKEN_CATCH
	TOKEN_FINALLY
	TOKEN_TRUE
	TOKEN_FALSE
	TOKEN_STRUCT
	TOKEN_ECHO
	TOKEN_EXIT

	// Types
	TOKEN_TYPE_STRING
	TOKEN_TYPE_INT
	TOKEN_TYPE_BOOL
	TOKEN_TYPE_ARRAY
)

var keywords = map[string]TokenType{
	"let":     TOKEN_LET,
	"func":    TOKEN_FUNC,
	"return":  TOKEN_RETURN,
	"if":      TOKEN_IF,
	"elif":    TOKEN_ELIF,
	"else":    TOKEN_ELSE,
	"for":     TOKEN_FOR,
	"foreach": TOKEN_FOREACH,
	"in":      TOKEN_IN,
	"while":   TOKEN_WHILE,
	"try":     TOKEN_TRY,
	"catch":   TOKEN_CATCH,
	"finally": TOKEN_FINALLY,
	"true":    TOKEN_TRUE,
	"false":   TOKEN_FALSE,
	"struct":  TOKEN_STRUCT,
	"echo":    TOKEN_ECHO,
	"exit":    TOKEN_EXIT,
	"string":  TOKEN_TYPE_STRING,
	"int":     TOKEN_TYPE_INT,
	"bool":    TOKEN_TYPE_BOOL,
	"array":   TOKEN_TYPE_ARRAY,
}

// Token represents a lexical token
type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

// LookupIdent checks if an identifier is a keyword
func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return TOKEN_IDENT
}

// String returns the string representation of a token type
func (t TokenType) String() string {
	names := map[TokenType]string{
		TOKEN_EOF:         "EOF",
		TOKEN_ILLEGAL:     "ILLEGAL",
		TOKEN_IDENT:       "IDENT",
		TOKEN_INT:         "INT",
		TOKEN_STRING:      "STRING",
		TOKEN_ASSIGN:      "=",
		TOKEN_DECLARE:     ":=",
		TOKEN_PLUS:        "+",
		TOKEN_MINUS:       "-",
		TOKEN_STAR:        "*",
		TOKEN_SLASH:       "/",
		TOKEN_LT:          "<",
		TOKEN_GT:          ">",
		TOKEN_LE:          "<=",
		TOKEN_GE:          ">=",
		TOKEN_EQ:          "==",
		TOKEN_NE:          "!=",
		TOKEN_AND:         "&&",
		TOKEN_OR:          "||",
		TOKEN_NOT:         "!",
		TOKEN_LPAREN:      "(",
		TOKEN_RPAREN:      ")",
		TOKEN_LBRACE:      "{",
		TOKEN_RBRACE:      "}",
		TOKEN_LBRACKET:    "[",
		TOKEN_RBRACKET:    "]",
		TOKEN_COMMA:       ",",
		TOKEN_COLON:       ":",
		TOKEN_SEMI:        ";",
		TOKEN_DOT:         ".",
		TOKEN_DOLLAR:      "$",
		TOKEN_LET:         "let",
		TOKEN_FUNC:        "func",
		TOKEN_RETURN:      "return",
		TOKEN_IF:          "if",
		TOKEN_ELIF:        "elif",
		TOKEN_ELSE:        "else",
		TOKEN_FOR:         "for",
		TOKEN_FOREACH:     "foreach",
		TOKEN_IN:          "in",
		TOKEN_WHILE:       "while",
		TOKEN_TRY:         "try",
		TOKEN_CATCH:       "catch",
		TOKEN_FINALLY:     "finally",
		TOKEN_TYPE_STRING: "string",
		TOKEN_TYPE_INT:    "int",
		TOKEN_TYPE_BOOL:   "bool",
		TOKEN_TYPE_ARRAY:  "array",
	}
	if name, ok := names[t]; ok {
		return name
	}
	return "UNKNOWN"
}
