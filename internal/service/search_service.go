package service

import (
	"context"

	"github.com/yourusername/go-blog/internal/dto"
	"github.com/yourusername/go-blog/internal/repository"
)

type SearchService interface {
	Search(ctx context.Context, req dto.SearchRequest) (*dto.PaginatedResponse, error)
}

type searchService struct {
	postRepo repository.PostRepository
}

func NewSearchService(postRepo repository.PostRepository) SearchService {
	return &searchService{postRepo: postRepo}
}

func (s *searchService) Search(ctx context.Context, req dto.SearchRequest) (*dto.PaginatedResponse, error) {
	posts, total, err := s.postRepo.Search(
		ctx, req.Query, req.CategoryID, req.AuthorID,
		req.DateFrom, req.DateTo,
		req.PaginationRequest.Offset(), req.PaginationRequest.PageSize,
	)
	if err != nil {
		return nil, err
	}

	var items []dto.PostListResponse
	for _, p := range posts {
		items = append(items, dto.ToPostListResponse(p))
	}

	resp := dto.NewPaginatedResponse(items, req.Page, req.PageSize, total)
	return &resp, nil
}
