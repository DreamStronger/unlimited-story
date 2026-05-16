package stream

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"

	"github.com/yourusername/toolbox/internal/model"
)

// FieldParser 字段解析器
type FieldParser struct {
	byteOrder   string                   // "big" | "little"
	alignment   int                      // 对齐字节数
	customTypes map[string]model.CustomType // 自定义类型
	structDefs  map[string]model.StructDef  // 结构体定义
}

// NewFieldParser 创建字段解析器
func NewFieldParser(
	byteOrder string,
	alignment int,
	customTypes []model.CustomType,
	structDefs []model.StructDef,
) *FieldParser {
	ctMap := make(map[string]model.CustomType)
	for _, ct := range customTypes {
		ctMap[ct.Name] = ct
	}

	sdMap := make(map[string]model.StructDef)
	for _, sd := range structDefs {
		sdMap[sd.ID] = sd
		sdMap[sd.Name] = sd
	}

	return &FieldParser{
		byteOrder:   byteOrder,
		alignment:   alignment,
		customTypes: ctMap,
		structDefs:  sdMap,
	}
}

// ParseField 解析单个字段
func (p *FieldParser) ParseField(
	data []byte,
	field model.FieldDef,
	offset int,
) model.FieldResult {
	result := model.FieldResult{
		Name:      field.Name,
		Type:      field.Type.Name,
		Offset:    offset,
		ByteSize:  field.Type.ByteSize,
		BitOffset: field.BitOffset,
		BitWidth:  field.BitWidth,
		IsPointer: field.IsPointer,
		PromotedFrom: field.PromotedFrom,
	}

	// 1. 检查数据是否足够
	if offset+field.Type.ByteSize > len(data) {
		result.Warning = fmt.Sprintf("insufficient data: need %d bytes at offset %d, got %d bytes",
			field.Type.ByteSize, offset, len(data))
		return result
	}

	// 2. 提取原始字节
	result.RawHex = hex.EncodeToString(data[offset : offset+field.Type.ByteSize])

	// 3. 根据类型解析
	switch field.Type.Category {
	case "primitive":
		result.Value = p.parsePrimitive(data[offset:], field.Type)
	case "custom":
		result.Value = p.parseCustomType(data[offset:], field.Type)
	case "struct":
		result.Children = p.parseNestedStruct(data[offset:], field)
	case "union":
		result.Children = p.parseUnion(data[offset:], field)
	}

	// 4. 处理数组
	if field.ArraySize > 0 {
		result.Value = p.parseArray(data[offset:], field)
	}

	// 5. 处理位域
	if field.BitWidth > 0 {
		result.Value = p.parseBitField(data[offset:], field)
	}

	// 6. 处理指针
	if field.IsPointer {
		result.IsPointer = true
		result.Value = p.parsePointer(data[offset:], field.Type)
	}

	return result
}

// parsePrimitive 解析基本类型
func (p *FieldParser) parsePrimitive(data []byte, fieldType model.FieldType) interface{} {
	switch fieldType.Name {
	case "uint8":
		return data[0]
	case "int8":
		return int8(data[0])
	case "uint16":
		if p.byteOrder == "big" {
			return binary.BigEndian.Uint16(data)
		}
		return binary.LittleEndian.Uint16(data)
	case "int16":
		if p.byteOrder == "big" {
			return int16(binary.BigEndian.Uint16(data))
		}
		return int16(binary.LittleEndian.Uint16(data))
	case "uint32":
		if p.byteOrder == "big" {
			return binary.BigEndian.Uint32(data)
		}
		return binary.LittleEndian.Uint32(data)
	case "int32":
		if p.byteOrder == "big" {
			return int32(binary.BigEndian.Uint32(data))
		}
		return int32(binary.LittleEndian.Uint32(data))
	case "uint64":
		if p.byteOrder == "big" {
			return binary.BigEndian.Uint64(data)
		}
		return binary.LittleEndian.Uint64(data)
	case "int64":
		if p.byteOrder == "big" {
			return int64(binary.BigEndian.Uint64(data))
		}
		return int64(binary.LittleEndian.Uint64(data))
	case "float":
		bits := binary.BigEndian.Uint32(data)
		if p.byteOrder == "little" {
			bits = binary.LittleEndian.Uint32(data)
		}
		return math.Float32frombits(bits)
	case "double":
		bits := binary.BigEndian.Uint64(data)
		if p.byteOrder == "little" {
			bits = binary.LittleEndian.Uint64(data)
		}
		return math.Float64frombits(bits)
	}
	return nil
}

