package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourusername/go-blog/internal/apperror"
	"github.com/yourusername/go-blog/internal/dto"
	"github.com/yourusername/go-blog/internal/service"
)

type PostHandler struct {
	postService service.PostService
	seoService  service.SEOService
}

func NewPostHandler(postService service.PostService, seoService service.SEOService) *PostHandler {
	return &PostHandler{postService: postService, seoService: seoService}
}

func (h *PostHandler) CreatePost(c *gin.Context) {
	authorID := c.MustGet("userID").(uuid.UUID)

	var req dto.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperror.HandleError(c, err)
		return
	}

	resp, err := h.postService.Create(c.Request.Context(), authorID, req)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *PostHandler) GetPost(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid post ID"))
		return
	}

	resp, err := h.postService.GetByID(c.Request.Context(), id)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *PostHandler) GetPostBySlug(c *gin.Context) {
	slug := c.Param("slug")

	resp, err := h.postService.GetBySlug(c.Request.Context(), slug)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *PostHandler) UpdatePost(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid post ID"))
		return
	}

	authorID := c.MustGet("userID").(uuid.UUID)
	role := c.MustGet("userRole").(string)

	var req dto.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperror.HandleError(c, err)
		return
	}

	resp, err := h.postService.Update(c.Request.Context(), id, authorID, role, req)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *PostHandler) DeletePost(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid post ID"))
		return
	}

	authorID := c.MustGet("userID").(uuid.UUID)
	role := c.MustGet("userRole").(string)

	if err := h.postService.Delete(c.Request.Context(), id, authorID, role); err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "post deleted"})
}

func (h *PostHandler) PublishPost(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid post ID"))
		return
	}

	authorID := c.MustGet("userID").(uuid.UUID)
	role := c.MustGet("userRole").(string)

	resp, err := h.postService.Publish(c.Request.Context(), id, authorID, role)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	// Fire-and-forget SEO generation on publish
	h.seoService.GenerateAsync(id)

	c.JSON(http.StatusOK, resp)
}

func (h *PostHandler) ArchivePost(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid post ID"))
		return
	}

	authorID := c.MustGet("userID").(uuid.UUID)
	role := c.MustGet("userRole").(string)

	resp, err := h.postService.Archive(c.Request.Context(), id, authorID, role)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *PostHandler) ListPublishedPosts(c *gin.Context) {
	pagination := dto.NewPaginationFromQuery(c)

	var categoryID *uuid.UUID
	if catIDStr := c.Query("category_id"); catIDStr != "" {
		if id, err := uuid.Parse(catIDStr); err == nil {
			categoryID = &id
		}
	}

	resp, err := h.postService.ListPublished(c.Request.Context(), pagination, categoryID)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *PostHandler) ListMyPosts(c *gin.Context) {
	authorID := c.MustGet("userID").(uuid.UUID)
	pagination := dto.NewPaginationFromQuery(c)

	resp, err := h.postService.ListMyPosts(c.Request.Context(), authorID, pagination)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}
