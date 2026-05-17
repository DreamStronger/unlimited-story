package stream

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/yourusername/toolbox/internal/model"
	"github.com/yourusername/toolbox/internal/parser"
)

func TestProgressiveParsing(t *testing.T) {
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

	// 找到各个结构体
	var baseHeader *model.StructDef
	var networkPacket *model.StructDef
	var simpleComplex *model.StructDef
	
	for i := range structDefs {
		switch structDefs[i].Name {
		case "BaseHeader":
			baseHeader = &structDefs[i]
		case "NetworkPacket":
			networkPacket = &structDefs[i]
		case "SimpleComplexStructure":
			simpleComplex = &structDefs[i]
		}
	}

	// 测试数据
	testData := make([]byte, 1000)
	for i := range testData {
		testData[i] = byte(i % 256)
	}

	pf := NewFieldParser("big", 1, customTypes, structDefs)
	rb := NewResultBuilder()

	// 测试1: 解析 BaseHeader (最简单)
	t.Run("BaseHeader", func(t *testing.T) {
		start := time.Now()
		result := rb.BuildTree(context.Background(), testData[:4], *baseHeader, pf, 0)
		elapsed := time.Since(start)
		t.Logf("BaseHeader: %v, fields: %d", elapsed, len(result.Fields))
	})

	// 测试2: 解析 NetworkPacket (中等复杂度)
	t.Run("NetworkPacket", func(t *testing.T) {
		start := time.Now()
		result := rb.BuildTree(context.Background(), testData[:100], *networkPacket, pf, 0)
		elapsed := time.Since(start)
		t.Logf("NetworkPacket: %v, fields: %d", elapsed, len(result.Fields))
	})

	// 测试3: 解析 SimpleComplexStructure (最复杂)
	t.Run("SimpleComplexStructure", func(t *testing.T) {
		start := time.Now()
		result := rb.BuildTree(context.Background(), testData, *simpleComplex, pf, 0)
		elapsed := time.Since(start)
		t.Logf("SimpleComplexStructure: %v, fields: %d", elapsed, len(result.Fields))
		
		// 应该在500ms内完成
		if elapsed > 500*time.Millisecond {
			t.Errorf("Too slow: %v", elapsed)
		}
	})
}