package parser

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/toolbox/internal/model"
)

// formatTime 格式化时间为字符串
func formatTime(t time.Time) string {
	return t.Format(time.RFC3339)
}

// SemanticAnalyzer 语义分析器
type SemanticAnalyzer struct {
	structs     map[string]*model.StructDef
	customTypes map[string]model.CustomType
	typedefs     map[string]string // typedef 名称 -> 目标类型名称
}

// NewSemanticAnalyzer 创建语义分析器
func NewSemanticAnalyzer(customTypes []model.CustomType, typedefs []model.Typedef) *SemanticAnalyzer {
	ctMap := make(map[string]model.CustomType)
	for _, ct := range customTypes {
		ctMap[ct.Name] = ct
	}

	tdMap := make(map[string]string)
	for _, td := range typedefs {
		tdMap[td.Name] = td.TargetName
	}

	return &SemanticAnalyzer{
		structs:     make(map[string]*model.StructDef),
		customTypes: ctMap,
		typedefs:    tdMap,
	}
}

// Analyze 分析声明
func (a *SemanticAnalyzer) Analyze(decls []Decl) ([]model.StructDef, []model.Typedef, error) {
	// 第一遍：收集所有类型定义
	for _, decl := range decls {
		switch d := decl.(type) {
		case *StructDecl:
			if d.Name != "" {
				// 如果已存在且不是前向声明，跳过
				if existing, ok := a.structs[d.Name]; ok && !existing.IsForwardDeclaration {
					continue
				}
				a.structs[d.Name] = &model.StructDef{
					ID:                   uuid.New().String(),
					Name:                 d.Name,
					Kind:                 d.Kind,
					IsForwardDeclaration: d.IsForwardDeclaration,
					CreatedAt:            formatTime(time.Now()),
					UpdatedAt:            formatTime(time.Now()),
				}
			}
		case *TypedefDecl:
			a.typedefs[d.Name] = d.TargetName
		}
	}

	// 第二遍：解析结构体字段（跳过前向声明）
	var structDefs []model.StructDef
	var typedefDefs []model.Typedef

	for _, decl := range decls {
		switch d := decl.(type) {
		case *StructDecl:
			if d.IsForwardDeclaration {
				continue // 跳过前向声明
			}
			structDef, err := a.analyzeStructDecl(d)
			if err != nil {
				return nil, nil, err
			}
			structDefs = append(structDefs, *structDef)
		case *TypedefDecl:
			typedefDefs = append(typedefDefs, model.Typedef{
				ID:         uuid.New().String(),
				Name:       d.Name,
				TargetName: d.TargetName,
				CreatedAt:  formatTime(time.Now()),
			})
		}
	}

	return structDefs, typedefDefs, nil
}

// analyzeStructDecl 分析单个结构体声明
func (a *SemanticAnalyzer) analyzeStructDecl(decl *StructDecl) (*model.StructDef, error) {
	structDef := a.structs[decl.Name]
	if structDef == nil {
		structDef = &model.StructDef{
			ID:        uuid.New().String(),
			Name:      decl.Name,
			Kind:      decl.Kind,
			CreatedAt: formatTime(time.Now()),
			UpdatedAt: formatTime(time.Now()),
		}
	}

	// 解析字段
	fields, err := a.analyzeFields(decl.Fields, 0)
	if err != nil {
		return nil, err
	}

	// 处理匿名结构体/联合的字段提升
	if decl.Kind == "struct" {
		fields = a.flattenAnonymousFields(fields, "")
	}

	structDef.Fields = fields
	structDef.Size = a.calculateSize(fields, decl.Kind == "union")

	return structDef, nil
}

// analyzeFields 分析字段列表
func (a *SemanticAnalyzer) analyzeFields(fieldDecls []FieldDecl, baseOffset int) ([]model.FieldDef, error) {
	var fields []model.FieldDef
	currentOffset := baseOffset

	for _, fieldDecl := range fieldDecls {
		fieldDef, err := a.analyzeField(fieldDecl, currentOffset)
		if err != nil {
			return nil, err
		}

		fields = append(fields, fieldDef)

		// 更新偏移量（联合体不更新）
		if fieldDef.Type.Category != "union" {
			currentOffset += fieldDef.Type.ByteSize
		}
	}

	return fields, nil
}

// analyzeField 分析单个字段
func (a *SemanticAnalyzer) analyzeField(fieldDecl FieldDecl, offset int) (model.FieldDef, error) {
	fieldDef := model.FieldDef{
		Name:      fieldDecl.Name,
		Offset:    offset,
		BitWidth:  fieldDecl.BitWidth,
		ArraySize: fieldDecl.ArraySize,
		IsPointer: fieldDecl.IsPointer,
	}

	// 解析类型
	fieldType, err := a.resolveType(fieldDecl.Type)
	if err != nil {
		return model.FieldDef{}, err
	}

	fieldDef.Type = fieldType

	// 处理嵌套结构体/联合
	if fieldDecl.Type.NestedDecl != nil {
		nestedDef, err := a.analyzeStructDecl(fieldDecl.Type.NestedDecl)
		if err != nil {
			return model.FieldDef{}, err
		}
		fieldDef.NestedRef = nestedDef.ID
		fieldDef.IsAnonymous = fieldDecl.Name == ""
		a.structs[nestedDef.ID] = nestedDef
	}

	return fieldDef, nil
}

