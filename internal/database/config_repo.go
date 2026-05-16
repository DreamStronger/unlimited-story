package database

// ConfigRepo 配置仓库
type ConfigRepo struct {
	db *Database
}

// NewConfigRepo 创建配置仓库
func NewConfigRepo(db *Database) *ConfigRepo {
	return &ConfigRepo{db: db}
}

// Get 获取配置值
func (r *ConfigRepo) Get(key string) (string, error) {
	row := r.db.GetConn().QueryRow("SELECT value FROM config WHERE key = ?", key)

	var value string
	err := row.Scan(&value)
	return value, err
}

// Set 设置配置值
func (r *ConfigRepo) Set(key, value string) error {
	_, err := r.db.GetConn().Exec(`
		INSERT OR REPLACE INTO config (key, value) VALUES (?, ?)
	`, key, value)
	return err
}

// GetAll 获取所有配置
func (r *ConfigRepo) GetAll() (map[string]string, error) {
	rows, err := r.db.GetConn().Query("SELECT key, value FROM config")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	config := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		config[key] = value
	}

	return config, nil
}