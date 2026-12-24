package service

import (
	"strings"
	"testing"

	"backend/internal/domain"
)

func validArticle() domain.Article {
	return domain.Article{Title: strings.Repeat("界", 20), Content: strings.Repeat("文", 200), Category: "Tech", Status: "publish"}
}
func TestValidation(t *testing.T) {
	for _, status := range []string{"publish", "draft", "thrash"} {
		v := validArticle()
		v.Status = status
		if len(validate(v)) != 0 {
			t.Fatal("valid article rejected")
		}
	}
	if len(validate(domain.Article{})) != 4 {
		t.Fatal("all four fields required")
	}
	tests := []struct {
		field  string
		change func(*domain.Article)
	}{
		{"title", func(v *domain.Article) { v.Title = strings.Repeat("界", 19) }},
		{"title", func(v *domain.Article) { v.Title = strings.Repeat("a", 201) }},
		{"title", func(v *domain.Article) { v.Title = strings.Repeat(" ", 20) }},
		{"content", func(v *domain.Article) { v.Content = strings.Repeat("文", 199) }},
		{"content", func(v *domain.Article) { v.Content = strings.Repeat("文", 21846) }},
		{"category", func(v *domain.Article) { v.Category = "ab" }},
		{"category", func(v *domain.Article) { v.Category = strings.Repeat("a", 101) }},
		{"status", func(v *domain.Article) { v.Status = "Publish" }},
	}
	for _, tt := range tests {
		v := validArticle()
		tt.change(&v)
		if validate(v)[tt.field] == "" {
			t.Errorf("missing error: %s", tt.field)
		}
	}
}
