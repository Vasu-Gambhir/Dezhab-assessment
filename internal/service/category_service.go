package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/gosimple/slug"
	"github.com/yourusername/go-blog/internal/apperror"
	"github.com/yourusername/go-blog/internal/dto"
	"github.com/yourusername/go-blog/internal/model"
	"github.com/yourusername/go-blog/internal/repository"
)

type CategoryService interface {
	Create(ctx context.Context, req dto.CreateCategoryRequest) (*dto.CategoryResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.CategoryResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateCategoryRequest) (*dto.CategoryResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context) ([]*dto.CategoryResponse, error)
}

type categoryService struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryService(categoryRepo repository.CategoryRepository) CategoryService {
	return &categoryService{categoryRepo: categoryRepo}
}

func (s *categoryService) Create(ctx context.Context, req dto.CreateCategoryRequest) (*dto.CategoryResponse, error) {
	cat := &model.Category{
		Name:        req.Name,
		Slug:        slug.Make(req.Name),
		Description: req.Description,
	}

	if err := s.categoryRepo.Create(ctx, cat); err != nil {
		return nil, err
	}

	resp := dto.ToCategoryResponse(cat)
	return &resp, nil
}

func (s *categoryService) GetByID(ctx context.Context, id uuid.UUID) (*dto.CategoryResponse, error) {
	cat, err := s.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := dto.ToCategoryResponse(cat)
	return &resp, nil
}

func (s *categoryService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateCategoryRequest) (*dto.CategoryResponse, error) {
	cat, err := s.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		cat.Name = req.Name
		cat.Slug = slug.Make(req.Name)
	}
	if req.Description != "" {
		cat.Description = req.Description
	}

	if err := s.categoryRepo.Update(ctx, cat); err != nil {
		return nil, err
	}

	resp := dto.ToCategoryResponse(cat)
	return &resp, nil
}

func (s *categoryService) Delete(ctx context.Context, id uuid.UUID) error {
	hasPosts, err := s.categoryRepo.HasPosts(ctx, id)
	if err != nil {
		return err
	}
	if hasPosts {
		return apperror.NewBadRequest("cannot delete category that has posts")
	}
	return s.categoryRepo.Delete(ctx, id)
}

func (s *categoryService) List(ctx context.Context) ([]*dto.CategoryResponse, error) {
	cats, err := s.categoryRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	var responses []*dto.CategoryResponse
	for _, c := range cats {
		r := dto.ToCategoryResponse(c)
		responses = append(responses, &r)
	}
	return responses, nil
}
