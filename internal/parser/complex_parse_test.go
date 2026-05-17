package parser

import (
	"os"
	"testing"

	"github.com/yourusername/toolbox/internal/model"
)

func TestParseComplexStruct(t *testing.T) {
	// 读取测试文件
	data, err := os.ReadFile("../../test_data/test_complex_struct.c")
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	code := string(data)

	// 1. 词法分析
	lexer := NewLexer(code)
	tokens := lexer.Tokenize()
	t.Logf("Total tokens: %d", len(tokens))

	// 2. 语法分析
	p := NewParser(tokens)
	decls, err := p.ParseAll()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	t.Logf("Total declarations: %d", len(decls))

	// 3. 语义分析（添加必要的自定义类型）
	customTypes := []model.CustomType{
		{ID: "1", Name: "uint8", ByteSize: 1, Category: "integer", Signed: false},
		{ID: "2", Name: "uint16", ByteSize: 2, Category: "integer", Signed: false},
		{ID: "3", Name: "uint32", ByteSize: 4, Category: "integer", Signed: false},
		{ID: "4", Name: "uint64", ByteSize: 8, Category: "integer", Signed: false},
		{ID: "5", Name: "int8", ByteSize: 1, Category: "integer", Signed: true},
		{ID: "6", Name: "int16", ByteSize: 2, Category: "integer", Signed: true},
		{ID: "7", Name: "int32", ByteSize: 4, Category: "integer", Signed: true},
		{ID: "8", Name: "int64", ByteSize: 8, Category: "integer", Signed: true},
		{ID: "9", Name: "byte", ByteSize: 1, Category: "integer", Signed: false},
	}
	analyzer := NewSemanticAnalyzer(customTypes, nil)
	structDefs, typedefDefs, err := analyzer.Analyze(decls)
	if err != nil {
		t.Fatalf("Semantic error: %v", err)
	}

	t.Logf("Total struct definitions: %d", len(structDefs))
	t.Logf("Total typedef definitions: %d", len(typedefDefs))

	// 检查是否包含预期的结构体
	expectedStructs := []string{
		"Node",
		"PayloadData",
		"BaseHeader",
		"Flags",
		"Address",
		"NetworkPacket",
		"SuperComplexStructure",
	}

	foundStructs := make(map[string]bool)
	for _, sd := range structDefs {
		foundStructs[sd.Name] = true
	}

	for _, expected := range expectedStructs {
		if !foundStructs[expected] {
			t.Errorf("Expected struct %s not found", expected)
		}
	}

	// 检查 SuperComplexStructure 的字段数
	for _, sd := range structDefs {
		if sd.Name == "SuperComplexStructure" {
			t.Logf("SuperComplexStructure has %d fields", len(sd.Fields))
			t.Logf("SuperComplexStructure size: %d bytes", sd.Size)
			
			// 打印前10个字段
			for i, field := range sd.Fields {
				if i >= 10 {
					break
				}
				t.Logf("  Field %d: %s (offset: %d)", 
					i, field.Name, field.Offset)
			}
		}
	}
}
