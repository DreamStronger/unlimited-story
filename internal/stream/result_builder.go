package stream

import (
	"fmt"

	"github.com/yourusername/toolbox/internal/model"
)

// ResultBuilder 结果构建器
type ResultBuilder struct{}

// NewResultBuilder 创建结果构建器
func NewResultBuilder() *ResultBuilder {
	return &ResultBuilder{}
}

// BuildTree 构建树形结果
func (b *ResultBuilder) BuildTree(
	data []byte,
	structDef model.StructDef,
	parser *FieldParser,
	streamOffset int,
) model.ParseResult {
	result := model.ParseResult{
		StructName: structDef.Name,
		TotalBytes: len(data),
	}

	// 检查数据是否足够
	if len(data) < structDef.Size {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("insufficient data: struct needs %d bytes, got %d",
				structDef.Size, len(data)))
	}

	// 解析每个字段
	for _, field := range structDef.Fields {
		// 计算绝对偏移量（加上码流偏移）
		absoluteOffset := field.Offset + streamOffset

		fieldResult := parser.ParseField(data, field, field.Offset)

		// 更新偏移量为绝对偏移
		fieldResult.Offset = absoluteOffset

		if fieldResult.Warning != "" {
			result.Warnings = append(result.Warnings, fieldResult.Warning)
		}

		result.Fields = append(result.Fields, fieldResult)
	}

	return result
}

// BuildMultipleInstances 构建多个实例的结果（循环解析）
func (b *ResultBuilder) BuildMultipleInstances(
	data []byte,
	structDef model.StructDef,
	parser *FieldParser,
	streamOffset int,
) []model.ParseResult {
	var results []model.ParseResult
	structSize := structDef.Size
	currentOffset := streamOffset

	for currentOffset+structSize <= len(data) {
		chunk := data[currentOffset : currentOffset+structSize]
		result := b.BuildTree(chunk, structDef, parser, currentOffset)
		results = append(results, result)
		currentOffset += structSize
	}

	// 处理剩余数据
	if currentOffset < len(data) {
		chunk := data[currentOffset:]
		result := b.BuildTree(chunk, structDef, parser, currentOffset)
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("remaining %d bytes (partial struct)", len(data)-currentOffset))
		results = append(results, result)
	}

	return results
}

// FlattenResult 扁平化结果（用于导出）
func (b *ResultBuilder) FlattenResult(result model.ParseResult) []model.FieldResult {
	var flat []model.FieldResult

	for _, field := range result.Fields {
		flat = append(flat, b.flattenField(field)...)
	}

	return flat
}

// flattenField 扁平化单个字段
func (b *ResultBuilder) flattenField(field model.FieldResult) []model.FieldResult {
	var flat []model.FieldResult

	if len(field.Children) > 0 {
		// 递归扁平化子字段
		for _, child := range field.Children {
			child.Offset += field.Offset // 加上父级偏移
			flat = append(flat, b.flattenField(child)...)
		}
	} else {
		flat = append(flat, field)
	}

	return flat
}