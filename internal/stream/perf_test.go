package stream

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/yourusername/toolbox/internal/model"
	"github.com/yourusername/toolbox/internal/parser"
)

func TestParsePerformance(t *testing.T) {
	// 读取测试结构体
	data, err := os.ReadFile("../../test_data/test_complex_struct.c")
	if err != nil {
		t.Fatalf("Failed to read struct file: %v", err)
	}

	// 解析结构体定义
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

	lexer := parser.NewLexer(string(data))
	tokens := lexer.Tokenize()
	p := parser.NewParser(tokens)
	decls, err := p.ParseAll()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	analyzer := parser.NewSemanticAnalyzer(customTypes, nil)
	structDefs, _, err := analyzer.Analyze(decls)
	if err != nil {
		t.Fatalf("Semantic error: %v", err)
	}

	// 找到 SuperComplexStructure
	var targetStruct *model.StructDef
	for i := range structDefs {
		if structDefs[i].Name == "SuperComplexStructure" {
			targetStruct = &structDefs[i]
			break
		}
	}
	if targetStruct == nil {
		t.Fatal("SuperComplexStructure not found")
	}

	// 生成14896字节的测试数据
	testData := make([]byte, 14896)
	for i := range testData {
		testData[i] = byte(i % 256)
	}

	// 测试解析性能
	start := time.Now()
	
	pf := NewFieldParser("big", 1, customTypes, structDefs)
	rb := NewResultBuilder()
	result := rb.BuildTree(context.Background(), testData, *targetStruct, pf, 0)
	
	elapsed := time.Since(start)

	t.Logf("Parsed %d bytes in %v", len(testData), elapsed)
	t.Logf("Result has %d fields", len(result.Fields))
	t.Logf("Average: %d bytes/ms", len(testData)/int(elapsed.Milliseconds()+1))

	// 性能要求：应该在1秒内完成
	if elapsed > time.Second {
		t.Errorf("Parsing took too long: %v (expected < 1s)", elapsed)
	}
}
