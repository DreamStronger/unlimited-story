package parser

import (
	"testing"
)

func TestLexer_Tokenize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "simple struct",
			input: "struct Test { int x; };",
			expected: []Token{
				{Type: TokenKeyword, Value: "struct"},
				{Type: TokenIdentifier, Value: "Test"},
				{Type: TokenLBrace, Value: "{"},
				{Type: TokenKeyword, Value: "int"},
				{Type: TokenIdentifier, Value: "x"},
				{Type: TokenSemicolon, Value: ";"},
				{Type: TokenRBrace, Value: "}"},
				{Type: TokenSemicolon, Value: ";"},
				{Type: TokenEOF, Value: ""},
			},
		},
		{
			name:  "array declaration",
			input: "int arr[10];",
			expected: []Token{
				{Type: TokenKeyword, Value: "int"},
				{Type: TokenIdentifier, Value: "arr"},
				{Type: TokenLBracket, Value: "["},
				{Type: TokenNumber, Value: "10"},
				{Type: TokenRBracket, Value: "]"},
				{Type: TokenSemicolon, Value: ";"},
				{Type: TokenEOF, Value: ""},
			},
		},
		{
			name:  "bit field",
			input: "unsigned int flags : 4;",
			expected: []Token{
				{Type: TokenKeyword, Value: "unsigned"},
				{Type: TokenKeyword, Value: "int"},
				{Type: TokenIdentifier, Value: "flags"},
				{Type: TokenColon, Value: ":"},
				{Type: TokenNumber, Value: "4"},
				{Type: TokenSemicolon, Value: ";"},
				{Type: TokenEOF, Value: ""},
			},
		},
		{
			name:  "pointer",
			input: "char* ptr;",
			expected: []Token{
				{Type: TokenKeyword, Value: "char"},
				{Type: TokenStar, Value: "*"},
				{Type: TokenIdentifier, Value: "ptr"},
				{Type: TokenSemicolon, Value: ";"},
				{Type: TokenEOF, Value: ""},
			},
		},
		{
			name:  "union",
			input: "union Data { int i; float f; };",
			expected: []Token{
				{Type: TokenKeyword, Value: "union"},
				{Type: TokenIdentifier, Value: "Data"},
				{Type: TokenLBrace, Value: "{"},
				{Type: TokenKeyword, Value: "int"},
				{Type: TokenIdentifier, Value: "i"},
				{Type: TokenSemicolon, Value: ";"},
				{Type: TokenKeyword, Value: "float"},
				{Type: TokenIdentifier, Value: "f"},
				{Type: TokenSemicolon, Value: ";"},
				{Type: TokenRBrace, Value: "}"},
				{Type: TokenSemicolon, Value: ";"},
				{Type: TokenEOF, Value: ""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			tokens := lexer.Tokenize()
			
			for i, expected := range tt.expected {
				if i >= len(tokens) {
					t.Errorf("missing token at position %d", i)
					return
				}
				if tokens[i].Type != expected.Type {
					t.Errorf("token %d: expected type %v, got %v", i, expected.Type, tokens[i].Type)
				}
				if tokens[i].Value != expected.Value {
					t.Errorf("token %d: expected value %q, got %q", i, expected.Value, tokens[i].Value)
				}
			}
			
			if len(tokens) != len(tt.expected) {
				t.Errorf("expected %d tokens, got %d", len(tt.expected), len(tokens))
			}
		})
	}
}

func TestLexer_Comments(t *testing.T) {
	input := `// this is a comment
int x; /* multi-line
comment */ float y;`
	lexer := NewLexer(input)
	tokens := lexer.Tokenize()
	
	expected := []Token{
		{Type: TokenKeyword, Value: "int"},
		{Type: TokenIdentifier, Value: "x"},
		{Type: TokenSemicolon, Value: ";"},
		{Type: TokenKeyword, Value: "float"},
		{Type: TokenIdentifier, Value: "y"},
		{Type: TokenSemicolon, Value: ";"},
		{Type: TokenEOF, Value: ""},
	}
	
	for i, exp := range expected {
		if i >= len(tokens) {
			t.Errorf("missing token at position %d", i)
			return
		}
		if tokens[i].Type != exp.Type {
			t.Errorf("token %d: expected type %v, got %v", i, exp.Type, tokens[i].Type)
		}
		if tokens[i].Value != exp.Value {
			t.Errorf("token %d: expected value %q, got %q", i, exp.Value, tokens[i].Value)
		}
	}
}

func TestLexer_Keywords(t *testing.T) {
	input := "struct union typedef unsigned signed char short int long float double"
	lexer := NewLexer(input)
	tokens := lexer.Tokenize()
	
	for i, token := range tokens {
		if token.Type != TokenKeyword && token.Type != TokenEOF {
			t.Errorf("token %d: expected keyword, got %v", i, token.Type)
		}
	}
}
