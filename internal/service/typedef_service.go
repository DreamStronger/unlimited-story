package service

import (
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/toolbox/internal/database"
	"github.com/yourusername/toolbox/internal/model"
)

// TypedefService typedef 服务
type TypedefService struct {
	repo *database.TypedefRepo
}

// NewTypedefService 创建 typedef 服务
func NewTypedefService(repo *database.TypedefRepo) *TypedefService {
	return &TypedefService{repo: repo}
}

// Save 保存 typedef
func (s *TypedefService) Save(typedef *model.Typedef) error {
	if typedef.ID == "" {
		typedef.ID = uuid.New().String()
	}
	typedef.CreatedAt = formatTime(time.Now())
	return s.repo.Save(typedef)
}

// Get 获取 typedef
func (s *TypedefService) Get(id string) (*model.Typedef, error) {
	return s.repo.Get(id)
}

// List 获取所有 typedef
func (s *TypedefService) List() ([]model.Typedef, error) {
	return s.repo.List()
}

// Delete 删除 typedef
func (s *TypedefService) Delete(id string) error {
	return s.repo.Delete(id)
}

// GetByName 根据名称获取 typedef
func (s *TypedefService) GetByName(name string) (*model.Typedef, error) {
	return s.repo.GetByName(name)
}