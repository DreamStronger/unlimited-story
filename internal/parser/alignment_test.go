package parser

import (
	"testing"

	"github.com/yourusername/toolbox/internal/model"
)

// TestAlignment_Basic 测试基本字节对齐功能
func TestAlignment_Basic(t *testing.T) {
	tests := []struct {
		name           string
		code           string
		alignment      int
		expectedSize   int
		expectedFields []struct {
			name   string
			offset int
		}
	}{
		{
			name: "自然对齐-char+int",
			code: `struct Test {
    char a;
    int b;
};`,
			alignment:    0, // 自然对齐
			expectedSize: 8, // char(1) + padding(3) + int(4)
			expectedFields: []struct {
				name   string
				offset int
			}{
				{"a", 0},
				{"b", 4},
			},
		},
		{
			name: "强制1字节对齐-char+int",
			code: `struct Test {
    char a;
    int b;
};`,
			alignment:    1, // 强制1字节对齐
			expectedSize: 5, // char(1) + int(4)
			expectedFields: []struct {
				name   string
				offset int
			}{
				{"a", 0},
				{"b", 1},
			},
		},
		{
			name: "自然对齐-short+double",
			code: `struct Test {
    short a;
    double b;
};`,
			alignment:    0, // 自然对齐
			expectedSize: 16, // short(2) + padding(6) + double(8)
			expectedFields: []struct {
				name   string
				offset int
			}{
				{"a", 0},
				{"b", 8},
			},
		},
		{
			name: "强制4字节对齐-short+double",
			code: `struct Test {
    short a;
    double b;
};`,
			alignment:    4, // 强制4字节对齐
			expectedSize: 12, // short(2) + padding(2) + double(8，但按4对齐)
			expectedFields: []struct {
				name   string
				offset int
			}{
				{"a", 0},
				{"b", 4},
			},
		},
		{
			name: "结构体尾部填充",
			code: `struct Test {
    char a;
    int b;
    char c;
};`,
			alignment:    0, // 自然对齐
			expectedSize: 12, // char(1) + pad(3) + int(4) + char(1) + pad(3)
			expectedFields: []struct {
				name   string
				offset int
			}{
				{"a", 0},
				{"b", 4},
				{"c", 8},
			},
		},
		{
			name: "强制2字节对齐-尾部填充",
			code: `struct Test {
    char a;
    int b;
    char c;
};`,
			alignment:    2, // 强制2字节对齐
			expectedSize: 8, // char(1) + pad(1) + int(4) + char(1) + pad(1)
			expectedFields: []struct {
				name   string
				offset int
			}{
				{"a", 0},
				{"b", 2},
				{"c", 6},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.code)
			tokens := lexer.Tokenize()

			p := NewParser(tokens)
			decls, err := p.ParseAll()
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}

			analyzer := NewSemanticAnalyzer(nil, nil)
			analyzer.SetAlignment(tt.alignment)
			structDefs, _, err := analyzer.Analyze(decls)
			if err != nil {
				t.Fatalf("Semantic error: %v", err)
			}

			if len(structDefs) != 1 {
				t.Fatalf("Expected 1 struct definition, got %d", len(structDefs))
			}

			structDef := structDefs[0]

			// 检查结构体大小
			if structDef.Size != tt.expectedSize {
				t.Errorf("Expected struct size %d, got %d", tt.expectedSize, structDef.Size)
			}

			// 检查字段偏移
			if len(structDef.Fields) != len(tt.expectedFields) {
				t.Fatalf("Expected %d fields, got %d", len(tt.expectedFields), len(structDef.Fields))
			}

			for i, expectedField := range tt.expectedFields {
				if structDef.Fields[i].Name != expectedField.name {
					t.Errorf("Field %d: expected name '%s', got '%s'", i, expectedField.name, structDef.Fields[i].Name)
				}
				if structDef.Fields[i].Offset != expectedField.offset {
					t.Errorf("Field %d '%s': expected offset %d, got %d", i, expectedField.name, expectedField.offset, structDef.Fields[i].Offset)
				}
			}
		})
	}
}

// TestAlignment_NestedStruct 测试嵌套结构体的对齐
func TestAlignment_NestedStruct(t *testing.T) {
	code := `
struct Inner {
    char a;
    double b;
};

struct Outer {
    char x;
    struct Inner y;
    int z;
};
`

	tests := []struct {
		name           string
		alignment      int
		expectedSizes  map[string]int
		expectedFields map[string][]struct {
			name   string
			offset int
		}
	}{
		{
			name:      "自然对齐-嵌套结构体",
			alignment: 0,
			expectedSizes: map[string]int{
				"Inner": 16, // char(1) + pad(7) + double(8)
				"Outer": 32, // char(1) + pad(7) + Inner(16) + int(4) + pad(4)
			},
			expectedFields: map[string][]struct {
				name   string
				offset int
			}{
				"Inner": {
					{"a", 0},
					{"b", 8},
				},
				"Outer": {
					{"x", 0},
					{"y", 8},
					{"z", 24},
				},
			},
		},
		{
			name:      "强制4字节对齐-嵌套结构体",
			alignment: 4,
			expectedSizes: map[string]int{
				"Inner": 12, // char(1) + pad(3) + double(8)
				"Outer": 20, // char(1) + pad(3) + Inner(12) + int(4)
			},
			expectedFields: map[string][]struct {
				name   string
				offset int
			}{
				"Inner": {
					{"a", 0},
					{"b", 4},
				},
				"Outer": {
					{"x", 0},
					{"y", 4},
					{"z", 16},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(code)
			tokens := lexer.Tokenize()

			p := NewParser(tokens)
			decls, err := p.ParseAll()
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}

			analyzer := NewSemanticAnalyzer(nil, nil)
			analyzer.SetAlignment(tt.alignment)
			structDefs, _, err := analyzer.Analyze(decls)
			if err != nil {
				t.Fatalf("Semantic error: %v", err)
			}

			// 构建结构体名称到定义的映射
			structMap := make(map[string]*model.StructDef)
			for i := range structDefs {
				structMap[structDefs[i].Name] = &structDefs[i]
			}

			// 检查每个结构体的大小和字段偏移
			for structName, expectedSize := range tt.expectedSizes {
				structDef, ok := structMap[structName]
				if !ok {
					t.Fatalf("Struct '%s' not found", structName)
				}

				if structDef.Size != expectedSize {
					t.Errorf("Struct '%s': expected size %d, got %d", structName, expectedSize, structDef.Size)
				}

				expectedFieldList := tt.expectedFields[structName]
				for i, expectedField := range expectedFieldList {
					if structDef.Fields[i].Name != expectedField.name {
						t.Errorf("Struct '%s' field %d: expected name '%s', got '%s'",
							structName, i, expectedField.name, structDef.Fields[i].Name)
					}
					if structDef.Fields[i].Offset != expectedField.offset {
						t.Errorf("Struct '%s' field '%s': expected offset %d, got %d",
							structName, expectedField.name, expectedField.offset, structDef.Fields[i].Offset)
					}
				}
			}
		})
	}
}

