package database

import (
	"encoding/json"
	"time"

	"github.com/yourusername/toolbox/internal/model"
)

// StructRepo 结构体定义仓库
type StructRepo struct {
	db *Database
}

// NewStructRepo 创建结构体仓库
func NewStructRepo(db *Database) *StructRepo {
	return &StructRepo{db: db}
}

// parseTime 解析时间字符串
func parseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

// formatTime 格式化时间为字符串
func formatTime(t time.Time) string {
	return t.Format(time.RFC3339)
}

// Save 保存结构体定义
func (r *StructRepo) Save(s *model.StructDef) error {
	fieldsJSON, err := json.Marshal(s.Fields)
	if err != nil {
		return err
	}

	var createdAt, updatedAt int64
	if s.CreatedAt != "" {
		createdAt = parseTime(s.CreatedAt).Unix()
	} else {
		createdAt = time.Now().Unix()
		s.CreatedAt = formatTime(time.Now())
	}
	if s.UpdatedAt != "" {
		updatedAt = parseTime(s.UpdatedAt).Unix()
	} else {
		updatedAt = time.Now().Unix()
		s.UpdatedAt = formatTime(time.Now())
	}

	_, err = r.db.GetConn().Exec(`
		INSERT OR REPLACE INTO struct_defs 
		(id, name, kind, size, alignment, source, fields, is_forward, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, s.ID, s.Name, s.Kind, s.Size, s.Alignment, s.Source, fieldsJSON,
		s.IsForwardDeclaration, createdAt, updatedAt)

	return err
}

// Get 获取结构体定义
func (r *StructRepo) Get(id string) (*model.StructDef, error) {
	row := r.db.GetConn().QueryRow(`
		SELECT id, name, kind, size, alignment, source, fields, is_forward, created_at, updated_at
		FROM struct_defs WHERE id = ?
	`, id)

	var s model.StructDef
	var fieldsJSON string
	var createdAt, updatedAt int64
	var isForward int

	err := row.Scan(&s.ID, &s.Name, &s.Kind, &s.Size, &s.Alignment,
		&s.Source, &fieldsJSON, &isForward, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(fieldsJSON), &s.Fields)
	s.IsForwardDeclaration = isForward != 0
	s.CreatedAt = formatTime(time.Unix(createdAt, 0))
	s.UpdatedAt = formatTime(time.Unix(updatedAt, 0))

	return &s, nil
}

// List 获取所有结构体定义
func (r *StructRepo) List() ([]model.StructDef, error) {
	rows, err := r.db.GetConn().Query(`
		SELECT id, name, kind, size, alignment, source, fields, is_forward, created_at, updated_at
		FROM struct_defs ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var structs []model.StructDef
	for rows.Next() {
		var s model.StructDef
		var fieldsJSON string
		var createdAt, updatedAt int64
		var isForward int

		err := rows.Scan(&s.ID, &s.Name, &s.Kind, &s.Size, &s.Alignment,
			&s.Source, &fieldsJSON, &isForward, &createdAt, &updatedAt)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(fieldsJSON), &s.Fields)
		s.IsForwardDeclaration = isForward != 0
		s.CreatedAt = formatTime(time.Unix(createdAt, 0))
		s.UpdatedAt = formatTime(time.Unix(updatedAt, 0))

		structs = append(structs, s)
	}

	return structs, nil
}

// Delete 删除结构体定义
func (r *StructRepo) Delete(id string) error {
	_, err := r.db.GetConn().Exec("DELETE FROM struct_defs WHERE id = ?", id)
	return err
}

// GetByName 根据名称获取结构体定义
func (r *StructRepo) GetByName(name string) (*model.StructDef, error) {
	row := r.db.GetConn().QueryRow(`
		SELECT id, name, kind, size, alignment, source, fields, is_forward, created_at, updated_at
		FROM struct_defs WHERE name = ?
	`, name)

	var s model.StructDef
	var fieldsJSON string
	var createdAt, updatedAt int64
	var isForward int

	err := row.Scan(&s.ID, &s.Name, &s.Kind, &s.Size, &s.Alignment,
		&s.Source, &fieldsJSON, &isForward, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(fieldsJSON), &s.Fields)
	s.IsForwardDeclaration = isForward != 0
	s.CreatedAt = formatTime(time.Unix(createdAt, 0))
	s.UpdatedAt = formatTime(time.Unix(updatedAt, 0))

	return &s, nil
}
