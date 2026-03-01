package model

import (
	"time"

	"github.com/google/uuid"
)

type SEOMetadata struct {
	ID              uuid.UUID `json:"id"`
	PostID          uuid.UUID `json:"post_id"`
	MetaTitle       string    `json:"meta_title"`
	MetaDescription string    `json:"meta_description"`
	Keywords        []string  `json:"keywords"`
	OGTitle         string    `json:"og_title"`
	OGDescription   string    `json:"og_description"`
	GeneratedAt     time.Time `json:"generated_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
