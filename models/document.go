package models

import "gorm.io/gorm"

type Document struct {
	gorm.Model
	FileName   string
	FilePath   string
	SpecType   string // "raw" or "pack"
	SpecID     uint   // Foreign key (RawMaterialSpec or PackagingSpec)
	UploadedBy uint
}
