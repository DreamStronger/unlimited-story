package parser

import (
	"testing"

	"github.com/yourusername/toolbox/internal/model"
)

// TestTypedefStruct 测试 typedef struct A { ... } A; 形式的解析
func TestTypedefStruct(t *testing.T) {
	code := `typedef struct A {
    int a;
    int b;
} A;`

	lexer := NewLexer(code)
	tokens := lexer.Tokenize()

	p := NewParser(tokens)
	decls, err := p.ParseAll()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	if len(decls) != 1 {
		t.Fatalf("Expected 1 declaration, got %d", len(decls))
	}

	// 应该解析为 TypedefDecl，且包含嵌套结构体
	typedefDecl, ok := decls[0].(*TypedefDecl)
	if !ok {
		t.Fatalf("Expected TypedefDecl, got %T", decls[0])
	}

	if typedefDecl.Name != "A" {
		t.Errorf("Expected typedef name 'A', got '%s'", typedefDecl.Name)
	}

	if typedefDecl.TypeSpec == nil || typedefDecl.TypeSpec.NestedDecl == nil {
		t.Fatal("Expected nested struct declaration")
	}

	if typedefDecl.TypeSpec.Name != "A" {
		t.Errorf("Expected struct name 'A', got '%s'", typedefDecl.TypeSpec.Name)
	}

	// 语义分析
	analyzer := NewSemanticAnalyzer(nil, nil)
	structDefs, _, err := analyzer.Analyze(decls)
	if err != nil {
		t.Fatalf("Semantic error: %v", err)
	}

	// 应该有一个结构体定义
	if len(structDefs) != 1 {
		t.Fatalf("Expected 1 struct definition, got %d", len(structDefs))
	}

	if structDefs[0].Name != "A" {
		t.Errorf("Expected struct name 'A', got '%s'", structDefs[0].Name)
	}

	if len(structDefs[0].Fields) != 2 {
		t.Errorf("Expected 2 fields, got %d", len(structDefs[0].Fields))
	}
}

// TestBitFieldSize 测试位域结构体大小计算
func TestBitFieldSize(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		expected int
	}{
		{
			name: "16-bit位域共用4字节存储单元",
			code: `struct C {
    INT a : 16;
    INT b : 16;
    int c;
};`,
			expected: 8, // 4字节(位域存储单元) + 4字节(int c)
		},
		{
			name: "连续位域共用存储单元",
			code: `struct Flags {
    unsigned int ready : 1;
    unsigned int error : 1;
    unsigned int code : 6;
};`,
			expected: 4, // 所有位域共用一个4字节存储单元
		},
		{
			name: "位域超出存储单元开始新单元",
			code: `struct LargeBits {
    unsigned int a : 16;
    unsigned int b : 16;
    unsigned int c : 17; // 超出32位，需要新存储单元
};`,
			expected: 8, // 第一个存储单元32位(a+b)，第二个存储单元17位(c)
		},
		{
			name: "位域后跟非位域字段",
			code: `struct Mixed {
    unsigned int flags : 8;
    int value;
};`,
			expected: 8, // 4字节(位域存储单元) + 4字节(int value)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 添加 INT 自定义类型
			customTypes := []model.CustomType{
				{Name: "INT", ByteSize: 4},
			}

			lexer := NewLexer(tt.code)
			tokens := lexer.Tokenize()

			p := NewParser(tokens)
			decls, err := p.ParseAll()
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}

			analyzer := NewSemanticAnalyzer(customTypes, nil)
			structDefs, _, err := analyzer.Analyze(decls)
			if err != nil {
				t.Fatalf("Semantic error: %v", err)
			}

			if len(structDefs) != 1 {
				t.Fatalf("Expected 1 struct definition, got %d", len(structDefs))
			}

			if structDefs[0].Size != tt.expected {
				t.Errorf("Expected size %d bytes, got %d bytes", tt.expected, structDefs[0].Size)
			}
		})
	}
}
