package service

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/toolbox/internal/database"
	"github.com/yourusername/toolbox/internal/model"
)

// RecordService 解析记录服务
type RecordService struct {
	repo *database.RecordRepo
}

// NewRecordService 创建解析记录服务
func NewRecordService(repo *database.RecordRepo) *RecordService {
	return &RecordService{repo: repo}
}

// Save 保存解析记录
func (s *RecordService) Save(result model.ParseResult, structID, structName, hexInput string, streamOffset int, byteOrder string, alignment int) error {
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return err
	}

	record := &model.ParseRecord{
		ID:           uuid.New().String(),
		StructID:     structID,
		StructName:   structName,
		HexInput:     hexInput,
		StreamOffset: streamOffset,
		ByteOrder:    byteOrder,
		Alignment:    alignment,
		Result:       string(resultJSON),
		CreatedAt:    formatTime(time.Now()),
	}

	return s.repo.Save(record)
}

// Get 获取解析记录
func (s *RecordService) Get(id string) (*model.ParseRecord, error) {
	record, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}

	return record, nil
}

// List 获取解析记录列表
func (s *RecordService) List(limit, offset int) ([]model.ParseRecord, error) {
	return s.repo.List(limit, offset)
}

// Delete 删除解析记录
func (s *RecordService) Delete(id string) error {
	return s.repo.Delete(id)
}

// Count 获取解析记录总数
func (s *RecordService) Count() (int, error) {
	return s.repo.Count()
}