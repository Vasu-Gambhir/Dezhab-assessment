package dto

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SearchRequest struct {
	Query      string     `json:"q"`
	CategoryID *uuid.UUID `json:"category_id"`
	AuthorID   *uuid.UUID `json:"author_id"`
	DateFrom   string     `json:"date_from"`
	DateTo     string     `json:"date_to"`
	PaginationRequest
}

func NewSearchRequestFromQuery(c *gin.Context) SearchRequest {
	pagination := NewPaginationFromQuery(c)

	req := SearchRequest{
		Query:             c.Query("q"),
		DateFrom:          c.Query("date_from"),
		DateTo:            c.Query("date_to"),
		PaginationRequest: pagination,
	}

	if catID := c.Query("category_id"); catID != "" {
		if id, err := uuid.Parse(catID); err == nil {
			req.CategoryID = &id
		}
	}
	if authID := c.Query("author_id"); authID != "" {
		if id, err := uuid.Parse(authID); err == nil {
			req.AuthorID = &id
		}
	}

	return req
}
