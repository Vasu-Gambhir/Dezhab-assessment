package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourusername/go-blog/internal/apperror"
	"github.com/yourusername/go-blog/internal/dto"
	"github.com/yourusername/go-blog/internal/service"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetMe(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	resp, err := h.userService.GetByID(c.Request.Context(), userID)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *UserHandler) UpdateMe(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	var req dto.UpdateMeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperror.HandleError(c, err)
		return
	}

	resp, err := h.userService.UpdateProfile(c.Request.Context(), userID, req)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	pagination := dto.NewPaginationFromQuery(c)

	users, total, err := h.userService.ListUsers(c.Request.Context(), pagination.Offset(), pagination.PageSize)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.NewPaginatedResponse(users, pagination.Page, pagination.PageSize, total))
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid user ID"))
		return
	}

	resp, err := h.userService.GetByID(c.Request.Context(), id)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *UserHandler) UpdateUserRole(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid user ID"))
		return
	}

	var req dto.UpdateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperror.HandleError(c, err)
		return
	}

	resp, err := h.userService.UpdateRole(c.Request.Context(), id, req.Role)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *UserHandler) DeactivateUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid user ID"))
		return
	}

	resp, err := h.userService.SetActive(c.Request.Context(), id, false)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *UserHandler) ActivateUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperror.HandleError(c, apperror.NewBadRequest("invalid user ID"))
		return
	}

	resp, err := h.userService.SetActive(c.Request.Context(), id, true)
	if err != nil {
		apperror.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}
