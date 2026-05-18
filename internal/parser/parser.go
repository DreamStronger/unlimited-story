package parser

import (
	"fmt"
)

// Parser 语法分析器
type Parser struct {
	tokens  []Token
	pos     int
	current Token
}

// NewParser 创建语法分析器
func NewParser(tokens []Token) *Parser {
	p := &Parser{
		tokens: tokens,
		pos:    0,
	}
	if len(tokens) > 0 {
		p.current = tokens[0]
	}
	return p
}

// ParseAll 解析所有声明
func (p *Parser) ParseAll() ([]Decl, error) {
	var decls []Decl

	for !p.isEOF() {
		decl, err := p.parseDecl()
		if err != nil {
			return nil, err
		}
		if decl != nil {
			decls = append(decls, decl)
		}
	}

	return decls, nil
}

// parseDecl 解析声明（结构体、联合体、typedef）
func (p *Parser) parseDecl() (Decl, error) {
	// 跳过分号
	if p.current.Type == TokenSemicolon {
		p.advance()
		return nil, nil
	}

	// typedef
	if p.match("typedef") {
		return p.parseTypedef()
	}

	// struct 或 union
	if p.match("struct") || p.match("union") {
		kind := p.current.Value
		p.advance()
		return p.parseStructOrUnion(kind, false)
	}

	// 其他情况（可能是变量声明，跳过）
	p.skipUntilSemicolon()
	return nil, nil
}

// parseStructOrUnion 解析结构体或联合体
// kind: "struct" 或 "union"（由调用者传入，因为 token 可能已被消费）
// isNested: 是否作为嵌套声明（如 union { ... } u; 中的 union）
func (p *Parser) parseStructOrUnion(kind string, isNested bool) (*StructDecl, error) {
	// 注意：调用者可能已经消费了 "struct"/"union" token
	// 所以这里不调用 p.advance()

	// 解析名称（可能为空，表示匿名）
	name := ""
	// 如果当前是标识符，检查下一个是否是 { 或 ;
	// struct A { ... }  -> name = "A", next = "{"
	// struct A;         -> name = "A", next = ";" (前向声明)
	// 但在嵌套模式下，当前可能是 {，所以需要检查
	if p.current.Type == TokenIdentifier {
		peekType := p.peek().Type
		if peekType == TokenLBrace || peekType == TokenSemicolon {
			name = p.current.Value
			p.advance()
		}
	}

	// 检查是否为前向声明（只有名称，没有定义）
	if p.current.Type != TokenLBrace {
		if p.current.Type == TokenSemicolon {
			p.advance()
		}
		return &StructDecl{
			Name:                name,
			Kind:                kind,
			IsForwardDeclaration: true,
			Line:                p.current.Line,
		}, nil
	}

	// 解析字段
	p.expect(TokenLBrace)
	fields, err := p.parseFields()
	if err != nil {
		return nil, err
	}
	p.expect(TokenRBrace)

	// 只有在非嵌套模式下才跳过变量名和分号
	// 嵌套模式下，变量名由 parseField 解析
	if !isNested {
		// 跳过可能的变量名
		if p.current.Type == TokenIdentifier {
			p.advance()
		}

		p.expect(TokenSemicolon)
	}

	return &StructDecl{
		Name:   name,
		Kind:   kind,
		Fields: fields,
		Line:   p.current.Line,
	}, nil
}

// parseFields 解析字段列表
func (p *Parser) parseFields() ([]FieldDecl, error) {
	var fields []FieldDecl

	for p.current.Type != TokenRBrace && !p.isEOF() {
		field, err := p.parseField()
		if err != nil {
			return nil, err
		}
		if field != nil {
			fields = append(fields, *field)
		}
	}

	return fields, nil
}

// parseField 解析单个字段
func (p *Parser) parseField() (*FieldDecl, error) {
	// 跳过分号
	if p.current.Type == TokenSemicolon {
		p.advance()
		return nil, nil
	}

	// 解析类型
	typeSpec, err := p.parseType()
	if err != nil {
		return nil, err
	}

	// 解析指针
	isPointer := false
	if p.current.Type == TokenStar {
		isPointer = true
		p.advance()
	}

	// 解析名称（可能为空，表示匿名结构体/联合）
	name := ""
	if p.current.Type == TokenIdentifier {
		name = p.current.Value
		p.advance()
	}

	// 解析数组大小
	arraySize := 0
	if p.current.Type == TokenLBracket {
		p.advance()
		if p.current.Type == TokenNumber {
			arraySize = parseInt(p.current.Value)
			p.advance()
		}
		p.expect(TokenRBracket)
	}

	// 解析位域
	bitWidth := 0
	if p.current.Type == TokenColon {
		p.advance()
		if p.current.Type == TokenNumber {
			bitWidth = parseInt(p.current.Value)
			p.advance()
		}
	}

	// 跳过可能的多个变量声明（逗号分隔）
	for p.current.Type == TokenComma {
		p.advance()
		// 跳过下一个变量名和可能的数组/位域
		if p.current.Type == TokenIdentifier {
			p.advance()
		}
		if p.current.Type == TokenLBracket {
			p.advance()
			if p.current.Type == TokenNumber {
				p.advance()
			}
			p.expect(TokenRBracket)
		}
		if p.current.Type == TokenColon {
			p.advance()
			if p.current.Type == TokenNumber {
				p.advance()
			}
		}
	}

	p.expect(TokenSemicolon)

	return &FieldDecl{
		Name:      name,
		Type:      *typeSpec,
		ArraySize: arraySize,
		BitWidth:  bitWidth,
		IsPointer: isPointer,
		Line:      p.current.Line,
	}, nil
}

