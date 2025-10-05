package models

import (
	"gorm.io/gorm"
	"time"
)

type Post struct {
	ID        uint           `gorm:"primary_key" json:"id"`
	Title     string         `json:"title"`
	Body      string         `json:"body"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// for search
	Score *float64 `json:"score,omitempty" gorm:"-"`
}

type PostDTO struct {
	Title *string `json:"title,omitempty"`
	Body  *string `json:"body,omitempty"`
}
