package stream

import (
	"context"
	"testing"

	"github.com/yourusername/toolbox/internal/model"
)

func TestParseFieldSimple(t *testing.T) {
	// 最简单的测试：只解析一个基本类型字段
	customTypes := []model.CustomType{
		{Name: "uint32", ByteSize: 4, Category: "integer"},
	}
	
	pf := NewFieldParser("big", 1, customTypes, nil)
	
	field := model.FieldDef{
		Name: "test",
		Type: model.FieldType{
			Name:     "uint32",
			ByteSize: 4,
			Category: "custom",
		},
	}
	
	data := []byte{0x01, 0x02, 0x03, 0x04}
	result := pf.ParseField(context.Background(), data, field, 0)
	
	t.Logf("Result: %+v", result)
	t.Logf("Value: %v", result.Value)
	t.Logf("RawHex: %s", result.RawHex)
}

func TestParseStructArraySimple(t *testing.T) {
	// 测试结构体数组解析
	structDefs := []model.StructDef{
		{
			ID:   "test-struct",
			Name: "TestStruct",
			Kind: "struct",
			Size: 4,
			Fields: []model.FieldDef{
				{
					Name: "field1",
					Type: model.FieldType{
						Name:     "uint32",
						ByteSize: 4,
						Category: "custom",
					},
				},
			},
		},
	}
	
	customTypes := []model.CustomType{
		{Name: "uint32", ByteSize: 4, Category: "integer"},
	}
	
	pf := NewFieldParser("big", 1, customTypes, structDefs)
	
	field := model.FieldDef{
		Name: "array",
		Type: model.FieldType{
			Name:     "TestStruct",
			ByteSize: 12, // 3 * 4
			Category: "struct",
		},
		NestedRef: "test-struct",
		ArraySize: 3,
	}
	
	data := []byte{
		0x01, 0x02, 0x03, 0x04,
		0x05, 0x06, 0x07, 0x08,
		0x09, 0x0A, 0x0B, 0x0C,
	}
	
	result := pf.ParseField(context.Background(), data, field, 0)
	
	t.Logf("Result: %+v", result)
	t.Logf("Children count: %d", len(result.Children))
}
