package schema

import (
	"time"

	"gorm.io/gorm"
)

type Url struct {
	gorm.Model 
	Url string `gorm:"unique;index;not null"`
	ShortUrl string `gorm:"unique;index;not null"`
	ShortId string `gorm:"unique;uniqueIndex;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
	ExpiresAt time.Time `gorm:"index; not null"`
}