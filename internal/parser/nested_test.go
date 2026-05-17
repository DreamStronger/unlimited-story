package parser

import (
	"testing"
	"time"

	"github.com/yourusername/toolbox/internal/model"
)

func TestNestedAnonymousStructs(t *testing.T) {
	customTypes := []model.CustomType{
		{Name: "uint32", ByteSize: 4, Category: "integer"},
	}

	tests := []struct {
		name     string
		input    string
		maxDepth int // 预期最大嵌套深度
		maxTime  time.Duration // 最大解析时间
	}{
		{
			name: "3层嵌套",
			input: `
				typedef unsigned int uint32;
				struct Nested3 {
					struct {
						struct {
							uint32 value;
						} inner;
					} outer;
				};
			`,
			maxDepth: 3,
			maxTime:  10 * time.Millisecond,
		},
		{
			name: "5层嵌套",
			input: `
				typedef unsigned int uint32;
				struct Nested5 {
					struct {
						struct {
							struct {
								struct {
									uint32 value;
								} level4;
							} level3;
						} level2;
					} level1;
				};
			`,
			maxDepth: 5,
			maxTime:  20 * time.Millisecond,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			
			lexer := NewLexer(tt.input)
			tokens := lexer.Tokenize()
			p := NewParser(tokens)
			decls, err := p.ParseAll()
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}

			analyzer := NewSemanticAnalyzer(customTypes, nil)
			structDefs, _, err := analyzer.Analyze(decls)
			if err != nil {
				t.Fatalf("Semantic error: %v", err)
			}

			elapsed := time.Since(start)
			t.Logf("Parsing took: %v", elapsed)
			t.Logf("Struct definitions: %d", len(structDefs))

			if elapsed > tt.maxTime {
				t.Errorf("Too slow: %v (expected < %v)", elapsed, tt.maxTime)
			}
		})
	}
}