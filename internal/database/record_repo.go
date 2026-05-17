package database

import (
	"time"

	"github.com/yourusername/toolbox/internal/model"
)

// RecordRepo 解析记录仓库
type RecordRepo struct {
	db *Database
}

// NewRecordRepo 创建解析记录仓库
func NewRecordRepo(db *Database) *RecordRepo {
	return &RecordRepo{db: db}
}

// Save 保存解析记录
func (r *RecordRepo) Save(record *model.ParseRecord) error {
	var createdAt int64
	if record.CreatedAt != "" {
		createdAt = parseTime(record.CreatedAt).Unix()
	} else {
		createdAt = time.Now().Unix()
		record.CreatedAt = formatTime(time.Now())
	}

	_, err := r.db.GetConn().Exec(`
		INSERT INTO parse_records 
		(id, struct_id, struct_name, hex_input, stream_offset, byte_order, alignment, result, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, record.ID, record.StructID, record.StructName, record.HexInput,
		record.StreamOffset, record.ByteOrder, record.Alignment, record.Result, createdAt)

	return err
}

// Get 获取解析记录
func (r *RecordRepo) Get(id string) (*model.ParseRecord, error) {
	row := r.db.GetConn().QueryRow(`
		SELECT id, struct_id, struct_name, hex_input, stream_offset, byte_order, alignment, result, created_at
		FROM parse_records WHERE id = ?
	`, id)

	var record model.ParseRecord
	var createdAt int64

	err := row.Scan(&record.ID, &record.StructID, &record.StructName, &record.HexInput,
		&record.StreamOffset, &record.ByteOrder, &record.Alignment, &record.Result, &createdAt)
	if err != nil {
		return nil, err
	}

	record.CreatedAt = formatTime(time.Unix(createdAt, 0))

	return &record, nil
}

// List 获取解析记录列表
func (r *RecordRepo) List(limit, offset int) ([]model.ParseRecord, error) {
	rows, err := r.db.GetConn().Query(`
		SELECT id, struct_id, struct_name, hex_input, stream_offset, byte_order, alignment, result, created_at
		FROM parse_records ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []model.ParseRecord
	for rows.Next() {
		var record model.ParseRecord
		var createdAt int64

		err := rows.Scan(&record.ID, &record.StructID, &record.StructName, &record.HexInput,
			&record.StreamOffset, &record.ByteOrder, &record.Alignment, &record.Result, &createdAt)
		if err != nil {
			return nil, err
		}

		record.CreatedAt = formatTime(time.Unix(createdAt, 0))

		records = append(records, record)
	}

	return records, nil
}

// Delete 删除解析记录
func (r *RecordRepo) Delete(id string) error {
	_, err := r.db.GetConn().Exec("DELETE FROM parse_records WHERE id = ?", id)
	return err
}

// Count 获取解析记录总数
func (r *RecordRepo) Count() (int, error) {
	row := r.db.GetConn().QueryRow("SELECT COUNT(*) FROM parse_records")

	var count int
	err := row.Scan(&count)
	return count, err
}
