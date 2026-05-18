package parser

import (
	"testing"

	"github.com/yourusername/toolbox/internal/model"
)

// TestTypedefStructDebug 详细调试 typedef struct 解析
func TestTypedefStructDebug(t *testing.T) {
	code := `typedef struct A {
    int a;
    int b;
} A;`

	lexer := NewLexer(code)
	tokens := lexer.Tokenize()

	p := NewParser(tokens)
	decls, err := p.ParseAll()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	t.Logf("Declarations: %d", len(decls))
	for i, d := range decls {
		t.Logf("  [%d] %T", i, d)
		switch dd := d.(type) {
		case *TypedefDecl:
			t.Logf("    Name: %s, TargetName: %s", dd.Name, dd.TargetName)
			if dd.TypeSpec != nil {
				t.Logf("    TypeSpec.Name: %s, TypeSpec.Category: %s", dd.TypeSpec.Name, dd.TypeSpec.Category)
				if dd.TypeSpec.NestedDecl != nil {
					t.Logf("    NestedDecl.Name: %s, NestedDecl.Kind: %s, Fields: %d",
						dd.TypeSpec.NestedDecl.Name, dd.TypeSpec.NestedDecl.Kind, len(dd.TypeSpec.NestedDecl.Fields))
				}
			}
		case *StructDecl:
			t.Logf("    Name: %s, Kind: %s, Fields: %d", dd.Name, dd.Kind, len(dd.Fields))
		}
	}

	analyzer := NewSemanticAnalyzer(nil, nil)
	structDefs, typedefDefs, err := analyzer.Analyze(decls)
	if err != nil {
		t.Fatalf("Semantic error: %v", err)
	}

	t.Logf("Struct definitions: %d", len(structDefs))
	for i, s := range structDefs {
		t.Logf("  [%d] Name: %s, Kind: %s, Size: %d, ID: %s", i, s.Name, s.Kind, s.Size, s.ID[:8])
		for j, f := range s.Fields {
			t.Logf("    Field[%d]: Name=%s, Type=%s, Offset=%d, ByteSize=%d",
				j, f.Name, f.Type.Name, f.Offset, f.Type.ByteSize)
		}
	}

	t.Logf("Typedef definitions: %d", len(typedefDefs))
	for i, td := range typedefDefs {
		t.Logf("  [%d] Name: %s, TargetName: %s", i, td.Name, td.TargetName)
	}

	// 模拟前端过滤
	t.Logf("Filtered structs (non-anonymous):")
	count := 0
	for _, s := range structDefs {
		if !startsWith(s.Kind, "anonymous") {
			t.Logf("  Name: %s, Kind: %s, Size: %d", s.Name, s.Kind, s.Size)
			count++
		}
	}

	// 关键测试：应该有1个非匿名结构体
	if count != 1 {
		t.Errorf("Expected 1 non-anonymous struct, got %d", count)
	}

	// 验证结构体名称
	if len(structDefs) < 1 {
		t.Fatal("Expected at least 1 struct definition")
	}
	if structDefs[0].Name != "A" {
		t.Errorf("Expected struct name 'A', got '%s'", structDefs[0].Name)
	}
	if structDefs[0].Kind != "struct" {
		t.Errorf("Expected struct kind 'struct', got '%s'", structDefs[0].Kind)
	}
}

func startsWith(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

// TestTypedefStructWithTagName 测试 typedef struct Tag { ... } Name; 形式
func TestTypedefStructWithTagName(t *testing.T) {
	tests := []struct {
		name           string
		code           string
		expectedName   string
		expectedKind   string
		expectedFields int
		expectedSize   int
	}{
		{
			name:           "typedef struct A { ... } A;",
			code:           `typedef struct A { int a; int b; } A;`,
			expectedName:   "A",
			expectedKind:   "struct",
			expectedFields: 2,
			expectedSize:   8,
		},
		{
			name:           "typedef struct A { ... } B;",
			code:           `typedef struct A { int a; int b; } B;`,
			expectedName:   "B",
			expectedKind:   "struct",
			expectedFields: 2,
			expectedSize:   8,
		},
		{
			name:           "typedef struct { ... } A;",
			code:           `typedef struct { int a; int b; } A;`,
			expectedName:   "A",
			expectedKind:   "struct",
			expectedFields: 2,
			expectedSize:   8,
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
			structDefs, _, err := analyzer.Analyze(decls)
			if err != nil {
				t.Fatalf("Semantic error: %v", err)
			}

			// 过滤匿名结构体
			var nonAnonymous []model.StructDef
			for _, s := range structDefs {
				if !startsWith(s.Kind, "anonymous") {
					nonAnonymous = append(nonAnonymous, s)
				}
			}

			if len(nonAnonymous) != 1 {
				t.Errorf("Expected 1 non-anonymous struct, got %d", len(nonAnonymous))
				for i, s := range structDefs {
					t.Logf("  structDefs[%d]: Name=%s, Kind=%s", i, s.Name, s.Kind)
				}
				return
			}

			if nonAnonymous[0].Name != tt.expectedName {
				t.Errorf("Expected name '%s', got '%s'", tt.expectedName, nonAnonymous[0].Name)
			}
			if nonAnonymous[0].Kind != tt.expectedKind {
				t.Errorf("Expected kind '%s', got '%s'", tt.expectedKind, nonAnonymous[0].Kind)
			}
			if len(nonAnonymous[0].Fields) != tt.expectedFields {
				t.Errorf("Expected %d fields, got %d", tt.expectedFields, len(nonAnonymous[0].Fields))
			}
			if nonAnonymous[0].Size != tt.expectedSize {
				t.Errorf("Expected size %d, got %d", tt.expectedSize, nonAnonymous[0].Size)
			}
		})
	}
}