// parseType 解析类型
func (p *Parser) parseType() (*TypeSpec, error) {
	// 处理修饰符（unsigned, signed, const, volatile等）
	var modifiers []string
	for p.match("unsigned") || p.match("signed") || p.match("const") || p.match("volatile") {
		modifiers = append(modifiers, p.current.Value)
		p.advance()
	}

	// 基本类型或 struct/union
	if p.match("struct") || p.match("union") {
		kind := p.current.Value
		p.advance()

		// 嵌套结构体/联合名称
		nestedName := ""
		if p.current.Type == TokenIdentifier {
			nestedName = p.current.Value
			p.advance()
		}

		// 匿名结构体/联合 或 typedef struct A { ... } A; 形式
		// 使用 isNested=true，让 parseStructOrUnion 不跳过 typedef 名称
		if p.current.Type == TokenLBrace {
			nestedDecl, err := p.parseStructOrUnion(kind, true)
			if err != nil {
				return nil, err
			}
			// 将结构体标签名赋给 nestedDecl（parseStructOrUnion 在 isNested 模式下不解析名称）
			nestedDecl.Name = nestedName
			return &TypeSpec{
				Category:   kind,
				Name:       nestedName,
				NestedDecl: nestedDecl,
			}, nil
		}

		// 引用已定义的结构体/联合
		return &TypeSpec{
			Category: kind,
			Name:     nestedName,
		}, nil
	}

	// 基本类型
	if p.current.Type == TokenKeyword || p.current.Type == TokenIdentifier {
		typeName := p.current.Value
		if len(modifiers) > 0 {
			// 组合修饰符和类型名（如 "unsigned int"）
			typeName = modifiers[0] + " " + typeName
		}
		p.advance()

		return &TypeSpec{
			Category: "primitive",
			Name:     typeName,
		}, nil
	}

	return nil, p.error("expected type")
}

// parseTypedef 解析 typedef
func (p *Parser) parseTypedef() (*TypedefDecl, error) {
	p.expectKeyword("typedef")

	// 解析目标类型
	typeSpec, err := p.parseType()
	if err != nil {
		return nil, err
	}

	// 解析指针
	isPointer := false
	if p.current.Type == TokenStar {
		isPointer = true
		p.advance()
	}

	// 解析 typedef 名称
	name := ""
	if p.current.Type == TokenIdentifier {
		name = p.current.Value
		p.advance()
	}

	p.expect(TokenSemicolon)

	targetName := typeSpec.Name
	if isPointer {
		targetName += "*"
	}

	return &TypedefDecl{
		Name:       name,
		TargetName: targetName,
		TypeSpec:   typeSpec,
		Line:       p.current.Line,
	}, nil
}

// 辅助方法

func (p *Parser) advance() {
	p.pos++
	if p.pos < len(p.tokens) {
		p.current = p.tokens[p.pos]
	} else {
		p.current = Token{Type: TokenEOF, Value: ""}
	}
}

func (p *Parser) peek() Token {
	if p.pos+1 < len(p.tokens) {
		return p.tokens[p.pos+1]
	}
	return Token{Type: TokenEOF, Value: ""}
}

func (p *Parser) isEOF() bool {
	return p.current.Type == TokenEOF
}

func (p *Parser) match(keyword string) bool {
	return p.current.Type == TokenKeyword && p.current.Value == keyword
}

func (p *Parser) expect(type_ TokenType) error {
	if p.current.Type != type_ {
		return p.error(fmt.Sprintf("expected token type %d, got %d", type_, p.current.Type))
	}
	p.advance()
	return nil
}

func (p *Parser) expectKeyword(keyword string) error {
	if !p.match(keyword) {
		return p.error(fmt.Sprintf("expected keyword '%s'", keyword))
	}
	p.advance()
	return nil
}

func (p *Parser) skipUntilSemicolon() {
	for !p.isEOF() && p.current.Type != TokenSemicolon {
		p.advance()
	}
	if p.current.Type == TokenSemicolon {
		p.advance()
	}
}

func (p *Parser) error(msg string) *ParseError {
	return &ParseError{
		Message: fmt.Sprintf("parse error at line %d, column %d: %s", p.current.Line, p.current.Column, msg),
		Line:    p.current.Line,
		Column:  p.current.Column,
	}
}

func parseInt(s string) int {
	var result int
	for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			result = result*10 + int(ch-'0')
		}
	}
	return result
}