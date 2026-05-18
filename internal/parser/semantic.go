package parser

import (
	"fmt"
	"strings"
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
	typeCache   map[string]model.FieldType // 类型解析缓存
	alignment   int                      // 字节对齐值（0表示自然对齐）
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
		typeCache:   make(map[string]model.FieldType),
		alignment:   0, // 默认自然对齐
	}
}

// SetAlignment 设置字节对齐值
func (a *SemanticAnalyzer) SetAlignment(alignment int) {
	a.alignment = alignment
}

// alignUp 计算对齐后的偏移量
func (a *SemanticAnalyzer) alignUp(offset, typeAlign int) int {
	// 如果用户设置了对齐值，取较小值
	effectiveAlign := typeAlign
	if a.alignment > 0 && a.alignment < typeAlign {
		effectiveAlign = a.alignment
	}
	return (offset + effectiveAlign - 1) / effectiveAlign * effectiveAlign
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
			// 处理 typedef
			// 如果 typedef 的目标类型是匿名结构体/联合，需要解析并命名
			if d.TypeSpec != nil && d.TypeSpec.NestedDecl != nil {
				// 解析匿名结构体/联合
				nestedDef, err := a.analyzeStructDecl(d.TypeSpec.NestedDecl)
				if err != nil {
					return nil, nil, err
				}
				// 使用 typedef 名称作为结构体名称
				nestedDef.Name = d.Name
				// 如果结构体没有标签名（真正的匿名），使用 typedef 名称，并将 kind 改为非 anonymous
				if d.TypeSpec.NestedDecl.Name == "" && strings.HasPrefix(nestedDef.Kind, "anonymous_") {
					nestedDef.Kind = strings.TrimPrefix(nestedDef.Kind, "anonymous_")
				}
				a.structs[d.Name] = nestedDef
			} else {
				// 普通 typedef（指向已定义类型）
				a.typedefs[d.Name] = d.TargetName
			}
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
			// typedef 已经在第一遍处理，这里只添加到返回列表
			typedefDefs = append(typedefDefs, model.Typedef{
				ID:         uuid.New().String(),
				Name:       d.Name,
				TargetName: d.TargetName,
				CreatedAt:  formatTime(time.Now()),
			})
		}
	}

	// 添加所有嵌套的结构体/联合体定义（匿名定义）
	// 这些定义在 analyzeField 中被存储到 a.structs，但没有被添加到 structDefs
	for _, nestedDef := range a.structs {
		// 检查是否已经在 structDefs 中（通过 ID 查找）
		found := false
		for _, def := range structDefs {
			if def.ID == nestedDef.ID {
				found = true
				break
			}
		}
		if !found {
			structDefs = append(structDefs, *nestedDef)
		}
	}

	return structDefs, typedefDefs, nil
}

