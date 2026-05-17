package parser

import (
	"os"
	"testing"
)

func TestLexer_ComplexStructFile(t *testing.T) {
	// 读取测试文件
	data, err := os.ReadFile("../../test_data/test_complex_struct.c")
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	input := string(data)
	lexer := NewLexer(input)
	tokens := lexer.Tokenize()

	// 统计token数量
	t.Logf("Total tokens: %d", len(tokens))

	// 检查前几个token是否正确（应该跳过注释）
	expected := []struct {
		Type  TokenType
		Value string
	}{
		{TokenKeyword, "struct"},
		{TokenIdentifier, "Node"},
		{TokenSemicolon, ";"},
		{TokenKeyword, "union"},
		{TokenIdentifier, "PayloadData"},
		{TokenSemicolon, ";"},
		{TokenKeyword, "typedef"},
		{TokenKeyword, "unsigned"},
		{TokenKeyword, "int"},
		{TokenIdentifier, "uint32"},
		{TokenSemicolon, ";"},
	}

	for i, exp := range expected {
		if i >= len(tokens) {
			t.Errorf("Missing token at position %d", i)
			break
		}
		if tokens[i].Type != exp.Type {
			t.Errorf("Token %d: expected type %v, got %v (value: %q)", 
				i, exp.Type, tokens[i].Type, tokens[i].Value)
		}
		if tokens[i].Value != exp.Value {
			t.Errorf("Token %d: expected value %q, got %q", 
				i, exp.Value, tokens[i].Value)
		}
	}

	// 检查是否包含注释内容（不应该包含）
	for _, token := range tokens {
		if token.Value == "超级复杂的测试结构体" {
			t.Error("Lexer should skip comments, but found comment content")
		}
		if token.Value == "前向引用" {
			t.Error("Lexer should skip comments, but found comment content")
		}
	}
}
