package repository

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/go-blog/internal/apperror"
	"github.com/yourusername/go-blog/internal/model"
)

type PostRepository interface {
	Create(ctx context.Context, post *model.Post) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Post, error)
	GetBySlug(ctx context.Context, slug string) (*model.Post, error)
	Update(ctx context.Context, post *model.Post) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListPublished(ctx context.Context, offset, limit int, categoryID *uuid.UUID) ([]*model.Post, int64, error)
	ListByAuthor(ctx context.Context, authorID uuid.UUID, offset, limit int) ([]*model.Post, int64, error)
	Search(ctx context.Context, query string, categoryID, authorID *uuid.UUID, dateFrom, dateTo string, offset, limit int) ([]*model.Post, int64, error)
}

type postRepository struct {
	pool *pgxpool.Pool
	psql sq.StatementBuilderType
}

func NewPostRepository(pool *pgxpool.Pool) PostRepository {
	return &postRepository{
		pool: pool,
		psql: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}
}

var postColumns = []string{
	"p.id", "p.title", "p.slug", "p.content", "p.excerpt", "p.status",
	"p.author_id", "p.category_id", "p.published_at", "p.created_at", "p.updated_at",
	"COALESCE(u.full_name, u.username)", "COALESCE(c.name, '')",
}

func scanPost(row pgx.Row) (*model.Post, error) {
	post := &model.Post{}
	err := row.Scan(
		&post.ID, &post.Title, &post.Slug, &post.Content, &post.Excerpt, &post.Status,
		&post.AuthorID, &post.CategoryID, &post.PublishedAt, &post.CreatedAt, &post.UpdatedAt,
		&post.AuthorName, &post.CategoryName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.NewNotFound("post not found")
	}
	return post, err
}

