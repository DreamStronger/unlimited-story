package parser

import (
	"os"
	"testing"
	"time"

	"github.com/yourusername/toolbox/internal/model"
)

// 测试所有 test_data 目录下的结构体文件
func TestAllStructFiles(t *testing.T) {
	files := []string{
		"test_complex_struct.c",
		"test_final_struct.c",
		"test_flat_struct.c",
		"test_flat_struct_old.c",
		"test_minimal_struct.c",
		"test_nested.c",
		"test_really_flat.c",
		"test_simple_struct.c",
	}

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

	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			testStructFile(t, file, customTypes)
		})
	}
}

func testStructFile(t *testing.T, filename string, customTypes []model.CustomType) {
	// 读取文件
	data, err := os.ReadFile("../../test_data/" + filename)
	if err != nil {
		t.Fatalf("Failed to read file %s: %v", filename, err)
	}

	code := string(data)

	// 测试词法分析
	start := time.Now()
	lexer := NewLexer(code)
	tokens := lexer.Tokenize()
	lexerTime := time.Since(start)

	// 测试语法分析
	start = time.Now()
	parser := NewParser(tokens)
	decls, err := parser.ParseAll()
	parserTime := time.Since(start)
	if err != nil {
		t.Fatalf("Parser error in %s: %v", filename, err)
	}

	// 测试语义分析
	start = time.Now()
	analyzer := NewSemanticAnalyzer(customTypes, nil)
	structDefs, typedefDefs, err := analyzer.Analyze(decls)
	semanticTime := time.Since(start)
	if err != nil {
		t.Fatalf("Semantic error in %s: %v", filename, err)
	}

	totalTime := lexerTime + parserTime + semanticTime

	// 输出结果
	t.Logf("=== %s ===", filename)
	t.Logf("  Code size: %d bytes", len(code))
	t.Logf("  Tokens: %d", len(tokens))
	t.Logf("  Declarations: %d", len(decls))
	t.Logf("  Struct definitions: %d", len(structDefs))
	t.Logf("  Typedef definitions: %d", len(typedefDefs))
	t.Logf("  Lexer time: %v", lexerTime)
	t.Logf("  Parser time: %v", parserTime)
	t.Logf("  Semantic time: %v", semanticTime)
	t.Logf("  Total time: %v", totalTime)

	// 性能要求：总时间应该小于 1 秒
	if totalTime > time.Second {
		t.Errorf("Performance issue in %s: total time %v exceeds 1 second", filename, totalTime)
	}

	// 显示结构体详情
	for _, sd := range structDefs {
		if sd.Name != "" && !sd.IsForwardDeclaration {
			t.Logf("  - %s %s: %d bytes, %d fields",
				sd.Kind, sd.Name, sd.Size, len(sd.Fields))
		}
	}
}

// 性能基准测试
func BenchmarkAllStructFiles(b *testing.B) {
	files := []string{
		"test_complex_struct.c",
		"test_final_struct.c",
		"test_flat_struct.c",
		"test_minimal_struct.c",
		"test_nested.c",
		"test_really_flat.c",
		"test_simple_struct.c",
	}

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

	for _, file := range files {
		b.Run(file, func(b *testing.B) {
			data, err := os.ReadFile("../../test_data/" + file)
			if err != nil {
				b.Fatalf("Failed to read file: %v", err)
			}
			code := string(data)

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				lexer := NewLexer(code)
				tokens := lexer.Tokenize()
				parser := NewParser(tokens)
				decls, _ := parser.ParseAll()
				analyzer := NewSemanticAnalyzer(customTypes, nil)
				analyzer.Analyze(decls)
			}
		})
	}
}

// 压力测试：多次解析同一个文件
func TestStressTest(t *testing.T) {
	files := []string{
		"test_complex_struct.c",
		"test_nested.c",
	}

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

	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			data, err := os.ReadFile("../../test_data/" + file)
			if err != nil {
				t.Fatalf("Failed to read file: %v", err)
			}
			code := string(data)

			// 执行 100 次解析
			iterations := 100
			times := make([]time.Duration, iterations)

			for i := 0; i < iterations; i++ {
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

			// 统计
			var total time.Duration
			var max time.Duration
			var min time.Duration = time.Hour
			for _, t := range times {
				total += t
				if t > max {
					max = t
				}
				if t < min {
					min = t
				}
			}
			avg := total / time.Duration(iterations)

			t.Logf("=== %s (100 iterations) ===", file)
			t.Logf("  Average: %v", avg)
			t.Logf("  Min: %v", min)
			t.Logf("  Max: %v", max)
			t.Logf("  Total: %v", total)

			// 性能要求：平均时间应该小于 100 毫秒
			if avg > 100*time.Millisecond {
				t.Errorf("Performance issue: average time %v exceeds 100ms", avg)
			}
		})
	}
}

