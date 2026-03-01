package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourusername/go-blog/internal/apperror"
	"github.com/yourusername/go-blog/internal/dto"
	"github.com/yourusername/go-blog/internal/service"
)

type SEOHandler struct {
	seoService service.SEOService
}

func NewSEOHandler(seoService service.SEOService) *SEOHandler {
	return &SEOHandler{seoService: seoService}
}

func (h *SEOHandler) GetSEO(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("postId"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid post ID"))
		return
	}

	resp, err := h.seoService.GetByPostID(c.Request.Context(), postID)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *SEOHandler) GenerateSEO(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("postId"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid post ID"))
		return
	}

	resp, err := h.seoService.Generate(c.Request.Context(), postID)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *SEOHandler) UpdateSEO(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("postId"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid post ID"))
		return
	}

	var req dto.UpdateSEORequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperror.HandleError(c, err)
		return
	}

	resp, err := h.seoService.Update(c.Request.Context(), postID, req)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}
