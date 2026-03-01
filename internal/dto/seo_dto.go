package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/go-blog/internal/model"
)

type UpdateSEORequest struct {
	MetaTitle       string   `json:"meta_title" binding:"omitempty,max=200"`
	MetaDescription string   `json:"meta_description" binding:"omitempty,max=500"`
	Keywords        []string `json:"keywords" binding:"omitempty"`
	OGTitle         string   `json:"og_title" binding:"omitempty,max=200"`
	OGDescription   string   `json:"og_description" binding:"omitempty,max=500"`
}

type SEOResponse struct {
	ID              uuid.UUID `json:"id"`
	PostID          uuid.UUID `json:"post_id"`
	MetaTitle       string    `json:"meta_title"`
	MetaDescription string    `json:"meta_description"`
	Keywords        []string  `json:"keywords"`
	OGTitle         string    `json:"og_title"`
	OGDescription   string    `json:"og_description"`
	GeneratedAt     time.Time `json:"generated_at"`
}

func ToSEOResponse(s *model.SEOMetadata) SEOResponse {
	return SEOResponse{
		ID:              s.ID,
		PostID:          s.PostID,
		MetaTitle:       s.MetaTitle,
		MetaDescription: s.MetaDescription,
		Keywords:        s.Keywords,
		OGTitle:         s.OGTitle,
		OGDescription:   s.OGDescription,
		GeneratedAt:     s.GeneratedAt,
	}
}
