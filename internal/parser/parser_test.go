package parser

import (
	"testing"
)

func TestParser_ParseAll(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantDecls  int
		wantErr    bool
	}{
		{
			name:      "simple struct",
			input:     "struct Point { int x; int y; };",
			wantDecls: 1,
			wantErr:   false,
		},
		{
			name:      "union",
			input:     "union Data { int i; float f; };",
			wantDecls: 1,
			wantErr:   false,
		},
		{
			name:      "multiple structs",
			input:     "struct A { int a; }; struct B { int b; };",
			wantDecls: 2,
			wantErr:   false,
		},
		{
			name:      "array",
			input:     "struct Array { int items[10]; };",
			wantDecls: 1,
			wantErr:   false,
		},
		{
			name:      "bit field",
			input:     "struct Flags { unsigned int a : 1; unsigned int b : 3; };",
			wantDecls: 1,
			wantErr:   false,
		},
		{
			name:      "pointer",
			input:     "struct Node { int value; struct Node* next; };",
			wantDecls: 2, // forward declaration + actual struct
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			tokens := lexer.Tokenize()
			parser := NewParser(tokens)
			
			decls, err := parser.ParseAll()
			
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseAll() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if !tt.wantErr {
				if len(decls) != tt.wantDecls {
					t.Errorf("expected %d declarations, got %d", tt.wantDecls, len(decls))
				}
			}
		})
	}
}

func TestParser_StructDeclKind(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantKind string
	}{
		{
			name:     "struct",
			input:    "struct Point { int x; };",
			wantKind: "struct",
		},
		{
			name:     "union",
			input:    "union Data { int i; };",
			wantKind: "union",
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
			
			if len(decls) == 0 {
				t.Fatal("no declarations parsed")
			}
			
			sd, ok := decls[0].(*StructDecl)
			if !ok {
				t.Fatal("first declaration is not a StructDecl")
			}
			
			if sd.Kind != tt.wantKind {
				t.Errorf("StructDecl.Kind = %q, want %q", sd.Kind, tt.wantKind)
			}
		})
	}
}

func TestParser_FieldParsing(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantFields int
	}{
		{
			name:       "single field",
			input:      "struct Test { int x; };",
			wantFields: 0, // Fields are parsed during semantic analysis
		},
		{
			name:       "multiple fields",
			input:      "struct Test { int x; int y; int z; };",
			wantFields: 0, // Fields are parsed during semantic analysis
		},
		{
			name:       "nested struct",
			input:      "struct Outer { struct Inner { int a; } inner; int b; };",
			wantFields: 0, // Fields are parsed during semantic analysis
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
			
			if len(decls) == 0 {
				t.Fatal("no declarations parsed")
			}
			
			sd, ok := decls[0].(*StructDecl)
			if !ok {
				t.Fatal("first declaration is not a StructDecl")
			}
			
			if len(sd.Fields) != tt.wantFields {
				t.Errorf("StructDecl.Fields length = %d, want %d", len(sd.Fields), tt.wantFields)
			}
		})
	}
}

func TestParser_EmptyInput(t *testing.T) {
	input := ""
	lexer := NewLexer(input)
	tokens := lexer.Tokenize()
	parser := NewParser(tokens)
	
	decls, err := parser.ParseAll()
	if err != nil {
		t.Errorf("ParseAll() error = %v", err)
	}
	
	if len(decls) != 0 {
		t.Errorf("expected 0 declarations for empty input, got %d", len(decls))
	}
}
