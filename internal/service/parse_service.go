package service

import (
	"context"
	"fmt"

	"github.com/yourusername/toolbox/internal/model"
	"github.com/yourusername/toolbox/internal/stream"
)

// ParseService 解析服务
type ParseService struct {
	validator     *stream.HexValidator
	resultBuilder *stream.ResultBuilder
}

// NewParseService 创建解析服务
func NewParseService() *ParseService {
	return &ParseService{
		validator:     stream.NewHexValidator(),
		resultBuilder: stream.NewResultBuilder(),
	}
}

// Parse 解析16进制码流（带超时控制）
func (s *ParseService) Parse(
	ctx context.Context,
	hexInput string,
	structDef model.StructDef,
	customTypes []model.CustomType,
	structDefs []model.StructDef,
	byteOrder string,
	alignment int,
	streamOffset int,
) (model.ParseResult, error) {
	// 检查 context 是否已取消
	if err := ctx.Err(); err != nil {
		return model.ParseResult{}, fmt.Errorf("parse cancelled: %w", err)
	}

	// 1. 验证并清理 16 进制输入
	data, err := s.validator.ValidateAndClean(hexInput)
	if err != nil {
		return model.ParseResult{}, fmt.Errorf("invalid hex input: %w", err)
	}

	// 2. 校验偏移量
	if streamOffset < 0 {
		return model.ParseResult{}, fmt.Errorf("offset cannot be negative: %d", streamOffset)
	}
	if streamOffset >= len(data) {
		return model.ParseResult{}, fmt.Errorf("offset %d exceeds data length %d", streamOffset, len(data))
	}

	// 3. 从偏移位置截取数据
	data = data[streamOffset:]

	// 4. 创建字段解析器
	parser := stream.NewFieldParser(byteOrder, alignment, customTypes, structDefs)

	// 5. 构建解析结果（带 context）
	result := s.resultBuilder.BuildTree(ctx, data, structDef, parser, streamOffset)

	return result, nil
}

// ValidateAndClean 验证并清理16进制输入
func (s *ParseService) ValidateAndClean(input string) (string, error) {
	data, err := s.validator.ValidateAndClean(input)
	if err != nil {
		return "", err
	}
	return stream.ParseHexBytes(data), nil
}

// ParseMultipleInstances 解析多个结构体实例（带超时控制）
func (s *ParseService) ParseMultipleInstances(
	ctx context.Context,
	hexInput string,
	structDef model.StructDef,
	customTypes []model.CustomType,
	structDefs []model.StructDef,
	byteOrder string,
	alignment int,
	streamOffset int,
) ([]model.ParseResult, error) {
	// 检查 context 是否已取消
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("parse cancelled: %w", err)
	}

	// 1. 验证并清理 16 进制输入
	data, err := s.validator.ValidateAndClean(hexInput)
	if err != nil {
		return nil, fmt.Errorf("invalid hex input: %w", err)
	}

	// 2. 校验偏移量
	if streamOffset < 0 {
		return nil, fmt.Errorf("offset cannot be negative: %d", streamOffset)
	}
	if streamOffset >= len(data) {
		return nil, fmt.Errorf("offset %d exceeds data length %d", streamOffset, len(data))
	}

	// 3. 从偏移位置截取数据
	data = data[streamOffset:]

	// 4. 创建字段解析器
	parser := stream.NewFieldParser(byteOrder, alignment, customTypes, structDefs)

	// 5. 构建多个实例的解析结果（带 context）
	results := s.resultBuilder.BuildMultipleInstances(ctx, data, structDef, parser, streamOffset)

	return results, nil
}