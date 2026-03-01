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

type SEORepository interface {
	Upsert(ctx context.Context, seo *model.SEOMetadata) error
	GetByPostID(ctx context.Context, postID uuid.UUID) (*model.SEOMetadata, error)
}

type seoRepository struct {
	pool *pgxpool.Pool
}

func NewSEORepository(pool *pgxpool.Pool) SEORepository {
	return &seoRepository{pool: pool}
}

func (r *seoRepository) Upsert(ctx context.Context, seo *model.SEOMetadata) error {
	query := `
		INSERT INTO seo_metadata (post_id, meta_title, meta_description, keywords, og_title, og_description, generated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		ON CONFLICT (post_id)
		DO UPDATE SET
			meta_title = EXCLUDED.meta_title,
			meta_description = EXCLUDED.meta_description,
			keywords = EXCLUDED.keywords,
			og_title = EXCLUDED.og_title,
			og_description = EXCLUDED.og_description,
			generated_at = NOW(),
			updated_at = NOW()
		RETURNING id, generated_at, created_at, updated_at`

	return r.pool.QueryRow(ctx, query,
		seo.PostID, seo.MetaTitle, seo.MetaDescription, seo.Keywords,
		seo.OGTitle, seo.OGDescription,
	).Scan(&seo.ID, &seo.GeneratedAt, &seo.CreatedAt, &seo.UpdatedAt)
}

func (r *seoRepository) GetByPostID(ctx context.Context, postID uuid.UUID) (*model.SEOMetadata, error) {
	query := `SELECT id, post_id, meta_title, meta_description, keywords,
	          og_title, og_description, generated_at, created_at, updated_at
	          FROM seo_metadata WHERE post_id = $1`

	seo := &model.SEOMetadata{}
	err := r.pool.QueryRow(ctx, query, postID).Scan(
		&seo.ID, &seo.PostID, &seo.MetaTitle, &seo.MetaDescription, &seo.Keywords,
		&seo.OGTitle, &seo.OGDescription, &seo.GeneratedAt, &seo.CreatedAt, &seo.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.NewNotFound("SEO metadata not found for this post")
	}
	return seo, err
}
