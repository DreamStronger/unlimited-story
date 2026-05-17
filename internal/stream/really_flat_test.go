package stream

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/yourusername/toolbox/internal/model"
	"github.com/yourusername/toolbox/internal/parser"
)

func TestParseReallyFlatStruct(t *testing.T) {
	data, err := os.ReadFile("../../test_data/test_really_flat.c")
	if err != nil {
		t.Fatalf("Failed to read: %v", err)
	}

	customTypes := []model.CustomType{
		{Name: "uint8", ByteSize: 1, Category: "integer"},
		{Name: "uint16", ByteSize: 2, Category: "integer"},
		{Name: "uint32", ByteSize: 4, Category: "integer"},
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

	t.Logf("Struct definitions: %d", len(structDefs))
	for _, sd := range structDefs {
		t.Logf("  - %s (%d bytes, %d fields)", sd.Name, sd.Size, len(sd.Fields))
	}

	var target *model.StructDef
	for i := range structDefs {
		if structDefs[i].Name == "FlatStructure" {
			target = &structDefs[i]
			break
		}
	}
	if target == nil {
		t.Fatal("FlatStructure not found")
	}

	testData := make([]byte, 20)
	for i := range testData {
		testData[i] = byte(i)
	}

	start := time.Now()
	pf := NewFieldParser("big", 1, customTypes, structDefs)
	rb := NewResultBuilder()
	result := rb.BuildTree(context.Background(), testData, *target, pf, 0)
	elapsed := time.Since(start)

	t.Logf("Parsing took: %v", elapsed)
	t.Logf("Fields: %d", len(result.Fields))

	if elapsed > 10*time.Millisecond {
		t.Errorf("Too slow: %v", elapsed)
	}
}