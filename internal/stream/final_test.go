package stream

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/yourusername/toolbox/internal/model"
	"github.com/yourusername/toolbox/internal/parser"
)

func TestParseFinalStructPerformance(t *testing.T) {
	// 读取最终版测试结构体
	data, err := os.ReadFile("../../test_data/test_final_struct.c")
	if err != nil {
		t.Fatalf("Failed to read struct file: %v", err)
	}

	// 解析结构体定义
	customTypes := []model.CustomType{
		{Name: "uint8", ByteSize: 1, Category: "integer"},
		{Name: "uint16", ByteSize: 2, Category: "integer"},
		{Name: "uint32", ByteSize: 4, Category: "integer"},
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

	// 找到 FinalStructure
	var targetStruct *model.StructDef
	for i := range structDefs {
		if structDefs[i].Name == "FinalStructure" {
			targetStruct = &structDefs[i]
			break
		}
	}
	if targetStruct == nil {
		t.Fatal("FinalStructure not found")
	}

	t.Logf("FinalStructure size: %d bytes", targetStruct.Size)
	t.Logf("FinalStructure fields: %d", len(targetStruct.Fields))

	// 生成测试数据
	testData := make([]byte, 300)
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

	// 性能要求：应该在100ms内完成
	if elapsed > 100*time.Millisecond {
		t.Errorf("Parsing took too long: %v (expected < 100ms)", elapsed)
	}

	// 验证结果有效性
	if len(result.Fields) == 0 {
		t.Error("Result has no fields")
	}
}