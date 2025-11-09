package utils

import (
	"context"
	"specconnect/config"
	"specconnect/models"
)

// LogAuditAction creates a new audit log entry
func LogAuditAction(ctx context.Context, action string, model string, modelID uint) error {
	userID := ctx.Value("user_id").(uint)

	log := models.AuditLog{
		Action:  action,
		Model:   model,
		ModelID: modelID,
		UserID:  userID,
	}

	return config.DB.Create(&log).Error
}
