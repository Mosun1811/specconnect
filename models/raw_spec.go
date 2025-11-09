package models

import "gorm.io/gorm"


type RawMaterialSpec struct {
	gorm.Model
	Title         string
	SupplierName  string
	ProductCode   string
	Ingredients   string
	Allergens     string
	NutritionInfo string
	CountryOrigin string
	Status        string // "pending", "approved", "rejection"
	CreatedBy     uint
}
