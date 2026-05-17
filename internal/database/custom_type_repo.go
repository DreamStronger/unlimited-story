package database

import (
	"time"

	"github.com/yourusername/toolbox/internal/model"
)

// CustomTypeRepo 自定义类型仓库
type CustomTypeRepo struct {
	db *Database
}

// NewCustomTypeRepo 创建自定义类型仓库
func NewCustomTypeRepo(db *Database) *CustomTypeRepo {
	return &CustomTypeRepo{db: db}
}

// Save 保存自定义类型
func (r *CustomTypeRepo) Save(c *model.CustomType) error {
	var signed int
	if c.Signed {
		signed = 1
	}

	var createdAt int64
	if c.CreatedAt != "" {
		createdAt = parseTime(c.CreatedAt).Unix()
	} else {
		createdAt = time.Now().Unix()
		c.CreatedAt = formatTime(time.Now())
	}

	_, err := r.db.GetConn().Exec(`
		INSERT OR REPLACE INTO custom_types (id, name, byte_size, category, signed, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, c.ID, c.Name, c.ByteSize, c.Category, signed, createdAt)

	return err
}

// Get 获取自定义类型
func (r *CustomTypeRepo) Get(id string) (*model.CustomType, error) {
	row := r.db.GetConn().QueryRow(`
		SELECT id, name, byte_size, category, signed, created_at
		FROM custom_types WHERE id = ?
	`, id)

	var c model.CustomType
	var createdAt int64
	var signed int

	err := row.Scan(&c.ID, &c.Name, &c.ByteSize, &c.Category, &signed, &createdAt)
	if err != nil {
		return nil, err
	}

	c.Signed = signed != 0
	c.CreatedAt = formatTime(time.Unix(createdAt, 0))

	return &c, nil
}

// List 获取所有自定义类型
func (r *CustomTypeRepo) List() ([]model.CustomType, error) {
	rows, err := r.db.GetConn().Query(`
		SELECT id, name, byte_size, category, signed, created_at
		FROM custom_types ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var types []model.CustomType
	for rows.Next() {
		var c model.CustomType
		var createdAt int64
		var signed int

		err := rows.Scan(&c.ID, &c.Name, &c.ByteSize, &c.Category, &signed, &createdAt)
		if err != nil {
			return nil, err
		}

		c.Signed = signed != 0
		c.CreatedAt = formatTime(time.Unix(createdAt, 0))

		types = append(types, c)
	}

	return types, nil
}

// Delete 删除自定义类型
func (r *CustomTypeRepo) Delete(id string) error {
	_, err := r.db.GetConn().Exec("DELETE FROM custom_types WHERE id = ?", id)
	return err
}

// GetByName 根据名称获取自定义类型
func (r *CustomTypeRepo) GetByName(name string) (*model.CustomType, error) {
	row := r.db.GetConn().QueryRow(`
		SELECT id, name, byte_size, category, signed, created_at
		FROM custom_types WHERE name = ?
	`, name)

	var c model.CustomType
	var createdAt int64
	var signed int

	err := row.Scan(&c.ID, &c.Name, &c.ByteSize, &c.Category, &signed, &createdAt)
	if err != nil {
		return nil, err
	}

	c.Signed = signed != 0
	c.CreatedAt = formatTime(time.Unix(createdAt, 0))

	return &c, nil
}