// resolveType 解析类型
func (a *SemanticAnalyzer) resolveType(typeSpec TypeSpec) (model.FieldType, error) {
	// 1. 检查基本类型
	if basicType, ok := basicTypes[typeSpec.Name]; ok {
		return basicType, nil
	}

	// 2. 检查 typedef
	if targetName, ok := a.typedefs[typeSpec.Name]; ok {
		// 递归解析 typedef 目标类型
		return a.resolveType(TypeSpec{Name: targetName, Category: typeSpec.Category})
	}

	// 3. 检查自定义类型
	if customType, ok := a.customTypes[typeSpec.Name]; ok {
		return model.FieldType{
			Category: "custom",
			Name:     customType.Name,
			ByteSize: customType.ByteSize,
		}, nil
	}

	// 4. 检查结构体（支持前向引用）
	if structDef, ok := a.structs[typeSpec.Name]; ok {
		// 如果是前向声明，返回占位符类型
		if structDef.IsForwardDeclaration {
			return model.FieldType{
				Category:  "struct",
				Name:      typeSpec.Name,
				ByteSize:  0, // 大小未知
				IsForward: true,
			}, nil
		}

		return model.FieldType{
			Category:  typeSpec.Category,
			Name:      typeSpec.Name,
			ByteSize:  structDef.Size,
			IsForward: false,
		}, nil
	}

	return model.FieldType{}, fmt.Errorf("unknown type: %s", typeSpec.Name)
}

// flattenAnonymousFields 扁平化匿名结构体/联合的字段
func (a *SemanticAnalyzer) flattenAnonymousFields(fields []model.FieldDef, parentPath string) []model.FieldDef {
	var result []model.FieldDef

	for _, field := range fields {
		// 检查是否为匿名结构体/联合
		if field.Name == "" && (field.Type.Category == "struct" || field.Type.Category == "union") {
			// 获取嵌套结构体定义
			nestedDef, ok := a.structs[field.NestedRef]
			if !ok {
				continue
			}

			// 提升子字段到当前层级
			for _, nestedField := range nestedDef.Fields {
				promotedField := nestedField
				promotedField.Offset += field.Offset // 加上父级偏移

				// 记录提升来源
				if parentPath != "" {
					promotedField.PromotedFrom = parentPath + "." + field.Type.Name
				} else {
					promotedField.PromotedFrom = field.Type.Name
				}

				// 如果子字段也是匿名的，递归提升
				if nestedField.IsAnonymous {
					result = append(result, a.flattenAnonymousFields([]model.FieldDef{promotedField}, promotedField.PromotedFrom)...)
				} else {
					result = append(result, promotedField)
				}
			}
		} else {
			result = append(result, field)
		}
	}

	return result
}

// calculateSize 计算结构体/联合体大小
func (a *SemanticAnalyzer) calculateSize(fields []model.FieldDef, isUnion bool) int {
	if isUnion {
		// 联合体：取最大字段大小
		maxSize := 0
		for _, field := range fields {
			if field.Type.ByteSize > maxSize {
				maxSize = field.Type.ByteSize
			}
		}
		return maxSize
	}

	// 结构体：累加所有字段大小
	totalSize := 0
	for _, field := range fields {
		totalSize += field.Type.ByteSize
	}
	return totalSize
}

// 基本类型映射
var basicTypes = map[string]model.FieldType{
	"char":           {Category: "primitive", Name: "int8", ByteSize: 1},
	"signed char":    {Category: "primitive", Name: "int8", ByteSize: 1},
	"unsigned char":  {Category: "primitive", Name: "uint8", ByteSize: 1},
	"short":          {Category: "primitive", Name: "int16", ByteSize: 2},
	"signed short":   {Category: "primitive", Name: "int16", ByteSize: 2},
	"unsigned short": {Category: "primitive", Name: "uint16", ByteSize: 2},
	"int":            {Category: "primitive", Name: "int32", ByteSize: 4},
	"signed int":     {Category: "primitive", Name: "int32", ByteSize: 4},
	"unsigned int":   {Category: "primitive", Name: "uint32", ByteSize: 4},
	"long":           {Category: "primitive", Name: "int32", ByteSize: 4},
	"unsigned long":  {Category: "primitive", Name: "uint32", ByteSize: 4},
	"long long":      {Category: "primitive", Name: "int64", ByteSize: 8},
	"unsigned long long": {Category: "primitive", Name: "uint64", ByteSize: 8},
	"float":          {Category: "primitive", Name: "float", ByteSize: 4},
	"double":         {Category: "primitive", Name: "double", ByteSize: 8},
	"int8_t":         {Category: "primitive", Name: "int8", ByteSize: 1},
	"uint8_t":        {Category: "primitive", Name: "uint8", ByteSize: 1},
	"int16_t":        {Category: "primitive", Name: "int16", ByteSize: 2},
	"uint16_t":       {Category: "primitive", Name: "uint16", ByteSize: 2},
	"int32_t":        {Category: "primitive", Name: "int32", ByteSize: 4},
	"uint32_t":       {Category: "primitive", Name: "uint32", ByteSize: 4},
	"int64_t":        {Category: "primitive", Name: "int64", ByteSize: 8},
	"uint64_t":       {Category: "primitive", Name: "uint64", ByteSize: 8},
}