package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/go-blog/internal/model"
)

type CreatePostRequest struct {
	Title      string     `json:"title" binding:"required,min=1,max=500"`
	Content    string     `json:"content" binding:"required"`
	Excerpt    string     `json:"excerpt" binding:"omitempty,max=500"`
	CategoryID *uuid.UUID `json:"category_id" binding:"omitempty"`
}

type UpdatePostRequest struct {
	Title      string     `json:"title" binding:"omitempty,min=1,max=500"`
	Content    string     `json:"content" binding:"omitempty"`
	Excerpt    string     `json:"excerpt" binding:"omitempty,max=500"`
	CategoryID *uuid.UUID `json:"category_id" binding:"omitempty"`
}

type PostResponse struct {
	ID           uuid.UUID  `json:"id"`
	Title        string     `json:"title"`
	Slug         string     `json:"slug"`
	Content      string     `json:"content"`
	Excerpt      string     `json:"excerpt"`
	Status       string     `json:"status"`
	AuthorID     uuid.UUID  `json:"author_id"`
	AuthorName   string     `json:"author_name,omitempty"`
	CategoryID   *uuid.UUID `json:"category_id,omitempty"`
	CategoryName string     `json:"category_name,omitempty"`
	PublishedAt  *time.Time `json:"published_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type PostListResponse struct {
	ID           uuid.UUID  `json:"id"`
	Title        string     `json:"title"`
	Slug         string     `json:"slug"`
	Excerpt      string     `json:"excerpt"`
	Status       string     `json:"status"`
	AuthorID     uuid.UUID  `json:"author_id"`
	AuthorName   string     `json:"author_name,omitempty"`
	CategoryID   *uuid.UUID `json:"category_id,omitempty"`
	CategoryName string     `json:"category_name,omitempty"`
	PublishedAt  *time.Time `json:"published_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

func ToPostResponse(p *model.Post) PostResponse {
	return PostResponse{
		ID:           p.ID,
		Title:        p.Title,
		Slug:         p.Slug,
		Content:      p.Content,
		Excerpt:      p.Excerpt,
		Status:       p.Status,
		AuthorID:     p.AuthorID,
		AuthorName:   p.AuthorName,
		CategoryID:   p.CategoryID,
		CategoryName: p.CategoryName,
		PublishedAt:  p.PublishedAt,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
}

func ToPostListResponse(p *model.Post) PostListResponse {
	return PostListResponse{
		ID:           p.ID,
		Title:        p.Title,
		Slug:         p.Slug,
		Excerpt:      p.Excerpt,
		Status:       p.Status,
		AuthorID:     p.AuthorID,
		AuthorName:   p.AuthorName,
		CategoryID:   p.CategoryID,
		CategoryName: p.CategoryName,
		PublishedAt:  p.PublishedAt,
		CreatedAt:    p.CreatedAt,
	}
}