// 测试并发解析
func TestConcurrentParsing(t *testing.T) {
	files := []string{
		"test_complex_struct.c",
		"test_nested.c",
		"test_simple_struct.c",
	}

	customTypes := []model.CustomType{
		{ID: "1", Name: "uint8", ByteSize: 1, Category: "integer", Signed: false},
		{ID: "2", Name: "uint16", ByteSize: 2, Category: "integer", Signed: false},
		{ID: "3", Name: "uint32", ByteSize: 4, Category: "integer", Signed: false},
		{ID: "4", Name: "uint64", ByteSize: 8, Category: "integer", Signed: false},
	}

	// 读取所有文件
	fileData := make(map[string]string)
	for _, file := range files {
		data, err := os.ReadFile("../../test_data/" + file)
		if err != nil {
			t.Fatalf("Failed to read file: %v", err)
		}
		fileData[file] = string(data)
	}

	// 并发解析
	start := time.Now()
	done := make(chan bool, len(files))

	for _, file := range files {
		go func(filename string) {
			code := fileData[filename]
			lexer := NewLexer(code)
			tokens := lexer.Tokenize()
			parser := NewParser(tokens)
			decls, err := parser.ParseAll()
			if err != nil {
				t.Errorf("Parser error in %s: %v", filename, err)
				done <- false
				return
			}
			analyzer := NewSemanticAnalyzer(customTypes, nil)
			_, _, err = analyzer.Analyze(decls)
			if err != nil {
				t.Errorf("Semantic error in %s: %v", filename, err)
				done <- false
				return
			}
			done <- true
		}(file)
	}

	// 等待所有完成
	successCount := 0
	for i := 0; i < len(files); i++ {
		if <-done {
			successCount++
		}
	}

	elapsed := time.Since(start)

	t.Logf("Concurrent parsing of %d files took %v", len(files), elapsed)
	t.Logf("Success: %d/%d", successCount, len(files))

	if successCount != len(files) {
		t.Errorf("Not all files parsed successfully")
	}

	// 性能要求：并发解析应该比串行快
	if elapsed > 500*time.Millisecond {
		t.Errorf("Concurrent parsing took too long: %v", elapsed)
	}
}

// 测试内存使用
func TestMemoryUsage(t *testing.T) {
	data, err := os.ReadFile("../../test_data/test_complex_struct.c")
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}
	code := string(data)

	customTypes := []model.CustomType{
		{ID: "1", Name: "uint8", ByteSize: 1, Category: "integer", Signed: false},
		{ID: "2", Name: "uint16", ByteSize: 2, Category: "integer", Signed: false},
		{ID: "3", Name: "uint32", ByteSize: 4, Category: "integer", Signed: false},
		{ID: "4", Name: "uint64", ByteSize: 8, Category: "integer", Signed: false},
	}

	// 解析并检查结果大小
	lexer := NewLexer(code)
	tokens := lexer.Tokenize()
	parser := NewParser(tokens)
	decls, _ := parser.ParseAll()
	analyzer := NewSemanticAnalyzer(customTypes, nil)
	structDefs, _, _ := analyzer.Analyze(decls)

	t.Logf("=== Memory Usage Analysis ===")
	t.Logf("  Code size: %d bytes", len(code))
	t.Logf("  Tokens: %d (estimated %d bytes)", len(tokens), len(tokens)*40)
	t.Logf("  Declarations: %d", len(decls))
	t.Logf("  Struct definitions: %d", len(structDefs))

	// 计算结构体总大小
	var totalFieldCount int
	for _, sd := range structDefs {
		totalFieldCount += len(sd.Fields)
	}
	t.Logf("  Total fields: %d", totalFieldCount)

	// 检查缓存效率
	t.Logf("  Type cache size: %d", len(analyzer.typeCache))
	t.Logf("  Struct cache size: %d", len(analyzer.structs))
}
