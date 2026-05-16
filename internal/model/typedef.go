package model

import "time"

// Typedef typedef 定义
type Typedef struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`       // typedef 名称
	TargetName string    `json:"targetName"` // 目标类型名称
	CreatedAt  time.Time `json:"createdAt"`
}