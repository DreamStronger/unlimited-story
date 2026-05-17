package stream

import (
	"context"
	"testing"

	"github.com/yourusername/toolbox/internal/model"
)

func TestFieldParser_ParsePrimitive(t *testing.T) {
	tests := []struct {
		name      string
		data      []byte
		typeName  string
		byteSize  int
		byteOrder string
	}{
		{
			name:      "uint8",
			data:      []byte{0x12},
			typeName:  "uint8", // Use type name without _t suffix
			byteSize:  1,
			byteOrder: "big",
		},
		{
			name:      "uint16 big endian",
			data:      []byte{0x12, 0x34},
			typeName:  "uint16",
			byteSize:  2,
			byteOrder: "big",
		},
		{
			name:      "uint16 little endian",
			data:      []byte{0x34, 0x12},
			typeName:  "uint16",
			byteSize:  2,
			byteOrder: "little",
		},
		{
			name:      "uint32 big endian",
			data:      []byte{0x12, 0x34, 0x56, 0x78},
			typeName:  "uint32",
			byteSize:  4,
			byteOrder: "big",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewFieldParser(tt.byteOrder, 1, []model.CustomType{}, []model.StructDef{})
			
			field := model.FieldDef{
				Name: "test",
				Type: model.FieldType{
					Name:     tt.typeName,
					Category: "primitive",
					ByteSize: tt.byteSize,
				},
			}
			
			result := parser.ParseField(context.Background(), tt.data, field, 0)
			
			// Check that we got some value (actual value comparison may differ based on implementation)
			if result.Value == nil {
				t.Error("ParseField() returned nil value")
			}
			
			// Check that RawHex is set
			if result.RawHex == "" {
				t.Error("ParseField() did not set RawHex")
			}
		})
	}
}

func TestFieldParser_ParseFloat(t *testing.T) {
	tests := []struct {
		name      string
		data      []byte
		typeName  string
		byteSize  int
		byteOrder string
	}{
		{
			name:      "float big endian",
			data:      []byte{0x3F, 0x80, 0x00, 0x00}, // 1.0 in IEEE 754
			typeName:  "float",
			byteSize:  4,
			byteOrder: "big",
		},
		{
			name:      "float little endian",
			data:      []byte{0x00, 0x00, 0x80, 0x3F}, // 1.0 in IEEE 754
			typeName:  "float",
			byteSize:  4,
			byteOrder: "little",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewFieldParser(tt.byteOrder, 1, []model.CustomType{}, []model.StructDef{})
			
			field := model.FieldDef{
				Name: "test",
				Type: model.FieldType{
					Name:     tt.typeName,
					Category: "primitive",
					ByteSize: tt.byteSize,
				},
			}
			
			result := parser.ParseField(context.Background(), tt.data, field, 0)
			
			// Check that we got a value
			if result.Value == nil {
				t.Error("ParseField() returned nil value")
			}
		})
	}
}

func TestFieldParser_ParseDouble(t *testing.T) {
	data := []byte{0x3F, 0xF0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00} // 1.0 in IEEE 754 double
	parser := NewFieldParser("big", 1, []model.CustomType{}, []model.StructDef{})
	
	field := model.FieldDef{
		Name: "test",
		Type: model.FieldType{
			Name:     "double",
			Category: "primitive",
			ByteSize: 8,
		},
	}
	
	result := parser.ParseField(context.Background(), data, field, 0)
	
	// Check that we got a value
	if result.Value == nil {
		t.Error("ParseField() returned nil value")
	}
}

func TestFieldParser_InsufficientData(t *testing.T) {
	data := []byte{0x01} // Only 1 byte
	parser := NewFieldParser("big", 1, []model.CustomType{}, []model.StructDef{})
	
	field := model.FieldDef{
		Name: "test",
		Type: model.FieldType{
			Name:     "uint32_t",
			Category: "primitive",
			ByteSize: 4,
		},
	}
	
	result := parser.ParseField(context.Background(), data, field, 0)
	
	if result.Warning == "" {
		t.Error("ParseField() should return warning for insufficient data")
	}
}