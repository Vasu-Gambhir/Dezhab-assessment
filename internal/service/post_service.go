package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	slugpkg "github.com/gosimple/slug"
	"github.com/yourusername/go-blog/internal/apperror"
	"github.com/yourusername/go-blog/internal/dto"
	"github.com/yourusername/go-blog/internal/model"
	"github.com/yourusername/go-blog/internal/repository"
)

type PostService interface {
	Create(ctx context.Context, authorID uuid.UUID, req dto.CreatePostRequest) (*dto.PostResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.PostResponse, error)
	GetBySlug(ctx context.Context, slug string) (*dto.PostResponse, error)
	Update(ctx context.Context, id, authorID uuid.UUID, role string, req dto.UpdatePostRequest) (*dto.PostResponse, error)
	Delete(ctx context.Context, id, authorID uuid.UUID, role string) error
	Publish(ctx context.Context, id, authorID uuid.UUID, role string) (*dto.PostResponse, error)
	Archive(ctx context.Context, id, authorID uuid.UUID, role string) (*dto.PostResponse, error)
	ListPublished(ctx context.Context, pagination dto.PaginationRequest, categoryID *uuid.UUID) (*dto.PaginatedResponse, error)
	ListMyPosts(ctx context.Context, authorID uuid.UUID, pagination dto.PaginationRequest) (*dto.PaginatedResponse, error)
}

type postService struct {
	postRepo     repository.PostRepository
	categoryRepo repository.CategoryRepository
}

func NewPostService(postRepo repository.PostRepository, categoryRepo repository.CategoryRepository) PostService {
	return &postService{postRepo: postRepo, categoryRepo: categoryRepo}
}

func (s *postService) Create(ctx context.Context, authorID uuid.UUID, req dto.CreatePostRequest) (*dto.PostResponse, error) {
	if req.CategoryID != nil {
		if _, err := s.categoryRepo.GetByID(ctx, *req.CategoryID); err != nil {
			return nil, apperror.NewBadRequest("category not found")
		}
	}

	post := &model.Post{
		Title:      req.Title,
		Slug:       slugpkg.Make(req.Title) + "-" + uuid.New().String()[:8],
		Content:    req.Content,
		Excerpt:    req.Excerpt,
		Status:     "draft",
		AuthorID:   authorID,
		CategoryID: req.CategoryID,
	}

	if err := s.postRepo.Create(ctx, post); err != nil {
		return nil, err
	}

	// Re-fetch with joins
	return s.GetByID(ctx, post.ID)
}

func (s *postService) GetByID(ctx context.Context, id uuid.UUID) (*dto.PostResponse, error) {
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := dto.ToPostResponse(post)
	return &resp, nil
}

func (s *postService) GetBySlug(ctx context.Context, slug string) (*dto.PostResponse, error) {
	post, err := s.postRepo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	resp := dto.ToPostResponse(post)
	return &resp, nil
}

func (s *postService) Update(ctx context.Context, id, authorID uuid.UUID, role string, req dto.UpdatePostRequest) (*dto.PostResponse, error) {
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := s.checkOwnership(post, authorID, role); err != nil {
		return nil, err
	}

	if req.Title != "" {
		post.Title = req.Title
		post.Slug = slugpkg.Make(req.Title) + "-" + uuid.New().String()[:8]
	}
	if req.Content != "" {
		post.Content = req.Content
	}
	if req.Excerpt != "" {
		post.Excerpt = req.Excerpt
	}
	if req.CategoryID != nil {
		if _, err := s.categoryRepo.GetByID(ctx, *req.CategoryID); err != nil {
			return nil, apperror.NewBadRequest("category not found")
		}
		post.CategoryID = req.CategoryID
	}

	if err := s.postRepo.Update(ctx, post); err != nil {
		return nil, err
	}

	return s.GetByID(ctx, post.ID)
}

func (s *postService) Delete(ctx context.Context, id, authorID uuid.UUID, role string) error {
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.checkOwnership(post, authorID, role); err != nil {
		return err
	}
	return s.postRepo.Delete(ctx, id)
}

func (s *postService) Publish(ctx context.Context, id, authorID uuid.UUID, role string) (*dto.PostResponse, error) {
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.checkOwnership(post, authorID, role); err != nil {
		return nil, err
	}

	if post.Status == "published" {
		return nil, apperror.NewBadRequest("post is already published")
	}

	now := time.Now()
	post.Status = "published"
	post.PublishedAt = &now

	if err := s.postRepo.Update(ctx, post); err != nil {
		return nil, err
	}

	return s.GetByID(ctx, post.ID)
}

func (s *postService) Archive(ctx context.Context, id, authorID uuid.UUID, role string) (*dto.PostResponse, error) {
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.checkOwnership(post, authorID, role); err != nil {
		return nil, err
	}

	post.Status = "archived"
	if err := s.postRepo.Update(ctx, post); err != nil {
		return nil, err
	}

	return s.GetByID(ctx, post.ID)
}

func (s *postService) ListPublished(ctx context.Context, pagination dto.PaginationRequest, categoryID *uuid.UUID) (*dto.PaginatedResponse, error) {
	posts, total, err := s.postRepo.ListPublished(ctx, pagination.Offset(), pagination.PageSize, categoryID)
	if err != nil {
		return nil, err
	}

	var items []dto.PostListResponse
	for _, p := range posts {
		items = append(items, dto.ToPostListResponse(p))
	}

	resp := dto.NewPaginatedResponse(items, pagination.Page, pagination.PageSize, total)
	return &resp, nil
}

func (s *postService) ListMyPosts(ctx context.Context, authorID uuid.UUID, pagination dto.PaginationRequest) (*dto.PaginatedResponse, error) {
	posts, total, err := s.postRepo.ListByAuthor(ctx, authorID, pagination.Offset(), pagination.PageSize)
	if err != nil {
		return nil, err
	}

	var items []dto.PostListResponse
	for _, p := range posts {
		items = append(items, dto.ToPostListResponse(p))
	}

	resp := dto.NewPaginatedResponse(items, pagination.Page, pagination.PageSize, total)
	return &resp, nil
}

func (s *postService) checkOwnership(post *model.Post, authorID uuid.UUID, role string) error {
	if role == "admin" {
		return nil
	}
	if post.AuthorID != authorID {
		return apperror.NewForbidden("you can only modify your own posts")
	}
	return nil
}
