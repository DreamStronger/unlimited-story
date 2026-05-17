package parser

import (
	"os"
	"testing"
	"time"

	"github.com/yourusername/toolbox/internal/model"
)

func TestParseComplexStructPerf(t *testing.T) {
	// 读取测试文件
	data, err := os.ReadFile("../../test_data/test_complex_struct.c")
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}

	code := string(data)

	// 添加必要的自定义类型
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

	// 测试词法分析
	start := time.Now()
	lexer := NewLexer(code)
	tokens := lexer.Tokenize()
	lexerTime := time.Since(start)
	t.Logf("Lexer time: %v", lexerTime)
	t.Logf("Tokens count: %d", len(tokens))

	// 测试语法分析
	start = time.Now()
	parser := NewParser(tokens)
	decls, err := parser.ParseAll()
	parserTime := time.Since(start)
	if err != nil {
		t.Fatalf("Parser error: %v", err)
	}
	t.Logf("Parser time: %v", parserTime)
	t.Logf("Declarations count: %d", len(decls))

	// 测试语义分析
	start = time.Now()
	analyzer := NewSemanticAnalyzer(customTypes, nil)
	structDefs, _, err := analyzer.Analyze(decls)
	semanticTime := time.Since(start)
	if err != nil {
		t.Fatalf("Semantic error: %v", err)
	}
	t.Logf("Semantic time: %v", semanticTime)
	t.Logf("Struct definitions count: %d", len(structDefs))

	// 总时间
	totalTime := lexerTime + parserTime + semanticTime
	t.Logf("Total time: %v", totalTime)

	// 性能要求：总时间应该小于 1 秒
	if totalTime > time.Second {
		t.Errorf("Performance issue: total time %v exceeds 1 second", totalTime)
	}
}

func TestParseComplexStructMultipleTimes(t *testing.T) {
	// 读取测试文件
	data, err := os.ReadFile("../../test_data/test_complex_struct.c")
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}

	code := string(data)

	// 添加必要的自定义类型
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

	// 多次测试以获取稳定的性能数据
	times := make([]time.Duration, 10)
	for i := 0; i < 10; i++ {
		start := time.Now()
		lexer := NewLexer(code)
		tokens := lexer.Tokenize()
		parser := NewParser(tokens)
		decls, err := parser.ParseAll()
		if err != nil {
			t.Fatalf("Parser error: %v", err)
		}
		analyzer := NewSemanticAnalyzer(customTypes, nil)
		_, _, err = analyzer.Analyze(decls)
		if err != nil {
			t.Fatalf("Semantic error: %v", err)
		}
		times[i] = time.Since(start)
	}

	// 计算平均时间
	var total time.Duration
	for _, t := range times {
		total += t
	}
	avgTime := total / time.Duration(len(times))
	t.Logf("Average time over 10 runs: %v", avgTime)

	// 性能要求：平均时间应该小于 500 毫秒
	if avgTime > 500*time.Millisecond {
		t.Errorf("Performance issue: average time %v exceeds 500ms", avgTime)
	}
}
