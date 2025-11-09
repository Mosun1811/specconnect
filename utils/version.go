package utils

import (
	"encoding/json"
	"specconnect/config"
	"specconnect/models"
)

func SaveSpecVersion(spec interface{}, specType string, specID uint, userID uint) error {
	data, err := json.Marshal(spec)
	if err != nil {
		return err
	}

	version := models.SpecVersion{
		SpecType:  specType,
		SpecID:    specID,
		Data:      string(data),
		ChangedBy: userID,
	}

	return config.DB.Create(&version).Error
}
