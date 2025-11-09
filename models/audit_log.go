package models

import "gorm.io/gorm"

type AuditLog struct {
	gorm.Model
	Action  string
	Model   string
	ModelID uint
	UserID  uint
}