// parseCustomType 解析自定义类型
func (p *FieldParser) parseCustomType(data []byte, fieldType model.FieldType) interface{} {
	customType, ok := p.customTypes[fieldType.Name]
	if !ok {
		return nil
	}

	switch customType.Category {
	case "integer":
		if customType.Signed {
			return p.parseSignedInteger(data, customType.ByteSize)
		}
		return p.parseUnsignedInteger(data, customType.ByteSize)
	case "float":
		if customType.ByteSize == 4 {
			return p.parseFloat32(data)
		} else if customType.ByteSize == 8 {
			return p.parseFloat64(data)
		}
	case "binary":
		return hex.EncodeToString(data[:customType.ByteSize])
	}

	return nil
}

// parseSignedInteger 解析有符号整数
func (p *FieldParser) parseSignedInteger(data []byte, byteSize int) int64 {
	var value int64
	for i := 0; i < byteSize; i++ {
		if p.byteOrder == "big" {
			value = (value << 8) | int64(data[i])
		} else {
			value = (value << 8) | int64(data[byteSize-1-i])
		}
	}

	// 处理符号位
	if value >= (1 << (byteSize*8 - 1)) {
		value -= (1 << (byteSize * 8))
	}

	return value
}

// parseUnsignedInteger 解析无符号整数
func (p *FieldParser) parseUnsignedInteger(data []byte, byteSize int) uint64 {
	var value uint64
	for i := 0; i < byteSize; i++ {
		if p.byteOrder == "big" {
			value = (value << 8) | uint64(data[i])
		} else {
			value = (value << 8) | uint64(data[byteSize-1-i])
		}
	}
	return value
}

// parseFloat32 解析 32 位浮点数
func (p *FieldParser) parseFloat32(data []byte) float32 {
	bits := binary.BigEndian.Uint32(data)
	if p.byteOrder == "little" {
		bits = binary.LittleEndian.Uint32(data)
	}
	return math.Float32frombits(bits)
}

// parseFloat64 解析 64 位浮点数
func (p *FieldParser) parseFloat64(data []byte) float64 {
	bits := binary.BigEndian.Uint64(data)
	if p.byteOrder == "little" {
		bits = binary.LittleEndian.Uint64(data)
	}
	return math.Float64frombits(bits)
}

// parseBitField 解析位域
func (p *FieldParser) parseBitField(data []byte, field model.FieldDef) uint64 {
	var value uint64
	for i := 0; i < field.Type.ByteSize; i++ {
		value = (value << 8) | uint64(data[i])
	}

	// 提取指定位
	mask := uint64((1 << field.BitWidth) - 1)
	return (value >> field.BitOffset) & mask
}

// parseArray 解析数组
func (p *FieldParser) parseArray(data []byte, field model.FieldDef) []interface{} {
	var result []interface{}
	elemSize := field.Type.ByteSize

	for i := 0; i < field.ArraySize; i++ {
		offset := i * elemSize
		if offset+elemSize > len(data) {
			break
		}

		switch field.Type.Category {
		case "primitive":
			result = append(result, p.parsePrimitive(data[offset:], field.Type))
		case "custom":
			result = append(result, p.parseCustomType(data[offset:], field.Type))
		default:
			result = append(result, hex.EncodeToString(data[offset:offset+elemSize]))
		}
	}

	return result
}

// parsePointer 解析指针
func (p *FieldParser) parsePointer(data []byte, fieldType model.FieldType) string {
	// 指针在码流中只是地址值，无法解引用
	return fmt.Sprintf("0x%s", hex.EncodeToString(data[:fieldType.ByteSize]))
}

// parseNestedStruct 解析嵌套结构体
func (p *FieldParser) parseNestedStruct(data []byte, field model.FieldDef) []model.FieldResult {
	structDef, ok := p.structDefs[field.NestedRef]
	if !ok {
		return nil
	}

	var results []model.FieldResult
	for _, nestedField := range structDef.Fields {
		result := p.ParseField(data, nestedField, nestedField.Offset)
		results = append(results, result)
	}

	return results
}

// parseUnion 解析联合体
func (p *FieldParser) parseUnion(data []byte, field model.FieldDef) []model.FieldResult {
	structDef, ok := p.structDefs[field.NestedRef]
	if !ok {
		return nil
	}

	var results []model.FieldResult
	// 联合体：所有字段共享同一偏移量
	for _, nestedField := range structDef.Fields {
		result := p.ParseField(data, nestedField, 0) // 联合体偏移为0
		results = append(results, result)
	}

	return results
}