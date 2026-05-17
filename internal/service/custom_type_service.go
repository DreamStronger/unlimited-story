package service

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/toolbox/internal/database"
	"github.com/yourusername/toolbox/internal/model"
)

// formatTime 格式化时间为字符串
func formatTime(t time.Time) string {
	return t.Format(time.RFC3339)
}

// CustomTypeService 自定义类型服务
type CustomTypeService struct {
	repo *database.CustomTypeRepo
}

// NewCustomTypeService 创建自定义类型服务
func NewCustomTypeService(repo *database.CustomTypeRepo) *CustomTypeService {
	return &CustomTypeService{repo: repo}
}

// Add 添加自定义类型
func (s *CustomTypeService) Add(name string, byteSize int, category string, signed bool) (*model.CustomType, error) {
	// 验证参数
	if name == "" {
		return nil, fmt.Errorf("type name cannot be empty")
	}
	if byteSize <= 0 || byteSize > 16 {
		return nil, fmt.Errorf("byte size must be between 1 and 16")
	}
	if category != "integer" && category != "float" && category != "binary" {
		return nil, fmt.Errorf("invalid category: %s", category)
	}

	// 检查是否已存在
	existing, _ := s.repo.GetByName(name)
	if existing != nil {
		return nil, fmt.Errorf("type '%s' already exists", name)
	}

	customType := &model.CustomType{
		ID:        uuid.New().String(),
		Name:      name,
		ByteSize:  byteSize,
		Category:  category,
		Signed:    signed,
		CreatedAt: formatTime(time.Now()),
	}

	if err := s.repo.Save(customType); err != nil {
		return nil, err
	}

	return customType, nil
}

// Get 获取自定义类型
func (s *CustomTypeService) Get(id string) (*model.CustomType, error) {
	return s.repo.Get(id)
}

// List 获取所有自定义类型
func (s *CustomTypeService) List() ([]model.CustomType, error) {
	return s.repo.List()
}

// Update 更新自定义类型
func (s *CustomTypeService) Update(id, name string, byteSize int, category string, signed bool) error {
	customType, err := s.repo.Get(id)
	if err != nil {
		return err
	}

	customType.Name = name
	customType.ByteSize = byteSize
	customType.Category = category
	customType.Signed = signed

	return s.repo.Save(customType)
}

// Delete 删除自定义类型
func (s *CustomTypeService) Delete(id string) error {
	return s.repo.Delete(id)
}

// Import 批量导入自定义类型
func (s *CustomTypeService) Import(types []model.CustomType) error {
	for _, t := range types {
		t.ID = uuid.New().String()
		t.CreatedAt = formatTime(time.Now())
		if err := s.repo.Save(&t); err != nil {
			return err
		}
	}
	return nil
}

// Export 导出自定义类型
func (s *CustomTypeService) Export() ([]model.CustomType, error) {
	return s.repo.List()
}