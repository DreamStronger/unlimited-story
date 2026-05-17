package stream

import (
	"context"
	"testing"

	"github.com/yourusername/toolbox/internal/model"
)

func TestParsePointer(t *testing.T) {
	// 测试指针解析
	structDefs := []model.StructDef{
		{
			ID:   "node",
			Name: "Node",
			Kind: "struct",
			Size: 12, // value(4) + next*(4) + prev*(4)
			Fields: []model.FieldDef{
				{
					Name: "value",
					Type: model.FieldType{
						Name:     "uint32",
						ByteSize: 4,
						Category: "custom",
					},
				},
				{
					Name: "next",
					Type: model.FieldType{
						Name:     "Node*",
						ByteSize: 8, // 指针大小
						Category: "primitive",
					},
					IsPointer: true,
					NestedRef: "node",
				},
				{
					Name: "prev",
					Type: model.FieldType{
						Name:     "Node*",
						ByteSize: 8,
						Category: "primitive",
					},
					IsPointer: true,
					NestedRef: "node",
				},
			},
		},
	}
	
	customTypes := []model.CustomType{
		{Name: "uint32", ByteSize: 4, Category: "integer"},
	}
	
	pf := NewFieldParser("big", 8, customTypes, structDefs)
	
	data := []byte{
		0x01, 0x02, 0x03, 0x04, // value
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01, // next pointer
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x02, // prev pointer
	}
	
	// 解析整个结构体
	result := pf.parseNestedStruct(context.Background(), data, model.FieldDef{
		Type: model.FieldType{
			Name:     "Node",
			Category: "struct",
		},
		NestedRef: "node",
	})
	
	t.Logf("Result fields: %d", len(result))
	for i, f := range result {
		t.Logf("Field %d: %s = %v (pointer: %v)", i, f.Name, f.Value, f.IsPointer)
	}
}
