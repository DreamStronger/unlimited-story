package model

import "time"

// StructDef 结构体/联合定义
type StructDef struct {
	ID                   string     `json:"id"`
	Name                 string     `json:"name"`
	Kind                 string     `json:"kind"` // "struct" | "union" | "anonymous_struct" | "anonymous_union"
	Fields               []FieldDef `json:"fields"`
	Size                 int        `json:"size"`
	Alignment            int        `json:"alignment"`
	Source               string     `json:"source"`
	IsForwardDeclaration bool       `json:"isForwardDeclaration"`
	CreatedAt            time.Time  `json:"createdAt"`
	UpdatedAt            time.Time  `json:"updatedAt"`
}
