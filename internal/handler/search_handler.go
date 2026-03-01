package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/go-blog/internal/apperror"
	"github.com/yourusername/go-blog/internal/dto"
	"github.com/yourusername/go-blog/internal/service"
)

type SearchHandler struct {
	searchService service.SearchService
}

func NewSearchHandler(searchService service.SearchService) *SearchHandler {
	return &SearchHandler{searchService: searchService}
}

func (h *SearchHandler) Search(c *gin.Context) {
	req := dto.NewSearchRequestFromQuery(c)

	resp, err := h.searchService.Search(c.Request.Context(), req)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}
