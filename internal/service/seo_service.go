package service

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	openai "github.com/sashabaranov/go-openai"
	"github.com/yourusername/go-blog/internal/apperror"
	"github.com/yourusername/go-blog/internal/config"
	"github.com/yourusername/go-blog/internal/dto"
	"github.com/yourusername/go-blog/internal/model"
	"github.com/yourusername/go-blog/internal/repository"
)

type SEOService interface {
	Generate(ctx context.Context, postID uuid.UUID) (*dto.SEOResponse, error)
	GenerateAsync(postID uuid.UUID)
	GetByPostID(ctx context.Context, postID uuid.UUID) (*dto.SEOResponse, error)
	Update(ctx context.Context, postID uuid.UUID, req dto.UpdateSEORequest) (*dto.SEOResponse, error)
}

type seoService struct {
	seoRepo  repository.SEORepository
	postRepo repository.PostRepository
	openAICfg config.OpenAIConfig
}

func NewSEOService(seoRepo repository.SEORepository, postRepo repository.PostRepository, openAICfg config.OpenAIConfig) SEOService {
	return &seoService{seoRepo: seoRepo, postRepo: postRepo, openAICfg: openAICfg}
}

type seoAIResponse struct {
	MetaTitle       string   `json:"meta_title"`
	MetaDescription string   `json:"meta_description"`
	Keywords        []string `json:"keywords"`
	OGTitle         string   `json:"og_title"`
	OGDescription   string   `json:"og_description"`
}

func (s *seoService) Generate(ctx context.Context, postID uuid.UUID) (*dto.SEOResponse, error) {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, err
	}

	if s.openAICfg.APIKey == "" {
		return nil, apperror.NewBadRequest("OpenAI API key not configured")
	}

	// Truncate content for cost control
	content := post.Content
	if len(content) > 2000 {
		content = content[:2000]
	}

	client := openai.NewClient(s.openAICfg.APIKey)
	resp, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: openai.GPT4oMini,
		Messages: []openai.ChatCompletionMessage{
			{
				Role: openai.ChatMessageRoleSystem,
				Content: `You are an SEO expert. Given a blog post title and content, generate SEO metadata.
Return a JSON object with these fields:
- meta_title (max 60 chars)
- meta_description (max 160 chars)
- keywords (array of 5-8 relevant keywords)
- og_title (max 60 chars, optimized for social sharing)
- og_description (max 160 chars, optimized for social sharing)
Return ONLY valid JSON, no other text.`,
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: "Title: " + post.Title + "\n\nContent: " + content,
			},
		},
		Temperature: 0.7,
	})
	if err != nil {
		return nil, apperror.NewInternal("failed to generate SEO metadata: " + err.Error())
	}

	var aiResp seoAIResponse
	responseText := strings.TrimSpace(resp.Choices[0].Message.Content)
	// Strip markdown code fences if present
	responseText = strings.TrimPrefix(responseText, "```json")
	responseText = strings.TrimPrefix(responseText, "```")
	responseText = strings.TrimSuffix(responseText, "```")
	responseText = strings.TrimSpace(responseText)

	if err := json.Unmarshal([]byte(responseText), &aiResp); err != nil {
		return nil, apperror.NewInternal("failed to parse AI response")
	}

	seo := &model.SEOMetadata{
		PostID:          postID,
		MetaTitle:       aiResp.MetaTitle,
		MetaDescription: aiResp.MetaDescription,
		Keywords:        aiResp.Keywords,
		OGTitle:         aiResp.OGTitle,
		OGDescription:   aiResp.OGDescription,
	}

	if err := s.seoRepo.Upsert(ctx, seo); err != nil {
		return nil, err
	}

	result := dto.ToSEOResponse(seo)
	return &result, nil
}

func (s *seoService) GenerateAsync(postID uuid.UUID) {
	go func() {
		ctx := context.Background()
		if _, err := s.Generate(ctx, postID); err != nil {
			log.Error().Err(err).Str("post_id", postID.String()).Msg("async SEO generation failed")
		} else {
			log.Info().Str("post_id", postID.String()).Msg("SEO metadata generated successfully")
		}
	}()
}

func (s *seoService) GetByPostID(ctx context.Context, postID uuid.UUID) (*dto.SEOResponse, error) {
	seo, err := s.seoRepo.GetByPostID(ctx, postID)
	if err != nil {
		return nil, err
	}
	resp := dto.ToSEOResponse(seo)
	return &resp, nil
}

func (s *seoService) Update(ctx context.Context, postID uuid.UUID, req dto.UpdateSEORequest) (*dto.SEOResponse, error) {
	// Verify post exists
	if _, err := s.postRepo.GetByID(ctx, postID); err != nil {
		return nil, err
	}

	seo := &model.SEOMetadata{
		PostID:          postID,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		Keywords:        req.Keywords,
		OGTitle:         req.OGTitle,
		OGDescription:   req.OGDescription,
	}

	if err := s.seoRepo.Upsert(ctx, seo); err != nil {
		return nil, err
	}

	resp := dto.ToSEOResponse(seo)
	return &resp, nil
}
