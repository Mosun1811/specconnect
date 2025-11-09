package models

import "gorm.io/gorm"

type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

var input LoginRequest