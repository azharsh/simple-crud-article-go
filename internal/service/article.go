package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"backend/internal/domain"
)

// ArticleRepository is the persistence contract required by the use cases.
// Implementations may use MySQL or another storage mechanism.
type ArticleRepository interface {
	Create(context.Context, domain.Article) (int64, error)
	List(context.Context, int64, int64) ([]domain.Article, error)
	Get(context.Context, int64) (domain.Article, error)
	Update(context.Context, int64, domain.Article) error
	Delete(context.Context, int64) error
}

type ArticleService struct{ repository ArticleRepository }

func NewArticleService(repository ArticleRepository) *ArticleService {
	return &ArticleService{repository: repository}
}

func (s *ArticleService) Create(ctx context.Context, v domain.Article) (int64, error) {
	if fields := validate(v); len(fields) > 0 {
		return 0, &domain.ValidationError{Fields: fields}
	}
	return s.repository.Create(ctx, v)
}
func (s *ArticleService) List(ctx context.Context, limit, offset int64) ([]domain.Article, error) {
	if limit <= 0 || offset < 0 || limit > 2147483647 || offset > 2147483647 {
		return nil, domain.ErrInvalidPagination
	}
	return s.repository.List(ctx, limit, offset)
}
func (s *ArticleService) Get(ctx context.Context, id int64) (domain.Article, error) {
	if id <= 0 || id > 2147483647 {
		return domain.Article{}, domain.ErrInvalidID
	}
	return s.repository.Get(ctx, id)
}
func (s *ArticleService) Update(ctx context.Context, id int64, v domain.Article) error {
	if id <= 0 || id > 2147483647 {
		return domain.ErrInvalidID
	}
	if fields := validate(v); len(fields) > 0 {
		return &domain.ValidationError{Fields: fields}
	}
	return s.repository.Update(ctx, id, v)
}
func (s *ArticleService) Delete(ctx context.Context, id int64) error {
	if id <= 0 || id > 2147483647 {
		return domain.ErrInvalidID
	}
	return s.repository.Delete(ctx, id)
}

func validate(v domain.Article) map[string]string {
	fields := make(map[string]string)
	if n := utf8.RuneCountInString(strings.TrimSpace(v.Title)); n < 20 || utf8.RuneCountInString(v.Title) > 200 {
		fields["title"] = "required, between 20 and 200 characters"
	}
	if utf8.RuneCountInString(strings.TrimSpace(v.Content)) < 200 || len(v.Content) > 65535 {
		fields["content"] = "required, at least 200 characters and at most 65535 UTF-8 bytes"
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(v.Category)); n < 3 || utf8.RuneCountInString(v.Category) > 100 {
		fields["category"] = "required, between 3 and 100 characters"
	}
	if v.Status != "publish" && v.Status != "draft" && v.Status != "thrash" {
		fields["status"] = "required, must be publish, draft, or thrash"
	}
	return fields
}
