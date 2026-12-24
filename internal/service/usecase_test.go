package service

import (
	"context"
	"errors"
	"testing"

	"backend/internal/domain"
)

// Embedding the contract makes unexpected repository calls fail in these tests.
type repositoryStub struct {
	ArticleRepository
	create func(context.Context, domain.Article) (int64, error)
	update func(context.Context, int64, domain.Article) error
}

func (r repositoryStub) Create(ctx context.Context, v domain.Article) (int64, error) {
	return r.create(ctx, v)
}
func (r repositoryStub) Update(ctx context.Context, id int64, v domain.Article) error {
	return r.update(ctx, id, v)
}

func TestInvalidInputNeverReachesRepository(t *testing.T) {
	s := NewArticleService(nil)
	_, err := s.Create(context.Background(), domain.Article{})
	var validation *domain.ValidationError
	if !errors.As(err, &validation) || len(validation.Fields) != 4 {
		t.Fatalf("expected field validation, got %v", err)
	}
	err = s.Update(context.Background(), 1, domain.Article{})
	if !errors.As(err, &validation) {
		t.Fatalf("expected update validation, got %v", err)
	}
	for _, id := range []int64{0, -1, 2147483648} {
		if _, err := s.Get(context.Background(), id); !errors.Is(err, domain.ErrInvalidID) {
			t.Fatalf("Get: %v", err)
		}
		if err := s.Update(context.Background(), id, validArticle()); !errors.Is(err, domain.ErrInvalidID) {
			t.Fatalf("Update: %v", err)
		}
		if err := s.Delete(context.Background(), id); !errors.Is(err, domain.ErrInvalidID) {
			t.Fatalf("Delete: %v", err)
		}
	}
	for _, page := range [][2]int64{{0, 0}, {1, -1}, {2147483648, 0}, {1, 2147483648}} {
		if _, err := s.List(context.Background(), page[0], page[1]); !errors.Is(err, domain.ErrInvalidPagination) {
			t.Fatalf("List: %v", err)
		}
	}
}

func TestServicePassesInputContextAndRepositoryErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	v := validArticle()
	failure := errors.New("storage unavailable")
	called := false
	s := NewArticleService(repositoryStub{
		create: func(got context.Context, article domain.Article) (int64, error) {
			called = true
			if got != ctx || article != v {
				t.Fatal("input or context changed")
			}
			return 42, nil
		},
		update: func(got context.Context, id int64, article domain.Article) error {
			if got != ctx || id != 42 || article != v {
				t.Fatal("update input or context changed")
			}
			return failure
		},
	})
	id, err := s.Create(ctx, v)
	if !called || err != nil || id != 42 {
		t.Fatalf("create: id=%d err=%v", id, err)
	}
	if err := s.Update(ctx, 42, v); !errors.Is(err, failure) {
		t.Fatalf("repository error lost: %v", err)
	}
}