func scanPosts(rows pgx.Rows) ([]*model.Post, error) {
	var posts []*model.Post
	for rows.Next() {
		post := &model.Post{}
		if err := rows.Scan(
			&post.ID, &post.Title, &post.Slug, &post.Content, &post.Excerpt, &post.Status,
			&post.AuthorID, &post.CategoryID, &post.PublishedAt, &post.CreatedAt, &post.UpdatedAt,
			&post.AuthorName, &post.CategoryName,
		); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func (r *postRepository) Create(ctx context.Context, post *model.Post) error {
	query := `INSERT INTO posts (title, slug, content, excerpt, status, author_id, category_id)
	          VALUES ($1, $2, $3, $4, $5, $6, $7)
	          RETURNING id, created_at, updated_at`
	return r.pool.QueryRow(ctx, query,
		post.Title, post.Slug, post.Content, post.Excerpt, post.Status, post.AuthorID, post.CategoryID,
	).Scan(&post.ID, &post.CreatedAt, &post.UpdatedAt)
}

func (r *postRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Post, error) {
	query := `SELECT p.id, p.title, p.slug, p.content, p.excerpt, p.status,
	          p.author_id, p.category_id, p.published_at, p.created_at, p.updated_at,
	          COALESCE(u.full_name, u.username), COALESCE(c.name, '')
	          FROM posts p
	          JOIN users u ON p.author_id = u.id
	          LEFT JOIN categories c ON p.category_id = c.id
	          WHERE p.id = $1`
	return scanPost(r.pool.QueryRow(ctx, query, id))
}

func (r *postRepository) GetBySlug(ctx context.Context, slug string) (*model.Post, error) {
	query := `SELECT p.id, p.title, p.slug, p.content, p.excerpt, p.status,
	          p.author_id, p.category_id, p.published_at, p.created_at, p.updated_at,
	          COALESCE(u.full_name, u.username), COALESCE(c.name, '')
	          FROM posts p
	          JOIN users u ON p.author_id = u.id
	          LEFT JOIN categories c ON p.category_id = c.id
	          WHERE p.slug = $1`
	return scanPost(r.pool.QueryRow(ctx, query, slug))
}

func (r *postRepository) Update(ctx context.Context, post *model.Post) error {
	query := `UPDATE posts SET title = $1, slug = $2, content = $3, excerpt = $4,
	          status = $5, category_id = $6, published_at = $7, updated_at = NOW()
	          WHERE id = $8 RETURNING updated_at`
	return r.pool.QueryRow(ctx, query,
		post.Title, post.Slug, post.Content, post.Excerpt,
		post.Status, post.CategoryID, post.PublishedAt, post.ID,
	).Scan(&post.UpdatedAt)
}

func (r *postRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, "DELETE FROM posts WHERE id = $1", id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return apperror.NewNotFound("post not found")
	}
	return nil
}

func (r *postRepository) ListPublished(ctx context.Context, offset, limit int, categoryID *uuid.UUID) ([]*model.Post, int64, error) {
	countBuilder := r.psql.Select("COUNT(*)").From("posts p").Where(sq.Eq{"p.status": "published"})
	queryBuilder := r.psql.Select(postColumns...).
		From("posts p").
		Join("users u ON p.author_id = u.id").
		LeftJoin("categories c ON p.category_id = c.id").
		Where(sq.Eq{"p.status": "published"}).
		OrderBy("p.published_at DESC").
		Limit(uint64(limit)).Offset(uint64(offset))

	if categoryID != nil {
		countBuilder = countBuilder.Where(sq.Eq{"p.category_id": *categoryID})
		queryBuilder = queryBuilder.Where(sq.Eq{"p.category_id": *categoryID})
	}

	var total int64
	countSQL, countArgs, _ := countBuilder.ToSql()
	if err := r.pool.QueryRow(ctx, countSQL, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	querySQL, queryArgs, _ := queryBuilder.ToSql()
	rows, err := r.pool.Query(ctx, querySQL, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	posts, err := scanPosts(rows)
	return posts, total, err
}

func (r *postRepository) ListByAuthor(ctx context.Context, authorID uuid.UUID, offset, limit int) ([]*model.Post, int64, error) {
	var total int64
	err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM posts WHERE author_id = $1", authorID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	querySQL, queryArgs, _ := r.psql.Select(postColumns...).
		From("posts p").
		Join("users u ON p.author_id = u.id").
		LeftJoin("categories c ON p.category_id = c.id").
		Where(sq.Eq{"p.author_id": authorID}).
		OrderBy("p.created_at DESC").
		Limit(uint64(limit)).Offset(uint64(offset)).
		ToSql()

	rows, err := r.pool.Query(ctx, querySQL, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	posts, err := scanPosts(rows)
	return posts, total, err
}

func (r *postRepository) Search(ctx context.Context, query string, categoryID, authorID *uuid.UUID, dateFrom, dateTo string, offset, limit int) ([]*model.Post, int64, error) {
	baseWhere := sq.And{sq.Eq{"p.status": "published"}}

	if query != "" {
		baseWhere = append(baseWhere, sq.Expr("p.search_vector @@ plainto_tsquery('english', ?)", query))
	}
	if categoryID != nil {
		baseWhere = append(baseWhere, sq.Eq{"p.category_id": *categoryID})
	}
	if authorID != nil {
		baseWhere = append(baseWhere, sq.Eq{"p.author_id": *authorID})
	}
	if dateFrom != "" {
		baseWhere = append(baseWhere, sq.GtOrEq{"p.published_at": dateFrom})
	}
	if dateTo != "" {
		baseWhere = append(baseWhere, sq.LtOrEq{"p.published_at": dateTo})
	}

	// Count
	countSQL, countArgs, _ := r.psql.Select("COUNT(*)").
		From("posts p").
		Where(baseWhere).
		ToSql()

	var total int64
	if err := r.pool.QueryRow(ctx, countSQL, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Query
	qb := r.psql.Select(postColumns...).
		From("posts p").
		Join("users u ON p.author_id = u.id").
		LeftJoin("categories c ON p.category_id = c.id").
		Where(baseWhere).
		Limit(uint64(limit)).Offset(uint64(offset))

	if query != "" {
		qb = qb.OrderBy(fmt.Sprintf("ts_rank(p.search_vector, plainto_tsquery('english', '%s')) DESC", query))
	} else {
		qb = qb.OrderBy("p.published_at DESC")
	}

	querySQL, queryArgs, _ := qb.ToSql()
	rows, err := r.pool.Query(ctx, querySQL, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	posts, err := scanPosts(rows)
	return posts, total, err
}
