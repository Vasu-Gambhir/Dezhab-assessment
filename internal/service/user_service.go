package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/yourusername/go-blog/internal/apperror"
	"github.com/yourusername/go-blog/internal/dto"
	"github.com/yourusername/go-blog/internal/repository"
)

type UserService interface {
	GetByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error)
	UpdateProfile(ctx context.Context, id uuid.UUID, req dto.UpdateMeRequest) (*dto.UserResponse, error)
	ListUsers(ctx context.Context, offset, limit int) ([]*dto.UserResponse, int64, error)
	UpdateRole(ctx context.Context, id uuid.UUID, role string) (*dto.UserResponse, error)
	SetActive(ctx context.Context, id uuid.UUID, active bool) (*dto.UserResponse, error)
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := dto.ToUserResponse(user)
	return &resp, nil
}

func (s *userService) UpdateProfile(ctx context.Context, id uuid.UUID, req dto.UpdateMeRequest) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.Bio != "" {
		user.Bio = req.Bio
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	resp := dto.ToUserResponse(user)
	return &resp, nil
}

func (s *userService) ListUsers(ctx context.Context, offset, limit int) ([]*dto.UserResponse, int64, error) {
	users, total, err := s.userRepo.List(ctx, offset, limit)
	if err != nil {
		return nil, 0, err
	}

	var responses []*dto.UserResponse
	for _, u := range users {
		r := dto.ToUserResponse(u)
		responses = append(responses, &r)
	}
	return responses, total, nil
}

func (s *userService) UpdateRole(ctx context.Context, id uuid.UUID, role string) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	validRoles := map[string]bool{"admin": true, "author": true, "reader": true}
	if !validRoles[role] {
		return nil, apperror.NewBadRequest("invalid role")
	}

	user.Role = role
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	resp := dto.ToUserResponse(user)
	return &resp, nil
}

func (s *userService) SetActive(ctx context.Context, id uuid.UUID, active bool) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	user.IsActive = active
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	resp := dto.ToUserResponse(user)
	return &resp, nil
}
