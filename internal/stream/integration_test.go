package stream

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/yourusername/toolbox/internal/model"
	"github.com/yourusername/toolbox/internal/parser"
)

// TestComplexStructIntegration 测试复杂结构体的完整解析流程
func TestComplexStructIntegration(t *testing.T) {
	// 1. 读取结构体定义
	codeData, err := os.ReadFile("../../test_data/test_complex_struct.c")
	if err != nil {
		t.Fatalf("Failed to read struct file: %v", err)
	}

	// 2. 读取测试数据
	hexData, err := os.ReadFile("../../test_data/test_data.txt")
	if err != nil {
		t.Fatalf("Failed to read data file: %v", err)
	}

	start := time.Now()

	// 3. 解析结构体定义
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

	lexer := parser.NewLexer(string(codeData))
	tokens := lexer.Tokenize()
	t.Logf("Lexer: %d tokens", len(tokens))

	p := parser.NewParser(tokens)
	decls, err := p.ParseAll()
	if err != nil {
		t.Fatalf("Parser error: %v", err)
	}
	t.Logf("Parser: %d declarations", len(decls))

	analyzer := parser.NewSemanticAnalyzer(customTypes, nil)
	structDefs, _, err := analyzer.Analyze(decls)
	if err != nil {
		t.Fatalf("Semantic error: %v", err)
	}
	t.Logf("Semantic: %d struct definitions", len(structDefs))

	parseTime := time.Since(start)
	t.Logf("Parse time: %v", parseTime)

	// 4. 查找 SuperComplexStructure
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
	t.Logf("Target struct: %s (%d bytes, %d fields)", targetStruct.Name, targetStruct.Size, len(targetStruct.Fields))

	// 5. 解析16进制数据
	start = time.Now()
	hexStr := cleanHexData(string(hexData))
	data := hexToBytes(hexStr)
	t.Logf("Data size: %d bytes", len(data))

	dataLoadTime := time.Since(start)
	t.Logf("Data load time: %v", dataLoadTime)

	// 6. 解析码流
	start = time.Now()
	ctx := context.Background()
	fieldParser := NewFieldParser("little", 8, customTypes, structDefs)
	resultBuilder := NewResultBuilder()
	result := resultBuilder.BuildTree(ctx, data, *targetStruct, fieldParser, 0)

	parseStreamTime := time.Since(start)
	t.Logf("Stream parse time: %v", parseStreamTime)

	// 7. 检查结果
	t.Logf("Result: %d fields, %d warnings", len(result.Fields), len(result.Warnings))
	for i, w := range result.Warnings {
		if i >= 5 {
			break
		}
		t.Logf("  Warning %d: %s", i+1, w)
	}

	// 8. 性能要求：总时间应该小于 5 秒
	totalTime := parseTime + dataLoadTime + parseStreamTime
	t.Logf("Total time: %v", totalTime)

	if totalTime > 5*time.Second {
		t.Errorf("Performance issue: total time %v exceeds 5 seconds", totalTime)
	}

	// 9. 检查是否有无限递归（通过检查字段数量）
	totalFields := countFields(result.Fields)
	t.Logf("Total fields (including nested): %d", totalFields)

	// 合理的字段数量应该小于 50000
	// 注意：基本类型数组现在会生成子节点，所以字段数量会大幅增加
	if totalFields > 50000 {
		t.Errorf("Too many fields: %d (possible infinite recursion)", totalFields)
	}
}

// countFields 递归统计字段数量
func countFields(fields []model.FieldResult) int {
	count := len(fields)
	for _, f := range fields {
		count += countFields(f.Children)
	}
	return count
}

// cleanHexData 清理16进制数据（移除注释和空格）
func cleanHexData(data string) string {
	result := make([]byte, 0, len(data))
	for i := 0; i < len(data); i++ {
		ch := data[i]
		// 跳过注释
		if ch == '#' {
			for i < len(data) && data[i] != '\n' {
				i++
			}
			continue
		}
		// 保留16进制字符
		if (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F') {
			result = append(result, ch)
		}
	}
	return string(result)
}

// hexToBytes 将16进制字符串转换为字节数组
func hexToBytes(hex string) []byte {
	data := make([]byte, 0, len(hex)/2)
	for i := 0; i < len(hex)-1; i += 2 {
		b1 := hexCharToByte(hex[i])
		b2 := hexCharToByte(hex[i+1])
		data = append(data, b1<<4|b2)
	}
	return data
}

// hexCharToByte 将16进制字符转换为字节
func hexCharToByte(ch byte) byte {
	if ch >= '0' && ch <= '9' {
		return ch - '0'
	}
	if ch >= 'a' && ch <= 'f' {
		return ch - 'a' + 10
	}
	if ch >= 'A' && ch <= 'F' {
		return ch - 'A' + 10
	}
	return 0
}
