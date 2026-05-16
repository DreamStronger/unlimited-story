package parser

import (
	"fmt"
	"strings"
)

// TokenType Token 类型
type TokenType int

const (
	TokenKeyword    TokenType = iota // struct, union, typedef, unsigned, signed...
	TokenIdentifier                  // 变量名、类型名
	TokenNumber                      // 数字（数组大小、位宽）
	TokenLBrace                      // {
	TokenRBrace                      // }
	TokenLBracket                    // [
	TokenRBracket                    // ]
	TokenLParen                      // (
	TokenRParen                      // )
	TokenSemicolon                   // ;
	TokenColon                       // :
	TokenStar                        // *
	TokenComma                       // ,
	TokenEOF
)

// Token Token 结构
type Token struct {
	Type   TokenType
	Value  string
	Line   int // 行号（用于错误定位）
	Column int // 列号
}

// Lexer 词法分析器
type Lexer struct {
	input    string
	pos      int
	line     int
	column   int
	tokens   []Token
	keywords map[string]bool
}

// NewLexer 创建词法分析器
func NewLexer(input string) *Lexer {
	keywords := map[string]bool{
		"struct":    true,
		"union":     true,
		"typedef":   true,
		"unsigned":  true,
		"signed":    true,
		"char":      true,
		"short":     true,
		"int":       true,
		"long":      true,
		"float":     true,
		"double":    true,
		"void":      true,
		"const":     true,
		"volatile":  true,
		"static":    true,
		"extern":    true,
		"inline":    true,
		"int8_t":    true,
		"uint8_t":   true,
		"int16_t":   true,
		"uint16_t":  true,
		"int32_t":   true,
		"uint32_t":  true,
		"int64_t":   true,
		"uint64_t":  true,
		"size_t":    true,
		"uintptr_t": true,
	}

	return &Lexer{
		input:    strings.TrimSpace(input),
		pos:      0,
		line:     1,
		column:   1,
		tokens:   []Token{},
		keywords: keywords,
	}
}

// Tokenize 执行词法分析，返回 Token 流
func (l *Lexer) Tokenize() []Token {
	for l.pos < len(l.input) {
		l.skipWhitespace()
		if l.pos >= len(l.input) {
			break
		}

		ch := l.input[l.pos]

		// 处理单字符 Token
		switch ch {
		case '{':
			l.addToken(TokenLBrace, "{")
			l.advance()
		case '}':
			l.addToken(TokenRBrace, "}")
			l.advance()
		case '[':
			l.addToken(TokenLBracket, "[")
			l.advance()
		case ']':
			l.addToken(TokenRBracket, "]")
			l.advance()
		case '(':
			l.addToken(TokenLParen, "(")
			l.advance()
		case ')':
			l.addToken(TokenRParen, ")")
			l.advance()
		case ';':
			l.addToken(TokenSemicolon, ";")
			l.advance()
		case ':':
			l.addToken(TokenColon, ":")
			l.advance()
		case '*':
			l.addToken(TokenStar, "*")
			l.advance()
		case ',':
			l.addToken(TokenComma, ",")
			l.advance()
		default:
			// 处理标识符、关键字、数字
			if isLetter(ch) {
				l.readIdentifier()
			} else if isDigit(ch) {
				l.readNumber()
			} else {
				// 跳过未知字符（可能是注释或其他）
				l.advance()
			}
		}
	}

	l.addToken(TokenEOF, "")
	return l.tokens
}

// skipWhitespace 跳��空白字符
func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == ' ' || ch == '\t' || ch == '\r' {
			l.advance()
		} else if ch == '\n' {
			l.line++
			l.column = 1
			l.pos++
		} else if ch == '/' && l.pos+1 < len(l.input) {
			// 处理注释
			next := l.input[l.pos+1]
			if next == '/' {
				// 单行注释
				l.skipLineComment()
			} else if next == '*' {
				// 多行注释
				l.skipBlockComment()
			} else {
				break
			}
		} else {
			break
		}
	}
}

// skipLineComment 跳过单行注释
func (l *Lexer) skipLineComment() {
	for l.pos < len(l.input) && l.input[l.pos] != '\n' {
		l.advance()
	}
}

// skipBlockComment 跳过多行注释
func (l *Lexer) skipBlockComment() {
	l.pos += 2 // 跳过 /*
	l.column += 2

	for l.pos < len(l.input)-1 {
		if l.input[l.pos] == '*' && l.input[l.pos+1] == '/' {
			l.pos += 2
			l.column += 2
			break
		}
		if l.input[l.pos] == '\n' {
			l.line++
			l.column = 1
		} else {
			l.column++
		}
		l.pos++
	}
}

// readIdentifier 读取标识符或关键字
func (l *Lexer) readIdentifier() {
	start := l.pos
	startCol := l.column

	for l.pos < len(l.input) && (isLetter(l.input[l.pos]) || isDigit(l.input[l.pos]) || l.input[l.pos] == '_') {
		l.advance()
	}

	value := l.input[start:l.pos]

	// 判断是关键字还是标识符
	if l.keywords[value] {
		l.tokens = append(l.tokens, Token{
			Type:   TokenKeyword,
			Value:  value,
			Line:   l.line,
			Column: startCol,
		})
	} else {
		l.tokens = append(l.tokens, Token{
			Type:   TokenIdentifier,
			Value:  value,
			Line:   l.line,
			Column: startCol,
		})
	}
}

// readNumber 读取数字
func (l *Lexer) readNumber() {
	start := l.pos
	startCol := l.column

	for l.pos < len(l.input) && isDigit(l.input[l.pos]) {
		l.advance()
	}

	// 处理十六进制数字（0x开头）
	if l.pos-start >= 2 && l.input[start:start+2] == "0x" {
		for l.pos < len(l.input) && isHexDigit(l.input[l.pos]) {
			l.advance()
		}
	}

	value := l.input[start:l.pos]

	l.tokens = append(l.tokens, Token{
		Type:   TokenNumber,
		Value:  value,
		Line:   l.line,
		Column: startCol,
	})
}

// addToken 添加 Token
func (l *Lexer) addToken(type_ TokenType, value string) {
	l.tokens = append(l.tokens, Token{
		Type:   type_,
		Value:  value,
		Line:   l.line,
		Column: l.column,
	})
}

// advance 前进一个字符
func (l *Lexer) advance() {
	l.pos++
	l.column++
}

// isLetter 判断是否为字母
func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}

// isDigit 判断是否为数字
func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

// isHexDigit 判断是否为十六进制数字
func isHexDigit(ch byte) bool {
	return isDigit(ch) || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}

// Error 生成错误信息
func (l *Lexer) Error(msg string) error {
	return fmt.Errorf("lexer error at line %d, column %d: %s", l.line, l.column, msg)
}