package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/yourusername/go-blog/internal/apperror"
	"github.com/yourusername/go-blog/internal/dto"
	"github.com/yourusername/go-blog/internal/model"
	"github.com/yourusername/go-blog/internal/repository"
)

type CommentService interface {
	Create(ctx context.Context, authorID uuid.UUID, req dto.CreateCommentRequest) (*dto.CommentResponse, error)
	Update(ctx context.Context, commentID, authorID uuid.UUID, role string, req dto.UpdateCommentRequest) (*dto.CommentResponse, error)
	Delete(ctx context.Context, commentID, authorID uuid.UUID, role string) error
	GetThreadedComments(ctx context.Context, postID uuid.UUID) ([]dto.CommentThread, error)
	SetHidden(ctx context.Context, commentID uuid.UUID, hidden bool) error
}

type commentService struct {
	commentRepo repository.CommentRepository
	postRepo    repository.PostRepository
}

func NewCommentService(commentRepo repository.CommentRepository, postRepo repository.PostRepository) CommentService {
	return &commentService{commentRepo: commentRepo, postRepo: postRepo}
}

func (s *commentService) Create(ctx context.Context, authorID uuid.UUID, req dto.CreateCommentRequest) (*dto.CommentResponse, error) {
	// Verify post exists
	if _, err := s.postRepo.GetByID(ctx, req.PostID); err != nil {
		return nil, apperror.NewBadRequest("post not found")
	}

	// Verify parent comment exists if replying
	if req.ParentID != nil {
		parent, err := s.commentRepo.GetByID(ctx, *req.ParentID)
		if err != nil {
			return nil, apperror.NewBadRequest("parent comment not found")
		}
		if parent.PostID != req.PostID {
			return nil, apperror.NewBadRequest("parent comment belongs to a different post")
		}
	}

	comment := &model.Comment{
		PostID:   req.PostID,
		AuthorID: authorID,
		ParentID: req.ParentID,
		Content:  req.Content,
	}

	if err := s.commentRepo.Create(ctx, comment); err != nil {
		return nil, err
	}

	// Re-fetch with author info
	created, err := s.commentRepo.GetByID(ctx, comment.ID)
	if err != nil {
		return nil, err
	}

	resp := dto.ToCommentResponse(created)
	return &resp, nil
}

func (s *commentService) Update(ctx context.Context, commentID, authorID uuid.UUID, role string, req dto.UpdateCommentRequest) (*dto.CommentResponse, error) {
	comment, err := s.commentRepo.GetByID(ctx, commentID)
	if err != nil {
		return nil, err
	}

	if role != "admin" && comment.AuthorID != authorID {
		return nil, apperror.NewForbidden("you can only edit your own comments")
	}

	comment.Content = req.Content
	if err := s.commentRepo.Update(ctx, comment); err != nil {
		return nil, err
	}

	updated, err := s.commentRepo.GetByID(ctx, commentID)
	if err != nil {
		return nil, err
	}

	resp := dto.ToCommentResponse(updated)
	return &resp, nil
}

func (s *commentService) Delete(ctx context.Context, commentID, authorID uuid.UUID, role string) error {
	comment, err := s.commentRepo.GetByID(ctx, commentID)
	if err != nil {
		return err
	}

	if role != "admin" && comment.AuthorID != authorID {
		return apperror.NewForbidden("you can only delete your own comments")
	}

	return s.commentRepo.Delete(ctx, commentID)
}

func (s *commentService) GetThreadedComments(ctx context.Context, postID uuid.UUID) ([]dto.CommentThread, error) {
	comments, err := s.commentRepo.ListByPostID(ctx, postID)
	if err != nil {
		return nil, err
	}

	return buildThreads(comments), nil
}

func (s *commentService) SetHidden(ctx context.Context, commentID uuid.UUID, hidden bool) error {
	return s.commentRepo.SetHidden(ctx, commentID, hidden)
}

// buildThreads constructs a threaded view from a flat list of comments.
func buildThreads(comments []*model.Comment) []dto.CommentThread {
	// Map comment ID -> children
	childrenMap := make(map[uuid.UUID][]dto.CommentResponse)
	var rootComments []*model.Comment

	for _, c := range comments {
		if c.ParentID == nil {
			rootComments = append(rootComments, c)
		} else {
			childrenMap[*c.ParentID] = append(childrenMap[*c.ParentID], dto.ToCommentResponse(c))
		}
	}

	var threads []dto.CommentThread
	for _, root := range rootComments {
		thread := dto.CommentThread{
			CommentResponse: dto.ToCommentResponse(root),
			Replies:         childrenMap[root.ID],
		}
		if thread.Replies == nil {
			thread.Replies = []dto.CommentResponse{}
		}
		threads = append(threads, thread)
	}

	return threads
}
