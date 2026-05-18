package stream

import (
	"context"
	"testing"

	"github.com/yourusername/toolbox/internal/model"
	"github.com/yourusername/toolbox/internal/parser"
)

// TestBitFieldRawHex 测试位域的 RawHex 显示是否正确
func TestBitFieldRawHex(t *testing.T) {
	// 定义结构体：INT a:16; INT b:16; int c;
	code := `
typedef int INT;

struct Test {
    INT a : 16;
    INT b : 16;
    int c;
};`

	customTypes := []model.CustomType{
		{Name: "INT", ByteSize: 4},
	}

	// 解析结构体
	lexer := parser.NewLexer(code)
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

	// 查找 Test 结构体
	var targetStruct *model.StructDef
	for i := range structDefs {
		if structDefs[i].Name == "Test" {
			targetStruct = &structDefs[i]
			break
		}
	}
	if targetStruct == nil {
		t.Fatal("Test struct not found")
	}

	// 测试数据: 0x12345678 22334455
	// a 应该是 0x1234 (4660)
	// b 应该是 0x5678 (22136)
	// c 应该是 0x22334455
	data := []byte{0x78, 0x56, 0x34, 0x12, 0x55, 0x44, 0x33, 0x22}

	// 解析数据
	fieldParser := NewFieldParser("little", 8, customTypes, structDefs)
	resultBuilder := NewResultBuilder()
	result := resultBuilder.BuildTree(context.Background(), data, *targetStruct, fieldParser, 0)

	// 检查结果
	if len(result.Fields) != 3 {
		t.Fatalf("Expected 3 fields, got %d", len(result.Fields))
	}

	// 检查位域 a
	fieldA := result.Fields[0]
	if fieldA.Name != "a" {
		t.Errorf("Expected field name 'a', got '%s'", fieldA.Name)
	}
	// 位域的值可能是 int32 或 uint64，需要根据实际情况处理
	var valueA uint64
	switch v := fieldA.Value.(type) {
	case int32:
		valueA = uint64(v)
	case uint64:
		valueA = v
	default:
		t.Fatalf("Unexpected type for field 'a': %T", fieldA.Value)
	}
	if valueA != 4660 {
		t.Errorf("Expected value 4660, got %d", valueA)
	}
	// RawHex 应该只显示位域本身的值，而不是整个存储单元
	if fieldA.RawHex != "1234" {
		t.Errorf("Expected RawHex '1234', got '%s'", fieldA.RawHex)
	}

	// 检查位域 b
	fieldB := result.Fields[1]
	if fieldB.Name != "b" {
		t.Errorf("Expected field name 'b', got '%s'", fieldB.Name)
	}
	var valueB uint64
	switch v := fieldB.Value.(type) {
	case int32:
		valueB = uint64(v)
	case uint64:
		valueB = v
	default:
		t.Fatalf("Unexpected type for field 'b': %T", fieldB.Value)
	}
	if valueB != 22136 {
		t.Errorf("Expected value 22136, got %d", valueB)
	}
	if fieldB.RawHex != "5678" {
		t.Errorf("Expected RawHex '5678', got '%s'", fieldB.RawHex)
	}

	// 检查 int c
	fieldC := result.Fields[2]
	if fieldC.Name != "c" {
		t.Errorf("Expected field name 'c', got '%s'", fieldC.Name)
	}
	var valueC uint64
	switch v := fieldC.Value.(type) {
	case int32:
		valueC = uint64(uint32(v))
	case uint64:
		valueC = v
	default:
		t.Fatalf("Unexpected type for field 'c': %T", fieldC.Value)
	}
	if valueC != 0x22334455 {
		t.Errorf("Expected value 0x22334455, got 0x%08x", valueC)
	}
	// 小端序的 RawHex 是反的
	if fieldC.RawHex != "55443322" {
		t.Errorf("Expected RawHex '55443322', got '%s'", fieldC.RawHex)
	}
}

