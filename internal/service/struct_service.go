package service

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/toolbox/internal/database"
	"github.com/yourusername/toolbox/internal/model"
	"github.com/yourusername/toolbox/internal/parser"
)

// StructService 结构体服务
type StructService struct {
	repo         *database.StructRepo
	customTypes  []model.CustomType
	typedefs     []model.Typedef
}

// NewStructService 创建结构体服务
func NewStructService(repo *database.StructRepo, customTypeRepo *database.CustomTypeRepo, typedefRepo *database.TypedefRepo) *StructService {
	customTypes, _ := customTypeRepo.List()
	typedefs, _ := typedefRepo.List()

	return &StructService{
		repo:        repo,
		customTypes: customTypes,
		typedefs:    typedefs,
	}
}

// ParseDeclarations 解析所有声明（结构体、联合体、typedef）
func (s *StructService) ParseDeclarations(code string, alignment int) (*ParseDeclarationsResult, error) {
	// 1. 词法分析
	lexer := parser.NewLexer(code)
	tokens := lexer.Tokenize()

	// 2. 语法分析
	p := parser.NewParser(tokens)
	decls, err := p.ParseAll()
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	// 3. 语义分析
	analyzer := parser.NewSemanticAnalyzer(s.customTypes, s.typedefs)
	analyzer.SetAlignment(alignment)
	structDefs, typedefDefs, err := analyzer.Analyze(decls)
	if err != nil {
		return nil, fmt.Errorf("semantic error: %w", err)
	}

	// 4. 为每个结构体设置源代码
	for i := range structDefs {
		structDefs[i].Source = code
	}

	return &ParseDeclarationsResult{
		Structs:  structDefs,
		Typedefs: typedefDefs,
	}, nil
}

// Save 保存结构体定义
func (s *StructService) Save(structDef *model.StructDef) error {
	if structDef.ID == "" {
		structDef.ID = uuid.New().String()
	}
	structDef.UpdatedAt = formatTime(time.Now())
	return s.repo.Save(structDef)
}

// Get 获取结构体定义
func (s *StructService) Get(id string) (*model.StructDef, error) {
	return s.repo.Get(id)
}

// List 获取所有结构体定义
func (s *StructService) List() ([]model.StructDef, error) {
	return s.repo.List()
}

// Delete 删除结构体定义
func (s *StructService) Delete(id string) error {
	return s.repo.Delete(id)
}

// GetByName 根据名称获取结构体定义
func (s *StructService) GetByName(name string) (*model.StructDef, error) {
	return s.repo.GetByName(name)
}

// RefreshCustomTypes 刷新自定义类型缓存
func (s *StructService) RefreshCustomTypes(customTypeRepo *database.CustomTypeRepo) error {
	customTypes, err := customTypeRepo.List()
	if err != nil {
		return err
	}
	s.customTypes = customTypes
	return nil
}

// RefreshTypedefs 刷新 typedef 缓存
func (s *StructService) RefreshTypedefs(typedefRepo *database.TypedefRepo) error {
	typedefs, err := typedefRepo.List()
	if err != nil {
		return err
	}
	s.typedefs = typedefs
	return nil
}

// ParseDeclarationsResult 解析声明结果
type ParseDeclarationsResult struct {
	Structs  []model.StructDef
	Typedefs []model.Typedef
}