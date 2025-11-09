package models

import "gorm.io/gorm"

type PackagingSpec struct {
	gorm.Model
	MaterialType    string
	Weight          string
	Recyclability   string
	FoodContactSafe bool
	ChainOfCustody  string
	Status          string
	CreatedBy       string
}
