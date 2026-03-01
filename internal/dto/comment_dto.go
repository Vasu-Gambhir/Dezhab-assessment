package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/go-blog/internal/model"
)

type CreateCommentRequest struct {
	PostID   uuid.UUID  `json:"post_id" binding:"required"`
	ParentID *uuid.UUID `json:"parent_id" binding:"omitempty"`
	Content  string     `json:"content" binding:"required,min=1,max=5000"`
}

type UpdateCommentRequest struct {
	Content string `json:"content" binding:"required,min=1,max=5000"`
}

type CommentResponse struct {
	ID             uuid.UUID  `json:"id"`
	PostID         uuid.UUID  `json:"post_id"`
	AuthorID       uuid.UUID  `json:"author_id"`
	AuthorName     string     `json:"author_name"`
	AuthorUsername string     `json:"author_username"`
	ParentID       *uuid.UUID `json:"parent_id,omitempty"`
	Content        string     `json:"content"`
	IsEdited       bool       `json:"is_edited"`
	IsHidden       bool       `json:"is_hidden"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CommentThread struct {
	CommentResponse
	Replies []CommentResponse `json:"replies"`
}

func ToCommentResponse(c *model.Comment) CommentResponse {
	return CommentResponse{
		ID:             c.ID,
		PostID:         c.PostID,
		AuthorID:       c.AuthorID,
		AuthorName:     c.AuthorName,
		AuthorUsername: c.AuthorUsername,
		ParentID:       c.ParentID,
		Content:        c.Content,
		IsEdited:       c.IsEdited,
		IsHidden:       c.IsHidden,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}
}
