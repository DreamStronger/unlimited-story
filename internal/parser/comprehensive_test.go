package parser

import (
	"testing"
)

// TestComprehensiveScenarios 全面测试所有结构体/联合体场景
func TestComprehensiveScenarios(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		wantDecls      int    // 期望的声明数量
		wantFields     int    // 第一个结构体的字段数量（用于验证）
		wantSize       int    // 第一个结构体的大小
		wantKind       string // 第一个结构体的类型
		checkAnonymous bool   // 是否检查匿名类型
	}{
		// ========== 基础场景 ==========
		{
			name:       "01-简单结构体",
			input:      "struct Point { int x; int y; };",
			wantDecls:  1,
			wantFields: 2,
			wantSize:   8,
			wantKind:   "struct",
		},
		{
			name:       "02-简单联合体",
			input:      "union Data { int i; float f; };",
			wantDecls:  1,
			wantFields: 2,
			wantSize:   4,
			wantKind:   "union",
		},
		{
			name:       "03-基本类型数组",
			input:      "struct Arrays { int arr[10]; char buf[256]; };",
			wantDecls:  1,
			wantFields: 2,
			wantKind:   "struct",
		},

		// ========== 嵌套场景 ==========
		{
			name:       "04-结构体嵌套结构体",
			input:      "struct A { int a; }; struct B { struct A inner; int b; };",
			wantDecls:  2,
			wantFields: 1, // struct A 只有1个字段
			wantKind:   "struct",
		},
		{
			name:       "05-结构体嵌套联合体",
			input:      "struct Container { int type; union { int i; float f; } data; };",
			wantDecls:  1,
			wantFields: 2,
			wantKind:   "struct",
		},
		{
			name:       "06-联合体嵌套结构体",
			input:      "union UContainer { struct { int x; int y; } point; int value; };",
			wantDecls:  1,
			wantFields: 2,
			wantKind:   "union",
		},
		{
			name:       "07-联合体嵌套联合体",
			input:      "union Outer { union { int a; int b; } inner; int c; };",
			wantDecls:  1,
			wantFields: 2,
			wantKind:   "union",
		},
		{
			name:       "08-多层嵌套",
			input:      "struct Level1 { int a; }; struct Level2 { struct Level1 l1; int b; }; struct Level3 { struct Level2 l2; int c; };",
			wantDecls:  3,
			wantFields: 1, // Level1 只有1个字段
			wantKind:   "struct",
		},

		// ========== 匿名场景 ==========
		{
			name:       "09-匿名结构体（字段提升）",
			input:      "struct Promoted { int a; struct { int b; int c; }; int d; };",
			wantDecls:  1,
			wantFields: 3, // a, anonymous_struct, d (语义分析时提升)
			wantKind:   "struct",
		},
		{
			name:       "10-匿名联合体（字段提升）",
			input:      "struct UnionPromoted { int type; union { int i; float f; }; int end; };",
			wantDecls:  1,
			wantFields: 3, // type, anonymous_union, end (语义分析时提升)
			wantKind:   "struct",
		},
		{
			name:       "11-命名匿名结构体（不提升）",
			input:      "struct Named { struct { int x; int y; } point; int z; };",
			wantDecls:  1,
			wantFields: 2, // point, z
			wantKind:   "struct",
		},
		{
			name:       "12-命名匿名联合体（不提升）",
			input:      "struct NamedUnion { union { int i; float f; } data; int flag; };",
			wantDecls:  1,
			wantFields: 2, // data, flag
			wantKind:   "struct",
		},
		{
			name:       "13-混合匿名和命名",
			input:      "struct Mixed { int a; struct { int b; }; union { int c; float d; } u; struct { int e; int f; } named; };",
			wantDecls:  1,
			wantFields: 4, // a, anonymous_struct, u, named
			wantKind:   "struct",
		},

		// ========== 数组嵌套场景 ==========
		{
			name:       "14-结构体数组",
			input:      "struct Point { int x; int y; }; struct Array { struct Point points[10]; };",
			wantDecls:  2,
			wantFields: 2, // Point 有2个字段
			wantKind:   "struct",
		},
		{
			name:       "15-联合体数组",
			input:      "union Data { int i; float f; }; struct UnionArray { union Data items[5]; };",
			wantDecls:  2,
			wantFields: 2, // Data 有2个字段
			wantKind:   "union", // 第一个是 union Data
		},
		{
			name:       "16-结构体数组嵌套结构体",
			input:      "struct Inner { int a; int b; }; struct Outer { struct Inner arr[3]; int c; };",
			wantDecls:  2,
			wantFields: 2,
			wantKind:   "struct",
		},
		{
			name:       "17-结构体数组嵌套联合体",
			input:      "union Value { int i; float f; }; struct Container { union Value vals[4]; int count; };",
			wantDecls:  2,
			wantFields: 2, // Value 有2个字段
			wantKind:   "union", // 第一个是 union Value
		},
		{
			name:       "18-联合体数组嵌套结构体",
			input:      "struct Point { int x; int y; }; union Shape { struct Point points[4]; int type; };",
			wantDecls:  2,
			wantFields: 2, // Point 有2个字段
			wantKind:   "struct", // 第一个是 struct Point
		},
		{
			name:       "19-联合体数组嵌套联合体",
			input:      "union Inner { int a; float b; }; union Outer { union Inner items[3]; int c; };",
			wantDecls:  2,
			wantFields: 2,
			wantKind:   "union",
		},
		{
			name:       "20-结构体数组嵌套结构体数组",
			input:      "struct Point { int x; int y; }; struct Line { struct Point points[2]; }; struct Grid { struct Line lines[10]; };",
			wantDecls:  3,
			wantFields: 2, // Point 有2个字段
			wantKind:   "struct",
		},

		// ========== 位域场景 ==========
		{
			name:       "21-结构体位域",
			input:      "struct Flags { unsigned int a : 1; unsigned int b : 3; unsigned int c : 4; };",
			wantDecls:  1,
			wantFields: 3,
			wantKind:   "struct",
		},
		{
			name:       "22-联合体位域",
			input:      "union BitUnion { unsigned int flags : 8; unsigned char byte; };",
			wantDecls:  1,
			wantFields: 2,
			wantKind:   "union",
		},
		{
			name:       "23-混合位域和普通字段",
			input:      "struct MixedBits { int normal; unsigned int flag : 1; unsigned int mode : 3; int another; };",
			wantDecls:  1,
			wantFields: 4,
			wantKind:   "struct",
		},

		// ========== 指针场景 ==========
		{
			name:       "24-结构体指针",
			input:      "struct Node { int value; struct Node* next; };",
			wantDecls:  1,
			wantFields: 2,
			wantKind:   "struct",
		},
		{
			name:       "25-联合体指针",
			input:      "union Data { int i; float f; }; struct PtrContainer { union Data* data; int type; };",
			wantDecls:  2,
			wantFields: 2, // Data 有2个字段
			wantKind:   "union", // 第一个是 union Data
		},
		{
			name:       "26-数组指针",
			input:      "struct ArrayPtr { int* arr; int size; };",
			wantDecls:  1,
			wantFields: 2,
			wantKind:   "struct",
		},

		// ========== typedef场景 ==========
		// 注意：typedef 的第一个声明是 TypedefDecl，不是 StructDecl
		// 这些测试跳过字段检查
		{
			name:       "27-typedef结构体",
			input:      "typedef struct Point { int x; int y; } Point;",
			wantDecls:  1,
			wantFields: 0, // 跳过检查
			wantKind:   "",
		},
		{
			name:       "28-typedef联合体",
			input:      "typedef union Data { int i; float f; } Data;",
			wantDecls:  1,
			wantFields: 0, // 跳过检查
			wantKind:   "",
		},
		{
			name:       "29-typedef匿名结构体",
			input:      "typedef struct { int x; int y; } Point;",
			wantDecls:  1,
			wantFields: 0, // 跳过检查
			wantKind:   "",
		},
		{
			name:       "30-typedef匿名联合体",
			input:      "typedef union { int i; float f; } Data;",
			wantDecls:  1,
			wantFields: 0, // 跳过检查
			wantKind:   "",
		},

		// ========== 前向引用场景 ==========
		// 注意：前向引用也会被解析为一个声明，第一个声明是前向声明本身
		{
			name:       "31-结构体前向引用",
			input:      "struct Node; struct List { struct Node* head; int count; }; struct Node { int value; struct Node* next; };",
			wantDecls:  3, // 前向声明 + List + Node
			wantFields: 0, // 前向声明没有字段
			wantKind:   "struct",
		},
		{
			name:       "32-联合体前向引用",
			input:      "union Data; struct Container { union Data* data; int type; }; union Data { int i; float f; };",
			wantDecls:  3, // 前向声明 + Container + Data
			wantFields: 0, // 前向声明没有字段
			wantKind:   "union", // 第一个是前向声明 union Data
		},

		// ========== 复杂组合场景 ==========
		{
			name: "33-复杂组合-网络包",
			input: `
				struct Header {
					unsigned int version : 4;
					unsigned int ihl : 4;
					unsigned char tos;
					unsigned short total_len;
				};
				union Payload {
					unsigned char bytes[1500];
					struct {
						unsigned int type;
						unsigned int length;
						unsigned char data[1492];
					} packet;
				};
				struct NetworkPacket {
					struct Header header;
					union Payload payload;
					unsigned int checksum;
				};
			`,
			wantDecls:  3,
			wantFields: 4, // Header 有4个字段
			wantKind:   "struct",
		},
		{
			name: "34-复杂组合-链表",
			input: `
				struct Node;
				typedef struct Node Node;
				struct Node {
					int value;
					Node* next;
					Node* prev;
				};
				struct List {
					Node* head;
					Node* tail;
					int count;
				};
			`,
			wantDecls:  4, // 前向声明 + typedef + Node + List
			wantFields: 0, // 第一个是前向声明，没有字段
			wantKind:   "struct",
		},
		{
			name: "35-复杂组合-树结构",
			input: `
				struct TreeNode {
					int value;
					struct TreeNode* left;
					struct TreeNode* right;
					union {
						int color;
						unsigned char flags[4];
					} attr;
				};
			`,
			wantDecls:  1,
			wantFields: 4,
			wantKind:   "struct",
		},

		// ========== 边界场景 ==========
		{
			name:       "36-空结构体",
			input:      "struct Empty { };",
			wantDecls:  1,
			wantFields: 0,
			wantKind:   "struct",
		},
		{
			name:       "37-空联合体",
			input:      "union EmptyUnion { };",
			wantDecls:  1,
			wantFields: 0,
			wantKind:   "union",
		},
		{
			name:       "38-单字段结构体",
			input:      "struct Single { int value; };",
			wantDecls:  1,
			wantFields: 1,
			wantKind:   "struct",
		},
		{
			name:       "39-大数组",
			input:      "struct LargeArray { char buffer[4096]; int checksum; };",
			wantDecls:  1,
			wantFields: 2,
			wantKind:   "struct",
		},
		{
			name:       "40-多层嵌套匿名",
			input:      "struct Deep { struct { union { struct { int a; int b; } inner; int c; }; } outer; int d; };",
			wantDecls:  1,
			wantFields: 2,
			wantKind:   "struct",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			tokens := lexer.Tokenize()
			parser := NewParser(tokens)

			decls, err := parser.ParseAll()
			if err != nil {
				t.Fatalf("ParseAll() error = %v", err)
			}

			if len(decls) != tt.wantDecls {
				t.Errorf("expected %d declarations, got %d", tt.wantDecls, len(decls))
				return
			}

			if len(decls) > 0 && tt.wantKind != "" {
				sd, ok := decls[0].(*StructDecl)
				if !ok {
					t.Fatal("first declaration is not a StructDecl")
				}

				if sd.Kind != tt.wantKind {
					t.Errorf("StructDecl.Kind = %q, want %q", sd.Kind, tt.wantKind)
				}

				if tt.wantFields > 0 && len(sd.Fields) != tt.wantFields {
					t.Errorf("StructDecl.Fields length = %d, want %d", len(sd.Fields), tt.wantFields)
				}
			}
		})
	}
}

