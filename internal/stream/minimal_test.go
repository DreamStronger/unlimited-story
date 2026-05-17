package stream

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/yourusername/toolbox/internal/model"
	"github.com/yourusername/toolbox/internal/parser"
)

func TestParseMinimalStruct(t *testing.T) {
	// 读取最小化测试结构体
	data, err := os.ReadFile("../../test_data/test_minimal_struct.c")
	if err != nil {
		t.Fatalf("Failed to read struct file: %v", err)
	}

	// 解析结构体定义
	customTypes := []model.CustomType{
		{Name: "uint8", ByteSize: 1, Category: "integer"},
		{Name: "uint16", ByteSize: 2, Category: "integer"},
		{Name: "uint32", ByteSize: 4, Category: "integer"},
	}

	lexer := parser.NewLexer(string(data))
	tokens := lexer.Tokenize()
	t.Logf("Tokens: %d", len(tokens))
	
	p := parser.NewParser(tokens)
	decls, err := p.ParseAll()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	t.Logf("Declarations: %d", len(decls))

	analyzer := parser.NewSemanticAnalyzer(customTypes, nil)
	structDefs, _, err := analyzer.Analyze(decls)
	if err != nil {
		t.Fatalf("Semantic error: %v", err)
	}
	t.Logf("Struct definitions: %d", len(structDefs))

	// 找到 MinimalStruct
	var minimalStruct *model.StructDef
	for i := range structDefs {
		if structDefs[i].Name == "MinimalStruct" {
			minimalStruct = &structDefs[i]
			break
		}
	}
	if minimalStruct == nil {
		t.Fatal("MinimalStruct not found")
	}

	t.Logf("MinimalStruct size: %d bytes", minimalStruct.Size)
	t.Logf("MinimalStruct fields: %d", len(minimalStruct.Fields))

	// 生成测试数据（24字节）
	testData := make([]byte, 24)
	for i := range testData {
		testData[i] = byte(i)
	}

	pf := NewFieldParser("big", 1, customTypes, structDefs)
	rb := NewResultBuilder()

	// 解析
	start := time.Now()
	result := rb.BuildTree(context.Background(), testData, *minimalStruct, pf, 0)
	elapsed := time.Since(start)

	t.Logf("Parsing took: %v", elapsed)
	t.Logf("Result fields: %d", len(result.Fields))
	t.Logf("Warnings: %d", len(result.Warnings))

	// 应该在10ms内完成
	if elapsed > 10*time.Millisecond {
		t.Errorf("Too slow: %v", elapsed)
	}

	// 验证结果
	if len(result.Fields) != 4 {
		t.Errorf("Expected 4 fields, got %d", len(result.Fields))
	}
}
