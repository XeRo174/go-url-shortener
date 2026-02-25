package types

import (
	"gorm.io/gorm"
)

type Application struct {
	Database    *gorm.DB
	Environment Environment
}

type Environment struct {
	ServerAddress string `env:"SERVER_ADDRESS"`
	CodeLength    int    `env:"CODE_LENGTH"`
	DatabaseFile  string `env:"DATABASE_FILE"`
	LogFile       string `env:"LOG_FILE"`
}

type ShortUrlModel struct {
	gorm.Model
	Original  string `gorm:"not null"`
	ShortCode string `gorm:"unique;not null"`
	Clicks    int    `gorm:"default:0"`
}

type ShortUrlRequest struct {
	Original string `json:"original" gorm:"not null"`
}

type ShortUrlResponse struct {
	Original  string `json:"original"`
	ShortCode string `json:"short_code"`
	Clicks    int    `json:"clicks"`
}

type ResponseError struct {
	Message string `json:"message"`
}
