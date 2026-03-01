package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/go-blog/internal/apperror"
	"github.com/yourusername/go-blog/internal/model"
)

type CommentRepository interface {
	Create(ctx context.Context, comment *model.Comment) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Comment, error)
	Update(ctx context.Context, comment *model.Comment) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListByPostID(ctx context.Context, postID uuid.UUID) ([]*model.Comment, error)
	SetHidden(ctx context.Context, id uuid.UUID, hidden bool) error
}

type commentRepository struct {
	pool *pgxpool.Pool
}

func NewCommentRepository(pool *pgxpool.Pool) CommentRepository {
	return &commentRepository{pool: pool}
}

func (r *commentRepository) Create(ctx context.Context, comment *model.Comment) error {
	query := `INSERT INTO comments (post_id, author_id, parent_id, content)
	          VALUES ($1, $2, $3, $4)
	          RETURNING id, created_at, updated_at`
	return r.pool.QueryRow(ctx, query,
		comment.PostID, comment.AuthorID, comment.ParentID, comment.Content,
	).Scan(&comment.ID, &comment.CreatedAt, &comment.UpdatedAt)
}

func (r *commentRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Comment, error) {
	query := `SELECT c.id, c.post_id, c.author_id, c.parent_id, c.content,
	          c.is_edited, c.is_hidden, c.created_at, c.updated_at,
	          COALESCE(u.full_name, u.username), u.username
	          FROM comments c
	          JOIN users u ON c.author_id = u.id
	          WHERE c.id = $1`

	comment := &model.Comment{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&comment.ID, &comment.PostID, &comment.AuthorID, &comment.ParentID,
		&comment.Content, &comment.IsEdited, &comment.IsHidden,
		&comment.CreatedAt, &comment.UpdatedAt,
		&comment.AuthorName, &comment.AuthorUsername,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.NewNotFound("comment not found")
	}
	return comment, err
}

func (r *commentRepository) Update(ctx context.Context, comment *model.Comment) error {
	query := `UPDATE comments SET content = $1, is_edited = TRUE, updated_at = NOW()
	          WHERE id = $2 RETURNING updated_at`
	return r.pool.QueryRow(ctx, query, comment.Content, comment.ID).Scan(&comment.UpdatedAt)
}

func (r *commentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, "DELETE FROM comments WHERE id = $1", id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return apperror.NewNotFound("comment not found")
	}
	return nil
}

func (r *commentRepository) ListByPostID(ctx context.Context, postID uuid.UUID) ([]*model.Comment, error) {
	query := `SELECT c.id, c.post_id, c.author_id, c.parent_id, c.content,
	          c.is_edited, c.is_hidden, c.created_at, c.updated_at,
	          COALESCE(u.full_name, u.username), u.username
	          FROM comments c
	          JOIN users u ON c.author_id = u.id
	          WHERE c.post_id = $1
	          ORDER BY c.created_at ASC`

	rows, err := r.pool.Query(ctx, query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*model.Comment
	for rows.Next() {
		comment := &model.Comment{}
		if err := rows.Scan(
			&comment.ID, &comment.PostID, &comment.AuthorID, &comment.ParentID,
			&comment.Content, &comment.IsEdited, &comment.IsHidden,
			&comment.CreatedAt, &comment.UpdatedAt,
			&comment.AuthorName, &comment.AuthorUsername,
		); err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	return comments, nil
}

func (r *commentRepository) SetHidden(ctx context.Context, id uuid.UUID, hidden bool) error {
	result, err := r.pool.Exec(ctx, "UPDATE comments SET is_hidden = $1, updated_at = NOW() WHERE id = $2", hidden, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return apperror.NewNotFound("comment not found")
	}
	return nil
}