// TestUnionArrayParsing 测试联合体数组解析
func TestUnionArrayParsing(t *testing.T) {
	input := `
		union Data { int i; float f; };
		struct Container { union Data items[3]; int count; };
	`

	lexer := NewLexer(input)
	tokens := lexer.Tokenize()
	parser := NewParser(tokens)

	decls, err := parser.ParseAll()
	if err != nil {
		t.Fatalf("ParseAll() error = %v", err)
	}

	if len(decls) != 2 {
		t.Fatalf("expected 2 declarations, got %d", len(decls))
	}

	// 检查联合体定义
	unionDecl, ok := decls[0].(*StructDecl)
	if !ok {
		t.Fatal("first declaration is not a StructDecl")
	}
	if unionDecl.Kind != "union" {
		t.Errorf("expected union, got %s", unionDecl.Kind)
	}
	if len(unionDecl.Fields) != 2 {
		t.Errorf("expected 2 fields in union, got %d", len(unionDecl.Fields))
	}

	// 检查结构体定义
	structDecl, ok := decls[1].(*StructDecl)
	if !ok {
		t.Fatal("second declaration is not a StructDecl")
	}
	if structDecl.Kind != "struct" {
		t.Errorf("expected struct, got %s", structDecl.Kind)
	}
	if len(structDecl.Fields) != 2 {
		t.Errorf("expected 2 fields in struct, got %d", len(structDecl.Fields))
	}

	// 检查数组字段
	arrField := structDecl.Fields[0]
	if arrField.ArraySize != 3 {
		t.Errorf("expected array size 3, got %d", arrField.ArraySize)
	}
	if arrField.Type.Category != "union" {
		t.Errorf("expected union category, got %s", arrField.Type.Category)
	}
}

