package database

import (
	"time"

	"github.com/yourusername/toolbox/internal/model"
)

// TypedefRepo typedef 仓库
type TypedefRepo struct {
	db *Database
}

// NewTypedefRepo 创建 typedef 仓库
func NewTypedefRepo(db *Database) *TypedefRepo {
	return &TypedefRepo{db: db}
}

// Save 保存 typedef
func (r *TypedefRepo) Save(t *model.Typedef) error {
	var createdAt int64
	if t.CreatedAt != "" {
		createdAt = parseTime(t.CreatedAt).Unix()
	} else {
		createdAt = time.Now().Unix()
		t.CreatedAt = formatTime(time.Now())
	}

	_, err := r.db.GetConn().Exec(`
		INSERT OR REPLACE INTO typedefs (id, name, target_type, created_at)
		VALUES (?, ?, ?, ?)
	`, t.ID, t.Name, t.TargetName, createdAt)

	return err
}

// Get 获取 typedef
func (r *TypedefRepo) Get(id string) (*model.Typedef, error) {
	row := r.db.GetConn().QueryRow(`
		SELECT id, name, target_type, created_at
		FROM typedefs WHERE id = ?
	`, id)

	var t model.Typedef
	var createdAt int64

	err := row.Scan(&t.ID, &t.Name, &t.TargetName, &createdAt)
	if err != nil {
		return nil, err
	}

	t.CreatedAt = formatTime(time.Unix(createdAt, 0))

	return &t, nil
}

// List 获取所有 typedef
func (r *TypedefRepo) List() ([]model.Typedef, error) {
	rows, err := r.db.GetConn().Query(`
		SELECT id, name, target_type, created_at
		FROM typedefs ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var typedefs []model.Typedef
	for rows.Next() {
		var t model.Typedef
		var createdAt int64

		err := rows.Scan(&t.ID, &t.Name, &t.TargetName, &createdAt)
		if err != nil {
			return nil, err
		}

		t.CreatedAt = formatTime(time.Unix(createdAt, 0))

		typedefs = append(typedefs, t)
	}

	return typedefs, nil
}

// Delete 删除 typedef
func (r *TypedefRepo) Delete(id string) error {
	_, err := r.db.GetConn().Exec("DELETE FROM typedefs WHERE id = ?", id)
	return err
}

// GetByName 根据名称获取 typedef
func (r *TypedefRepo) GetByName(name string) (*model.Typedef, error) {
	row := r.db.GetConn().QueryRow(`
		SELECT id, name, target_type, created_at
		FROM typedefs WHERE name = ?
	`, name)

	var t model.Typedef
	var createdAt int64

	err := row.Scan(&t.ID, &t.Name, &t.TargetName, &createdAt)
	if err != nil {
		return nil, err
	}

	t.CreatedAt = formatTime(time.Unix(createdAt, 0))

	return &t, nil
}
