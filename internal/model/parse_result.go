package model

import "time"

// ParseRecord 解析记录
type ParseRecord struct {
	ID           string    `json:"id"`
	StructID     string    `json:"structId"`     // 使用的结构体ID
	StructName   string    `json:"structName"`
	HexInput     string    `json:"hexInput"`     // 原始16进制输入
	StreamOffset int       `json:"streamOffset"` // 码流偏移量
	ByteOrder    string    `json:"byteOrder"`    // "big" | "little"
	Alignment    int       `json:"alignment"`    // 使用的对齐字节数
	Result       string    `json:"result"`       // JSON序列化的解析结果
	CreatedAt    time.Time `json:"createdAt"`
}

// ParseResult 解析结果
type ParseResult struct {
	StructName string        `json:"structName"` // 使用的结构体名
	TotalBytes int           `json:"totalBytes"` // 总字节数
	Warnings   []string      `json:"warnings"`   // 警告信息（如码流不足）
	Fields     []FieldResult `json:"fields"`     // 字段解析结果
}

// FieldResult 字段解析结果
type FieldResult struct {
	Name        string         `json:"name"`        // 字段名
	Type        string         `json:"type"`        // 类型描述
	Offset      int            `json:"offset"`      // 偏移量
	ByteSize    int            `json:"byteSize"`    // 字节大小
	RawHex      string         `json:"rawHex"`      // 原始16进制值
	Value       interface{}    `json:"value"`       // 解析后的值
	BitOffset   int            `json:"bitOffset"`   // 位偏移（位域）
	BitWidth    int            `json:"bitWidth"`    // 位宽（位域）
	IsPointer   bool           `json:"isPointer"`   // 是否指针
	Children    []FieldResult  `json:"children"`    // 嵌套结构体/联合的子字段
	Warning     string         `json:"warning"`     // 警告信息
	PromotedFrom string        `json:"promotedFrom"` // 提升来源
}