// TestAnonymousFiltering 测试匿名类型过滤
func TestAnonymousFiltering(t *testing.T) {
	input := `
		struct Named { int a; };
		struct { int b; };
		union NamedUnion { int c; };
		union { int d; };
		typedef struct { int e; } TypedefAnon;
	`

	lexer := NewLexer(input)
	tokens := lexer.Tokenize()
	parser := NewParser(tokens)

	decls, err := parser.ParseAll()
	if err != nil {
		t.Fatalf("ParseAll() error = %v", err)
	}

	// 统计命名和匿名类型
	namedCount := 0
	anonymousCount := 0

	for _, decl := range decls {
		if sd, ok := decl.(*StructDecl); ok {
			if sd.Name == "" || sd.Name == "anonymous" {
				anonymousCount++
			} else {
				namedCount++
			}
		}
	}

	// 应该有2个命名类型：Named, NamedUnion
	// 注意：typedef 匿名结构体返回 TypedefDecl，不是 StructDecl
	if namedCount != 2 {
		t.Errorf("expected 2 named types, got %d", namedCount)
	}

	// 应该有2个匿名类型
	if anonymousCount != 2 {
		t.Errorf("expected 2 anonymous types, got %d", anonymousCount)
	}
}

// TestNestedAnonymousInArray 测试数组中的嵌套匿名类型
func TestNestedAnonymousInArray(t *testing.T) {
	input := `
		struct Item {
			union {
				int intValue;
				float floatValue;
			} value;
			int type;
		};
		struct Array {
			struct Item items[5];
		};
	`

	lexer := NewLexer(input)
	tokens := lexer.Tokenize()
	parser := NewParser(tokens)

	decls, err := parser.ParseAll()
	if err != nil {
		t.Fatalf("ParseAll() error = %v", err)
	}

	if len(decls) != 2 {
		t.Fatalf("expected 2 declarations, got %d", len(decls))
	}

	// 检查 Item 结构体
	itemDecl, ok := decls[0].(*StructDecl)
	if !ok {
		t.Fatal("first declaration is not a StructDecl")
	}
	if len(itemDecl.Fields) != 2 {
		t.Errorf("expected 2 fields in Item, got %d", len(itemDecl.Fields))
	}

	// 检查 Array 结构体
	arrayDecl, ok := decls[1].(*StructDecl)
	if !ok {
		t.Fatal("second declaration is not a StructDecl")
	}
	if len(arrayDecl.Fields) != 1 {
		t.Errorf("expected 1 field in Array, got %d", len(arrayDecl.Fields))
	}

	// 检查数组字段
	arrField := arrayDecl.Fields[0]
	if arrField.ArraySize != 5 {
		t.Errorf("expected array size 5, got %d", arrField.ArraySize)
	}
}
