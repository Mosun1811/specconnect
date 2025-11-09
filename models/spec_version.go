package models

import "gorm.io/gorm"

type SpecVersion struct {
	gorm.Model
	SpecType   string // "raw" or "pack"
	SpecID     uint
	Version    uint
	Data       string // JSON snapshot of the spec
	ChangedBy  uint
}