// TestCustomTypeArray 测试自定义类型数组是否可以展开
func TestCustomTypeArray(t *testing.T) {
	// 定义结构体：BYTE data[4];
	code := `
typedef unsigned char BYTE;

struct Test {
    BYTE data[4];
};`

	customTypes := []model.CustomType{
		{ID: "1", Name: "BYTE", ByteSize: 1, Category: "integer", Signed: false},
	}

	// 解析结构体
	lexer := parser.NewLexer(code)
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

	// 查找 Test 结构体
	var targetStruct *model.StructDef
	for i := range structDefs {
		if structDefs[i].Name == "Test" {
			targetStruct = &structDefs[i]
			break
		}
	}
	if targetStruct == nil {
		t.Fatal("Test struct not found")
	}

	// 测试数据: 0x11 0x22 0x33 0x44
	data := []byte{0x11, 0x22, 0x33, 0x44}

	// 解析数据
	fieldParser := NewFieldParser("big", 8, customTypes, structDefs)
	resultBuilder := NewResultBuilder()
	result := resultBuilder.BuildTree(context.Background(), data, *targetStruct, fieldParser, 0)

	// 检查结果
	if len(result.Fields) != 1 {
		t.Fatalf("Expected 1 field, got %d", len(result.Fields))
	}

	// 检查数组字段
	fieldData := result.Fields[0]
	if fieldData.Name != "data" {
		t.Errorf("Expected field name 'data', got '%s'", fieldData.Name)
	}

	// 检查是否有子节点（可展开）
	if len(fieldData.Children) != 4 {
		t.Errorf("Expected 4 children (expandable array), got %d", len(fieldData.Children))
	}

	// 检查每个子节点的值
	expectedValues := []uint64{0x11, 0x22, 0x33, 0x44}
	for i, child := range fieldData.Children {
		var value uint64
		switch v := child.Value.(type) {
		case uint8:
			value = uint64(v)
		case uint64:
			value = v
		default:
			t.Fatalf("Child %d: unexpected type %T", i, child.Value)
		}
		if value != expectedValues[i] {
			t.Errorf("Child %d: expected value 0x%02x, got 0x%02x", i, expectedValues[i], value)
		}
	}
}

// TestComplexStructWithAlignment 测试复杂结构体的对齐
func TestComplexStructWithAlignment(t *testing.T) {
	// 定义一个包含多种字段类型的结构体
	code := `
typedef unsigned char BYTE;
typedef unsigned short WORD;
typedef unsigned int DWORD;

struct Test {
    BYTE a;
    DWORD b;
    WORD c[2];
    BYTE d;
};`

	customTypes := []model.CustomType{
		{Name: "BYTE", ByteSize: 1},
		{Name: "WORD", ByteSize: 2},
		{Name: "DWORD", ByteSize: 4},
	}

	tests := []struct {
		name           string
		alignment      int
		expectedSize   int
		expectedFields map[string]int // field name -> offset
	}{
		{
			name:         "自然对齐",
			alignment:    0,
			expectedSize: 16, // BYTE(1) + pad(3) + DWORD(4) + WORD[2](4) + BYTE(1) + pad(3)
			expectedFields: map[string]int{
				"a": 0,
				"b": 4,
				"c": 8,
				"d": 12,
			},
		},
		{
			name:         "强制1字节对齐",
			alignment:    1,
			expectedSize: 10, // BYTE(1) + DWORD(4) + WORD[2](4) + BYTE(1)
			expectedFields: map[string]int{
				"a": 0,
				"b": 1,
				"c": 5,
				"d": 9,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 解析结构体
			lexer := parser.NewLexer(code)
			tokens := lexer.Tokenize()

			p := parser.NewParser(tokens)
			decls, err := p.ParseAll()
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}

			analyzer := parser.NewSemanticAnalyzer(customTypes, nil)
			analyzer.SetAlignment(tt.alignment)
			structDefs, _, err := analyzer.Analyze(decls)
			if err != nil {
				t.Fatalf("Semantic error: %v", err)
			}

			// 查找 Test 结构体
			var targetStruct *model.StructDef
			for i := range structDefs {
				if structDefs[i].Name == "Test" {
					targetStruct = &structDefs[i]
					break
				}
			}
			if targetStruct == nil {
				t.Fatal("Test struct not found")
			}

			// 检查结构体大小
			if targetStruct.Size != tt.expectedSize {
				t.Errorf("Expected struct size %d, got %d", tt.expectedSize, targetStruct.Size)
			}

			// 检查字段偏移
			for _, field := range targetStruct.Fields {
				expectedOffset, ok := tt.expectedFields[field.Name]
				if !ok {
					t.Errorf("Unexpected field '%s'", field.Name)
					continue
				}
				if field.Offset != expectedOffset {
					t.Errorf("Field '%s': expected offset %d, got %d", field.Name, expectedOffset, field.Offset)
				}
			}
		})
	}
}
