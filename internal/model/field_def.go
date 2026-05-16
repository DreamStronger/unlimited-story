package model

// FieldDef 字段定义
type FieldDef struct {
	Name         string    `json:"name"`         // 字段名
	Type         FieldType `json:"type"`         // 字段类型
	Offset       int       `json:"offset"`       // 偏移量（字节）
	BitOffset    int       `json:"bitOffset"`    // 位偏移（位域用）
	BitWidth     int       `json:"bitWidth"`     // 位宽（位域用，0表示非位域）
	ArraySize    int       `json:"arraySize"`    // 数组长度，0表示非数组
	IsPointer    bool      `json:"isPointer"`    // 是否指针
	NestedRef    string    `json:"nestedRef"`    // 引用的嵌套结构体ID（嵌套时使用）
	IsAnonymous  bool      `json:"isAnonymous"`  // 是否匿名结构体/联合
	PromotedFrom string    `json:"promotedFrom"` // 提升来源（父结构体路径）
}

// FieldType 字段类型
type FieldType struct {
	Category string `json:"category"` // "primitive" | "custom" | "struct" | "union"
	Name     string `json:"name"`     // 类型名，如 "uint32", "MyStruct"
	ByteSize int    `json:"byteSize"` // 字节大小
	IsForward bool  `json:"isForward"` // 是否为前向引用
}