package stream

import (
	"context"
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
	depth       int                      // 当前嵌套深度
	maxDepth    int                      // 最大嵌套深度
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
		depth:       0,
		maxDepth:    50, // 最大嵌套深度50层
	}
}

// ParseField 解析单个字段（带超时控制）
func (p *FieldParser) ParseField(
	ctx context.Context,
	data []byte,
	field model.FieldDef,
	offset int,
) model.FieldResult {
	result := model.FieldResult{
		Name:         field.Name,
		Type:         field.Type.Name,
		Offset:       offset,
		ByteSize:     field.Type.ByteSize,
		BitOffset:    field.BitOffset,
		BitWidth:     field.BitWidth,
		IsPointer:    field.IsPointer,
		PromotedFrom: field.PromotedFrom,
		Children:     []model.FieldResult{}, // 初始化为空数组
	}

	// 检查 context 是否已取消
	if ctx.Err() != nil {
		result.Warning = fmt.Sprintf("parse timeout or cancelled: %v", ctx.Err())
		return result
	}

	// 1. 检查数据是否足够
	if offset+field.Type.ByteSize > len(data) {
		result.Warning = fmt.Sprintf("insufficient data: need %d bytes at offset %d, got %d bytes",
			field.Type.ByteSize, offset, len(data))
		return result
	}

	// 2. 提取原始字节
	result.RawHex = hex.EncodeToString(data[offset : offset+field.Type.ByteSize])

	// 3. 处理指针（指针字段不递归解析，只解析地址值）
	if field.IsPointer {
		result.IsPointer = true
		result.Value = p.parsePointer(data[offset:], field.Type)
		// 指针字段不继续解析子字段，直接返回
		return result
	}

	// 4. 根据类型解析
	// 特殊处理：结构体数组需要循环解析每个元素
	if field.ArraySize > 0 && (field.Type.Category == "struct" || field.Type.Category == "union") {
		result.Children = p.parseStructArray(ctx, data[offset:], field)
	} else if field.ArraySize > 0 && field.Type.Category == "custom" {
		// 自定义类型数组：生成 children，让前端可以展开查看每个元素
		result.Children = p.parseCustomTypeArray(ctx, data[offset:], field)
	} else if field.ArraySize > 0 && field.Type.Category == "primitive" {
		// 基本类型数组：生成 children，让前端可以展开查看每个元素
		result.Children = p.parsePrimitiveArray(ctx, data[offset:], field)
	} else {
		switch field.Type.Category {
		case "primitive":
			result.Value = p.parsePrimitive(data[offset:], field.Type)
		case "custom":
			result.Value = p.parseCustomType(data[offset:], field.Type)
		case "struct":
			result.Children = p.parseNestedStruct(ctx, data[offset:], field)
		case "union":
			result.Children = p.parseUnion(ctx, data[offset:], field)
		}
	}

	// 6. 处理位域
	if field.BitWidth > 0 {
		bitValue := p.parseBitField(data[offset:], field)
		result.Value = bitValue
		// 位域的 RawHex 应该只显示位域本身的十六进制值，而非整个存储单元
		byteCount := (field.BitWidth + 7) / 8
		result.RawHex = fmt.Sprintf("%0*x", byteCount*2, bitValue)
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
	if p.byteOrder == "big" {
		// 大端序：从低地址到高地址，高位在前
		for i := 0; i < field.Type.ByteSize; i++ {
			value = (value << 8) | uint64(data[i])
		}
	} else {
		// 小端序：从高地址到低地址读取，构造大端序的 value
		for i := field.Type.ByteSize - 1; i >= 0; i-- {
			value = (value << 8) | uint64(data[i])
		}
	}

	// 位域从高位开始分配
	// 例如 struct { int a:16; int b:16; }，大端序码流 0x12345678
	// a 占据 bits [31:16]，b 占据 bits [15:0]
	// BitOffset 表示从最低位开始的偏移
	// 所以 a 的 BitOffset=0，但实际在高位，需要调整
	totalBits := field.Type.ByteSize * 8
	shift := totalBits - field.BitOffset - field.BitWidth
	mask := uint64((1 << field.BitWidth) - 1)
	return (value >> shift) & mask
}

// parseArray 解析数组
func (p *FieldParser) parseArray(data []byte, field model.FieldDef) []interface{} {
	var result []interface{}
	// 数组总大小 / 元素个数 = 单个元素大小
	elemSize := field.Type.ByteSize / field.ArraySize
	if elemSize == 0 {
		elemSize = 1 // 防止除零错误
	}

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

// parseNestedStruct 解析嵌套结构体（带超时控制）
func (p *FieldParser) parseNestedStruct(ctx context.Context, data []byte, field model.FieldDef) []model.FieldResult {
	structDef, ok := p.structDefs[field.NestedRef]
	if !ok {
		return []model.FieldResult{}
	}

	// 检查嵌套深度（防止无限递归）
	if p.depth >= p.maxDepth {
		return []model.FieldResult{
			{
				Name:   field.Name,
				Type:   structDef.Name,
				Offset: 0,
				Warning: "maximum nesting depth reached",
			},
		}
	}

	// 检查 context 是否已取消
	if ctx.Err() != nil {
		return []model.FieldResult{
			{
				Name:   field.Name,
				Type:   structDef.Name,
				Offset: 0,
				Warning: fmt.Sprintf("parse timeout or cancelled: %v", ctx.Err()),
			},
		}
	}

	// 增加深度
	p.depth++
	defer func() { p.depth-- }()

	results := make([]model.FieldResult, 0, len(structDef.Fields))
	for _, nestedField := range structDef.Fields {
		// 检查 context 是否已取消
		if ctx.Err() != nil {
			// 添加超时警告并停止解析
			results = append(results, model.FieldResult{
				Name:   nestedField.Name,
				Type:   nestedField.Type.Name,
				Offset: nestedField.Offset,
				Warning: "parse timeout or cancelled",
			})
			break
		}

		result := p.ParseField(ctx, data, nestedField, nestedField.Offset)
		results = append(results, result)
	}

	return results
}

// parseUnion 解析联合体（带超时控制）
func (p *FieldParser) parseUnion(ctx context.Context, data []byte, field model.FieldDef) []model.FieldResult {
	structDef, ok := p.structDefs[field.NestedRef]
	if !ok {
		return []model.FieldResult{} // 返回空数组而不是 nil
	}

	// 检查嵌套深度（防止无限递归）
	if p.depth >= p.maxDepth {
		return []model.FieldResult{
			{
				Name:   field.Name,
				Type:   structDef.Name,
				Offset: 0,
				Warning: "maximum nesting depth reached",
			},
		}
	}

	// 检查 context 是否已取消
	if ctx.Err() != nil {
		return []model.FieldResult{
			{
				Name:   field.Name,
				Type:   structDef.Name,
				Offset: 0,
				Warning: fmt.Sprintf("parse timeout or cancelled: %v", ctx.Err()),
			},
		}
	}

	// 增加深度
	p.depth++
	defer func() { p.depth-- }()

	results := make([]model.FieldResult, 0, len(structDef.Fields))
	// 联合体：所有字段共享同一偏移量
	for _, nestedField := range structDef.Fields {
		// 检查 context 是否已取消
		if ctx.Err() != nil {
			results = append(results, model.FieldResult{
				Name:   nestedField.Name,
				Type:   nestedField.Type.Name,
				Offset: 0,
				Warning: "parse timeout or cancelled",
			})
			break
		}

		result := p.ParseField(ctx, data, nestedField, 0) // 联合体偏移为0
		results = append(results, result)
	}

	return results
}

// parseStructArray 解析结构体数组（带超时控制）
func (p *FieldParser) parseStructArray(ctx context.Context, data []byte, field model.FieldDef) []model.FieldResult {
	structDef, ok := p.structDefs[field.NestedRef]
	if !ok {
		return []model.FieldResult{}
	}

	// 计算单个元素大小
	elemSize := structDef.Size
	if elemSize == 0 {
		return []model.FieldResult{}
	}

	results := make([]model.FieldResult, 0, field.ArraySize)

	// 循环解析每个数组元素
	for i := 0; i < field.ArraySize; i++ {
		// 检查 context 是否已取消
		if ctx.Err() != nil {
			// 添加超时警告并停止解析
			results = append(results, model.FieldResult{
				Name:   fmt.Sprintf("[%d]", i),
				Type:   field.Type.Name,
				Offset: i * elemSize,
				Warning: "parse timeout or cancelled",
			})
			break
		}

		elemOffset := i * elemSize
		if elemOffset+elemSize > len(data) {
			break
		}

		// 为每个元素创建一个虚拟字段，包含该元素的所有子字段
		elemData := data[elemOffset:]
		elemResult := model.FieldResult{
			Name:     fmt.Sprintf("[%d]", i),
			Type:     field.Type.Name,
			Offset:   elemOffset,
			ByteSize: elemSize,
			RawHex:   hex.EncodeToString(elemData[:elemSize]),
			Children: []model.FieldResult{},
		}

		// 解析该元素的所有字段
		for _, nestedField := range structDef.Fields {
			// 检查 context 是否已取消
			if ctx.Err() != nil {
				elemResult.Warning = "parse timeout or cancelled"
				break
			}

			childResult := p.ParseField(ctx, elemData, nestedField, nestedField.Offset)
			elemResult.Children = append(elemResult.Children, childResult)
		}

		results = append(results, elemResult)
	}

	return results
}

// parseCustomTypeArray 解析自定义类型数组（生成 children，让前端可以展开）
func (p *FieldParser) parseCustomTypeArray(ctx context.Context, data []byte, field model.FieldDef) []model.FieldResult {
	// 计算单个元素大小
	elemSize := field.Type.ByteSize / field.ArraySize
	if elemSize == 0 {
		return []model.FieldResult{}
	}

	results := make([]model.FieldResult, 0, field.ArraySize)

	for i := 0; i < field.ArraySize; i++ {
		// 检查 context 是否已取消
		if ctx.Err() != nil {
			results = append(results, model.FieldResult{
				Name:     fmt.Sprintf("[%d]", i),
				Type:     field.Type.Name,
				Offset:   i * elemSize,
				Warning:  "parse timeout or cancelled",
			})
			break
		}

		elemOffset := i * elemSize
		if elemOffset+elemSize > len(data) {
			break
		}

		elemData := data[elemOffset:]
		elemResult := model.FieldResult{
			Name:     fmt.Sprintf("[%d]", i),
			Type:     field.Type.Name,
			Offset:   elemOffset,
			ByteSize: elemSize,
			RawHex:   hex.EncodeToString(elemData[:elemSize]),
			Value:    p.parseCustomType(elemData, field.Type),
		}

		results = append(results, elemResult)
	}

	return results
}

// parsePrimitiveArray 解析基本类型数组（生成 children，让前端可以展开）
func (p *FieldParser) parsePrimitiveArray(ctx context.Context, data []byte, field model.FieldDef) []model.FieldResult {
	// 计算单个元素大小
	elemSize := field.Type.ByteSize / field.ArraySize
	if elemSize == 0 {
		return []model.FieldResult{}
	}

	results := make([]model.FieldResult, 0, field.ArraySize)

	for i := 0; i < field.ArraySize; i++ {
		// 检查 context 是否已取消
		if ctx.Err() != nil {
			results = append(results, model.FieldResult{
				Name:     fmt.Sprintf("[%d]", i),
				Type:     field.Type.Name,
				Offset:   i * elemSize,
				Warning:  "parse timeout or cancelled",
			})
			break
		}

		elemOffset := i * elemSize
		if elemOffset+elemSize > len(data) {
			break
		}

		elemData := data[elemOffset:]
		elemResult := model.FieldResult{
			Name:     fmt.Sprintf("[%d]", i),
			Type:     field.Type.Name,
			Offset:   elemOffset,
			ByteSize: elemSize,
			RawHex:   hex.EncodeToString(elemData[:elemSize]),
			Value:    p.parsePrimitive(elemData, field.Type),
		}

		results = append(results, elemResult)
	}

	return results
}