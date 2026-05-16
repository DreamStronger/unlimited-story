package model

import "time"

// CustomType 自定义类型
type CustomType struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`      // 类型名
	ByteSize  int       `json:"byteSize"`  // 字节大小
	Category  string    `json:"category"`  // "integer" | "float" | "binary"
	Signed    bool      `json:"signed"`    // 是否为有符号类型（仅 integer 类别）
	CreatedAt time.Time `json:"createdAt"`
}