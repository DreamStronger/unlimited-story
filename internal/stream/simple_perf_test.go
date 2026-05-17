package stream

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/yourusername/toolbox/internal/model"
	"github.com/yourusername/toolbox/internal/parser"
)

func TestParseSimpleStructPerformance(t *testing.T) {
	// 读取简化版测试结构体
	data, err := os.ReadFile("../../test_data/test_simple_struct.c")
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

	startParse := time.Now()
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
	parseTime := time.Since(startParse)

	t.Logf("Struct parsing took: %v", parseTime)
	t.Logf("Total struct definitions: %d", len(structDefs))

	// 找到 SimpleComplexStructure
	var targetStruct *model.StructDef
	for i := range structDefs {
		if structDefs[i].Name == "SimpleComplexStructure" {
			targetStruct = &structDefs[i]
			break
		}
	}
	if targetStruct == nil {
		t.Fatal("SimpleComplexStructure not found")
	}

	t.Logf("SimpleComplexStructure size: %d bytes", targetStruct.Size)
	t.Logf("SimpleComplexStructure fields: %d", len(targetStruct.Fields))

	// 生成测试数据
	testData := make([]byte, 1000)
	for i := range testData {
		testData[i] = byte(i % 256)
	}

	// 测试解析性能
	start := time.Now()
	
	pf := NewFieldParser("big", 1, customTypes, structDefs)
	rb := NewResultBuilder()
	result := rb.BuildTree(context.Background(), testData, *targetStruct, pf, 0)
	
	elapsed := time.Since(start)

	t.Logf("Stream parsing took: %v", elapsed)
	t.Logf("Result has %d top-level fields", len(result.Fields))
	t.Logf("Total warnings: %d", len(result.Warnings))
	t.Logf("Performance: %d bytes/ms", len(testData)/int(elapsed.Milliseconds()+1))

	// 性能要求：应该在500ms内完成
	if elapsed > 500*time.Millisecond {
		t.Errorf("Parsing took too long: %v (expected < 500ms)", elapsed)
	}

	// 验证结果有效性
	if len(result.Fields) == 0 {
		t.Error("Result has no fields")
	}
}