// TestAlignment_Array 测试数组的对齐
func TestAlignment_Array(t *testing.T) {
	code := `struct Test {
    char a;
    int b[3];
    char c;
};`

	tests := []struct {
		name           string
		alignment      int
		expectedSize   int
		expectedFields []struct {
			name   string
			offset int
		}
	}{
		{
			name:         "自然对齐-数组",
			alignment:    0,
			expectedSize: 20, // char(1) + pad(3) + int[3](12) + char(1) + pad(3)
			expectedFields: []struct {
				name   string
				offset int
			}{
				{"a", 0},
				{"b", 4},
				{"c", 16},
			},
		},
		{
			name:         "强制1字节对齐-数组",
			alignment:    1,
			expectedSize: 14, // char(1) + int[3](12) + char(1)
			expectedFields: []struct {
				name   string
				offset int
			}{
				{"a", 0},
				{"b", 1},
				{"c", 13},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(code)
			tokens := lexer.Tokenize()

			p := NewParser(tokens)
			decls, err := p.ParseAll()
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}

			analyzer := NewSemanticAnalyzer(nil, nil)
			analyzer.SetAlignment(tt.alignment)
			structDefs, _, err := analyzer.Analyze(decls)
			if err != nil {
				t.Fatalf("Semantic error: %v", err)
			}

			if len(structDefs) != 1 {
				t.Fatalf("Expected 1 struct definition, got %d", len(structDefs))
			}

			structDef := structDefs[0]

			if structDef.Size != tt.expectedSize {
				t.Errorf("Expected struct size %d, got %d", tt.expectedSize, structDef.Size)
			}

			for i, expectedField := range tt.expectedFields {
				if structDef.Fields[i].Name != expectedField.name {
					t.Errorf("Field %d: expected name '%s', got '%s'", i, expectedField.name, structDef.Fields[i].Name)
				}
				if structDef.Fields[i].Offset != expectedField.offset {
					t.Errorf("Field '%s': expected offset %d, got %d", expectedField.name, expectedField.offset, structDef.Fields[i].Offset)
				}
			}
		})
	}
}

// TestAlignment_CustomType 测试自定义类型的对齐
func TestAlignment_CustomType(t *testing.T) {
	code := `struct Test {
    char a;
    CustomType b;
    char c;
};`

	customTypes := []model.CustomType{
		{Name: "CustomType", ByteSize: 8},
	}

	tests := []struct {
		name           string
		alignment      int
		expectedSize   int
		expectedFields []struct {
			name   string
			offset int
		}
	}{
		{
			name:         "自然对齐-自定义类型(8字节)",
			alignment:    0,
			expectedSize: 24, // char(1) + pad(7) + CustomType(8) + char(1) + pad(7)
			expectedFields: []struct {
				name   string
				offset int
			}{
				{"a", 0},
				{"b", 8},
				{"c", 16},
			},
		},
		{
			name:         "强制4字节对齐-自定义类型(8字节)",
			alignment:    4,
			expectedSize: 16, // char(1) + pad(3) + CustomType(8) + char(1) + pad(3)
			expectedFields: []struct {
				name   string
				offset int
			}{
				{"a", 0},
				{"b", 4},
				{"c", 12},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(code)
			tokens := lexer.Tokenize()

			p := NewParser(tokens)
			decls, err := p.ParseAll()
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}

			analyzer := NewSemanticAnalyzer(customTypes, nil)
			analyzer.SetAlignment(tt.alignment)
			structDefs, _, err := analyzer.Analyze(decls)
			if err != nil {
				t.Fatalf("Semantic error: %v", err)
			}

			if len(structDefs) != 1 {
				t.Fatalf("Expected 1 struct definition, got %d", len(structDefs))
			}

			structDef := structDefs[0]

			if structDef.Size != tt.expectedSize {
				t.Errorf("Expected struct size %d, got %d", tt.expectedSize, structDef.Size)
			}

			for i, expectedField := range tt.expectedFields {
				if structDef.Fields[i].Name != expectedField.name {
					t.Errorf("Field %d: expected name '%s', got '%s'", i, expectedField.name, structDef.Fields[i].Name)
				}
				if structDef.Fields[i].Offset != expectedField.offset {
					t.Errorf("Field '%s': expected offset %d, got %d", expectedField.name, expectedField.offset, structDef.Fields[i].Offset)
				}
			}
		})
	}
}