// analyzeStructDecl 分析单个结构体声明
func (a *SemanticAnalyzer) analyzeStructDecl(decl *StructDecl) (*model.StructDef, error) {
	structDef := a.structs[decl.Name]
	if structDef == nil {
		// 根据名称是否为空设置 Kind
		kind := decl.Kind
		if decl.Name == "" {
			// 匿名结构体/联合体
			kind = "anonymous_" + decl.Kind
		}

		structDef = &model.StructDef{
			ID:        uuid.New().String(),
			Name:      decl.Name,
			Kind:      kind,
			CreatedAt: formatTime(time.Now()),
			UpdatedAt: formatTime(time.Now()),
		}
	}

	// 解析字段
	// 对于 union，所有字段都从 offset 0 开始
	// 对于 struct，字段按顺序排列
	fields, err := a.analyzeFields(decl.Fields, 0, decl.Kind == "union")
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
// isUnion: 是否为联合体（union 的所有字段都从 offset 0 开始）
func (a *SemanticAnalyzer) analyzeFields(fieldDecls []FieldDecl, baseOffset int, isUnion bool) ([]model.FieldDef, error) {
	var fields []model.FieldDef
	currentOffset := baseOffset

	// 位域状态跟踪
	bitFieldOffset := 0    // 当前位域存储单元的偏移量
	bitFieldBitsUsed := 0  // 当前存储单元已使用的位数
	bitFieldUnitSize := 0  // 当前存储单元的大小（字节）

	for _, fieldDecl := range fieldDecls {
		// 非位域字段：如果之前有位域字段，先结束位域并更新 currentOffset
		if fieldDecl.BitWidth == 0 && bitFieldUnitSize > 0 {
			currentOffset += bitFieldUnitSize
			bitFieldOffset = 0
			bitFieldBitsUsed = 0
			bitFieldUnitSize = 0
		}

		// 分析字段类型（不设置偏移）
		fieldDef, err := a.analyzeField(fieldDecl, 0)
		if err != nil {
			return nil, err
		}

		// 获取类型的自然对齐值
		typeAlign := a.getTypeAlignment(fieldDef)

		// 处理位域
		if fieldDecl.BitWidth > 0 {
			// 如果是第一个位域，或者当前存储单元不够，开始新的存储单元
			if bitFieldUnitSize == 0 || bitFieldBitsUsed + fieldDecl.BitWidth > bitFieldUnitSize * 8 {
				// 如果之前有位域存储单元，先更�� currentOffset
				if bitFieldUnitSize > 0 {
					currentOffset += bitFieldUnitSize
				}
				// 对齐位域存储单元
				currentOffset = a.alignUp(currentOffset, typeAlign)
				bitFieldOffset = currentOffset
				bitFieldBitsUsed = 0
				bitFieldUnitSize = fieldDef.Type.ByteSize
			}

			// 设置位域偏移量（共享同一个存储单元）
			fieldDef.Offset = bitFieldOffset
			fieldDef.BitOffset = bitFieldBitsUsed

			// 更新已使用的位数
			bitFieldBitsUsed += fieldDecl.BitWidth

			// 位域不更新 currentOffset（共享存储单元）
		} else {
			// 非位域字段：应用对齐
			currentOffset = a.alignUp(currentOffset, typeAlign)
			fieldDef.Offset = currentOffset
		}

		fields = append(fields, fieldDef)

		// 更新偏移量
		// 对于 union，所有字段都从 offset 0 开始，所以不更新 currentOffset
		// 对于 struct，字段按顺序排列，需要更新 currentOffset
		// 位域字段不更新 currentOffset（共享存储单元）
		if !isUnion && fieldDecl.BitWidth == 0 {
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

	// 处理嵌套结构体/联合（匿名或具名）
	if fieldDecl.Type.NestedDecl != nil {
		// 先解析嵌套声明
		nestedDef, err := a.analyzeStructDecl(fieldDecl.Type.NestedDecl)
		if err != nil {
			return model.FieldDef{}, err
		}

		// 设置字段类型
		category := "struct"
		if nestedDef.Kind == "union" {
			category = "union"
		}

		// 计算实际大小（考虑数组）
		byteSize := nestedDef.Size
		if fieldDecl.ArraySize > 0 {
			byteSize = nestedDef.Size * fieldDecl.ArraySize
		}

		fieldDef.Type = model.FieldType{
			Category:  category,
			Name:      nestedDef.Name,
			ByteSize:  byteSize,
			IsForward: false,
		}
		fieldDef.NestedRef = nestedDef.ID
		fieldDef.IsAnonymous = fieldDecl.Name == ""
		a.structs[nestedDef.ID] = nestedDef
	} else {
		// 解析类型（非嵌套）
		fieldType, err := a.resolveType(fieldDecl.Type)
		if err != nil {
			return model.FieldDef{}, err
		}

		// 计算实际大小（考虑数组）
		if fieldDecl.ArraySize > 0 {
			fieldType.ByteSize = fieldType.ByteSize * fieldDecl.ArraySize
		}

		// 处理指针（指针大小固定为 8 字节，64位系统）
		if fieldDecl.IsPointer {
			fieldType.ByteSize = 8 // 64位系统
		}

		fieldDef.Type = fieldType

		// 命名结构体/联合 - 设置 NestedRef
		if fieldType.Category == "struct" || fieldType.Category == "union" {
			if structDef, ok := a.structs[fieldType.Name]; ok {
				fieldDef.NestedRef = structDef.ID
			}
		}
	}

	return fieldDef, nil
}

// getTypeAlignment 获取类型的自然对齐值
func (a *SemanticAnalyzer) getTypeAlignment(fieldDef model.FieldDef) int {
	// 指针固定 8 字节对齐（64位系统）
	if fieldDef.IsPointer {
		return 8
	}

	// 数组：对齐值 = 元素类型的对齐值（而不是数组整体大小）
	if fieldDef.ArraySize > 0 {
		// 创建一个临时字段，去掉数组属性，获取元素类型的对齐值
		elementField := fieldDef
		elementField.ArraySize = 0
		elementField.Type.ByteSize = fieldDef.Type.ByteSize / fieldDef.ArraySize
		return a.getTypeAlignment(elementField)
	}

	// 基本类型：对齐值 = 大小（但不超过 8）
	if fieldDef.Type.Category == "primitive" {
		align := fieldDef.Type.ByteSize
		if align > 8 {
			align = 8
		}
		return align
	}

	// 自定义类型：对齐值 = 基础类型的大小
	if fieldDef.Type.Category == "custom" {
		customType, ok := a.customTypes[fieldDef.Type.Name]
		if ok {
			align := customType.ByteSize
			if align > 8 {
				align = 8
			}
			return align
		}
		return 4 // 默认 4 字节对齐
	}

	// 结构体/联合体：对齐值 = 最大成员的对齐值
	if fieldDef.Type.Category == "struct" || fieldDef.Type.Category == "union" {
		// 查找结构体定义
		structDef, ok := a.structs[fieldDef.NestedRef]
		if !ok {
			structDef, ok = a.structs[fieldDef.Type.Name]
		}
		if ok && len(structDef.Fields) > 0 {
			maxAlign := 1
			for _, f := range structDef.Fields {
				fAlign := a.getTypeAlignment(f)
				if fAlign > maxAlign {
					maxAlign = fAlign
				}
			}
			return maxAlign
		}
		return 4 // 默认 4 字节对齐
	}

	return 1 // 默认 1 字节对齐
}

// resolveType 解析类型
// visited: 已访问的类型集合，用于检测循环引用
func (a *SemanticAnalyzer) resolveType(typeSpec TypeSpec) (model.FieldType, error) {
	return a.resolveTypeWithVisited(typeSpec, make(map[string]bool))
}

// resolveTypeWithVisited 带循环检测的类型解析
func (a *SemanticAnalyzer) resolveTypeWithVisited(typeSpec TypeSpec, visited map[string]bool) (model.FieldType, error) {
	typeName := typeSpec.Name

	// 检查缓存（仅对非 typedef 递归调用使用缓存）
	if cached, ok := a.typeCache[typeName]; ok && len(visited) == 0 {
		return cached, nil
	}

	// 检测循环引用
	if visited[typeName] {
		return model.FieldType{}, fmt.Errorf("circular type reference detected: %s", typeName)
	}

	// 1. 检查基本类型
	if basicType, ok := basicTypes[typeName]; ok {
		return basicType, nil
	}

	// 2. 检查 typedef
	if targetName, ok := a.typedefs[typeName]; ok {
		// 标记当前类型为已访问
		visited[typeName] = true
		// 递归解析 typedef 目标类型
		result, err := a.resolveTypeWithVisited(TypeSpec{Name: targetName, Category: typeSpec.Category}, visited)
		if err != nil {
			return model.FieldType{}, err
		}
		// 缓存结果（仅对顶层调用）
		if len(visited) == 1 {
			a.typeCache[typeName] = result
		}
		return result, nil
	}

	// 3. 检查自定义类型
	if customType, ok := a.customTypes[typeName]; ok {
		result := model.FieldType{
			Category: "custom",
			Name:     customType.Name,
			ByteSize: customType.ByteSize,
		}
		// 缓存结果
		if len(visited) == 0 {
			a.typeCache[typeName] = result
		}
		return result, nil
	}

	// 4. 检查结构体（支持前向引用）
	if structDef, ok := a.structs[typeName]; ok {
		// 如果是前向声明，返回占位符类型
		if structDef.IsForwardDeclaration {
			result := model.FieldType{
				Category:  "struct",
				Name:      typeName,
				ByteSize:  0, // 大小未知
				IsForward: true,
			}
			return result, nil
		}

		// 根据结构体的 Kind 设置 Category
		category := "struct"
		if structDef.Kind == "union" {
			category = "union"
		}

		result := model.FieldType{
			Category:  category,
			Name:      typeName,
			ByteSize:  structDef.Size,
			IsForward: false,
		}
		// 缓存结果
		if len(visited) == 0 {
			a.typeCache[typeName] = result
		}
		return result, nil
	}

	return model.FieldType{}, fmt.Errorf("unknown type: %s", typeName)
}

// flattenAnonymousFields 扁平化匿名结构体/联合的字段
// 只有当字段名和类型名都为空时才扁平化（真正的匿名结构体/联合）
func (a *SemanticAnalyzer) flattenAnonymousFields(fields []model.FieldDef, parentPath string) []model.FieldDef {
	var result []model.FieldDef

	for _, field := range fields {
		// 检查是否为真正的匿名结构体/联合（字段名和类型名都为空）
		// 例如: struct { int x; int y; }; (直接嵌入，没有字段名)
		// 不包括: union { int a; int b; } u; (有字段名 u，不应扁平化)
		if field.Name == "" && (field.Type.Category == "struct" || field.Type.Category == "union") {
			// 获取嵌套结构体定义
			nestedDef, ok := a.structs[field.NestedRef]
			if !ok {
				continue
			}

			// 只有当类型名也为空时才扁平化（真正的匿名类型）
			if nestedDef.Name != "" {
				// 类型有名字（如 struct A { ... }），不应扁平化
				result = append(result, field)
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
		maxAlign := 1
		for _, field := range fields {
			if field.Type.ByteSize > maxSize {
				maxSize = field.Type.ByteSize
			}
			fAlign := a.getTypeAlignment(field)
			if fAlign > maxAlign {
				maxAlign = fAlign
			}
		}
		// 联合体大小需要对齐到最大对齐值
		return a.alignUp(maxSize, maxAlign)
	}

	// 结构体：基于字段偏移和大小计算
	// 位域字段共享存储单元，需要特殊处理
	maxEnd := 0
	maxAlign := 1
	bitFieldEnd := 0 // 当前位域存储单元的结束位置

	for i, field := range fields {
		// 计算最大对齐值
		fAlign := a.getTypeAlignment(field)
		if fAlign > maxAlign {
			maxAlign = fAlign
		}

		if field.BitWidth > 0 {
			// 位域字段：计算存储单元的结束位置
			end := field.Offset + field.Type.ByteSize
			if end > bitFieldEnd {
				bitFieldEnd = end
			}
			// 如果是最后一个字段或下一个字段不是位域，更新 maxEnd
			if i == len(fields)-1 || fields[i+1].BitWidth == 0 {
				if bitFieldEnd > maxEnd {
					maxEnd = bitFieldEnd
				}
				bitFieldEnd = 0
			}
		} else {
			// 非位域字段
			end := field.Offset + field.Type.ByteSize
			if end > maxEnd {
				maxEnd = end
			}
		}
	}

	// 结构体大小需要对齐到最大对齐值
	return a.alignUp(maxEnd, maxAlign)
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