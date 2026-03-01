package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourusername/go-blog/internal/apperror"
	"github.com/yourusername/go-blog/internal/dto"
	"github.com/yourusername/go-blog/internal/service"
)

type CommentHandler struct {
	commentService service.CommentService
}

func NewCommentHandler(commentService service.CommentService) *CommentHandler {
	return &CommentHandler{commentService: commentService}
}

func (h *CommentHandler) GetPostComments(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("postId"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid post ID"))
		return
	}

	threads, err := h.commentService.GetThreadedComments(c.Request.Context(), postID)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": threads})
}

func (h *CommentHandler) CreateComment(c *gin.Context) {
	authorID := c.MustGet("userID").(uuid.UUID)

	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperror.HandleError(c, err)
		return
	}

	resp, err := h.commentService.Create(c.Request.Context(), authorID, req)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *CommentHandler) UpdateComment(c *gin.Context) {
	commentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid comment ID"))
		return
	}

	authorID := c.MustGet("userID").(uuid.UUID)
	role := c.MustGet("userRole").(string)

	var req dto.UpdateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperror.HandleError(c, err)
		return
	}

	resp, err := h.commentService.Update(c.Request.Context(), commentID, authorID, role, req)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *CommentHandler) DeleteComment(c *gin.Context) {
	commentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid comment ID"))
		return
	}

	authorID := c.MustGet("userID").(uuid.UUID)
	role := c.MustGet("userRole").(string)

	if err := h.commentService.Delete(c.Request.Context(), commentID, authorID, role); err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "comment deleted"})
}

func (h *CommentHandler) HideComment(c *gin.Context) {
	commentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid comment ID"))
		return
	}

	if err := h.commentService.SetHidden(c.Request.Context(), commentID, true); err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "comment hidden"})
}

func (h *CommentHandler) UnhideComment(c *gin.Context) {
	commentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid comment ID"))
		return
	}

	if err := h.commentService.SetHidden(c.Request.Context(), commentID, false); err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "comment unhidden"})
}
