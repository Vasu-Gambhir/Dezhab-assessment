package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/go-blog/internal/model"
)

type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	FullName  string    `json:"full_name"`
	Bio       string    `json:"bio"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type UpdateMeRequest struct {
	FullName string `json:"full_name" binding:"omitempty,max=255"`
	Bio      string `json:"bio" binding:"omitempty,max=2000"`
}

type UpdateUserRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=admin author reader"`
}

func ToUserResponse(u *model.User) UserResponse {
	return UserResponse{
		ID:        u.ID,
		Email:     u.Email,
		Username:  u.Username,
		FullName:  u.FullName,
		Bio:       u.Bio,
		Role:      u.Role,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
	}
}
