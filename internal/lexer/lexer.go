package lexer

import "unicode"

type TokenType string

const (
	ILLEGAL TokenType = "ILLEGAL"
	EOF     TokenType = "EOF"

	IDENT  TokenType = "IDENT"
	INT    TokenType = "INT"
	STRING TokenType = "STRING"

	ASSIGN     TokenType = "="
	PLUS       TokenType = "+"
	MINUS      TokenType = "-"
	ASTERISK   TokenType = "*"
	SLASH      TokenType = "/"
	PERCENT    TokenType = "%"
	PLUS_EQ    TokenType = "+="
	MINUS_EQ   TokenType = "-="
	STAR_EQ    TokenType = "*="
	SLASH_EQ   TokenType = "/="
	PERCENT_EQ TokenType = "%="
	ARROW      TokenType = "->"
	BANG       TokenType = "!"
	LT         TokenType = "<"
	GT         TokenType = ">"
	LTE        TokenType = "<="
	GTE        TokenType = ">="
	EQ         TokenType = "=="
	NOT_EQ     TokenType = "!="
	AND        TokenType = "&&"
	OR         TokenType = "||"

	COMMA     TokenType = ","
	SEMICOLON TokenType = ";"
	COLON     TokenType = ":"
	DOT       TokenType = "."
	LPAREN    TokenType = "("
	RPAREN    TokenType = ")"
	LBRACE    TokenType = "{"
	RBRACE    TokenType = "}"
	LBRACKET  TokenType = "["
	RBRACKET  TokenType = "]"

	FN       TokenType = "FN"
	LET      TokenType = "LET"
	IF       TokenType = "IF"
	ELSE     TokenType = "ELSE"
	RETURN   TokenType = "RETURN"
	PRINT    TokenType = "PRINT"
	WHILE    TokenType = "WHILE"
	EXTERN   TokenType = "EXTERN"
	IMPORT_C TokenType = "IMPORT_C"
	STRUCT   TokenType = "STRUCT"
	FOR      TokenType = "FOR"
	TRUE     TokenType = "TRUE"
	FALSE    TokenType = "FALSE"
	BREAK    TokenType = "BREAK"
	CONTINUE TokenType = "CONTINUE"
)

type Token struct {
	Type    TokenType
	Literal string
	Line    int
}

var keywords = map[string]TokenType{
	"fn":       FN,
	"let":      LET,
	"if":       IF,
	"else":     ELSE,
	"return":   RETURN,
	"print":    PRINT,
	"while":    WHILE,
	"extern":   EXTERN,
	"import_c": IMPORT_C,
	"struct":   STRUCT,
	"for":      FOR,
	"true":     TRUE,
	"false":    FALSE,
	"break":    BREAK,
	"continue": CONTINUE,
}

type Lexer struct {
	input   string
	pos     int
	readPos int
	ch      byte
	line    int
}

func New(input string) *Lexer {
	l := &Lexer{input: input, line: 1}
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
}

func (l *Lexer) peekChar() byte {
	if l.readPos >= len(l.input) {
		return 0
	}
	return l.input[l.readPos]
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespaceAndComments()

	var tok Token
	tok.Line = l.line

	switch l.ch {
	case '=':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = Token{Type: EQ, Literal: string(ch) + string(l.ch), Line: l.line}
		} else {
			tok = newToken(ASSIGN, l.ch, l.line)
		}
	case '!':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = Token{Type: NOT_EQ, Literal: string(ch) + string(l.ch), Line: l.line}
		} else {
			tok = newToken(BANG, l.ch, l.line)
		}
	case '&':
		if l.peekChar() == '&' {
			l.readChar()
			tok = Token{Type: AND, Literal: "&&", Line: l.line}
		} else {
			tok = newToken(ILLEGAL, l.ch, l.line)
		}
	case '|':
		if l.peekChar() == '|' {
			l.readChar()
			tok = Token{Type: OR, Literal: "||", Line: l.line}
		} else {
			tok = newToken(ILLEGAL, l.ch, l.line)
		}
	case '+':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: PLUS_EQ, Literal: "+=", Line: l.line}
		} else {
			tok = newToken(PLUS, l.ch, l.line)
		}
	case '-':
		if l.peekChar() == '>' {
			l.readChar()
			tok = Token{Type: ARROW, Literal: "->", Line: l.line}
		} else if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: MINUS_EQ, Literal: "-=", Line: l.line}
		} else {
			tok = newToken(MINUS, l.ch, l.line)
		}
	case '*':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: STAR_EQ, Literal: "*=", Line: l.line}
		} else {
			tok = newToken(ASTERISK, l.ch, l.line)
		}
	case '/':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: SLASH_EQ, Literal: "/=", Line: l.line}
		} else {
			tok = newToken(SLASH, l.ch, l.line)
		}
	case '%':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: PERCENT_EQ, Literal: "%=", Line: l.line}
		} else {
			tok = newToken(PERCENT, l.ch, l.line)
		}
	case '<':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: LTE, Literal: "<=", Line: l.line}
		} else {
			tok = newToken(LT, l.ch, l.line)
		}
	case '>':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: GTE, Literal: ">=", Line: l.line}
		} else {
			tok = newToken(GT, l.ch, l.line)
		}
	case ',':
		tok = newToken(COMMA, l.ch, l.line)
	case ';':
		tok = newToken(SEMICOLON, l.ch, l.line)
	case ':':
		tok = newToken(COLON, l.ch, l.line)
	case '.':
		tok = newToken(DOT, l.ch, l.line)
	case '(':
		tok = newToken(LPAREN, l.ch, l.line)
	case ')':
		tok = newToken(RPAREN, l.ch, l.line)
	case '{':
		tok = newToken(LBRACE, l.ch, l.line)
	case '}':
		tok = newToken(RBRACE, l.ch, l.line)
	case '[':
		tok = newToken(LBRACKET, l.ch, l.line)
	case ']':
		tok = newToken(RBRACKET, l.ch, l.line)
	case '"':
		tok.Type = STRING
		tok.Literal = l.readString()
	case 0:
		tok.Literal = ""
		tok.Type = EOF
	default:
		if isLetter(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = lookupIdent(tok.Literal)
			return tok
		} else if isDigit(l.ch) {
			tok.Literal = l.readNumber()
			tok.Type = INT
			return tok
		} else {
			tok = newToken(ILLEGAL, l.ch, l.line)
		}
	}

	l.readChar()
	return tok
}

func (l *Lexer) skipWhitespaceAndComments() {
	for {
		for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
			if l.ch == '\n' {
				l.line++
			}
			l.readChar()
		}
		if l.ch == '/' && l.peekChar() == '/' {
			for l.ch != '\n' && l.ch != 0 {
				l.readChar()
			}
			continue
		}
		break
	}
}

func (l *Lexer) readIdentifier() string {
	start := l.pos
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	return l.input[start:l.pos]
}

func (l *Lexer) readNumber() string {
	start := l.pos
	for isDigit(l.ch) {
		l.readChar()
	}
	return l.input[start:l.pos]
}

func (l *Lexer) readString() string {
	start := l.pos + 1
	for {
		l.readChar()
		if l.ch == '"' || l.ch == 0 {
			break
		}
		if l.ch == '\n' {
			l.line++
		}
	}
	return l.input[start:l.pos]
}

func lookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}

func newToken(tokenType TokenType, ch byte, line int) Token {
	return Token{Type: tokenType, Literal: string(ch), Line: line}
}

func isLetter(ch byte) bool {
	return unicode.IsLetter(rune(ch)) || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}
