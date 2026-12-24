package mysql

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"backend/internal/domain"
	"backend/internal/service"
)

type ArticleRepository struct{ db *sql.DB }

var _ service.ArticleRepository = (*ArticleRepository)(nil)

func NewArticleRepository(db *sql.DB) *ArticleRepository { return &ArticleRepository{db: db} }

func (r *ArticleRepository) Create(ctx context.Context, v domain.Article) (int64, error) {
	result, err := r.db.ExecContext(ctx, "INSERT INTO posts (title, content, category, status) VALUES (?, ?, ?, ?)", v.Title, v.Content, v.Category, v.Status)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
func (r *ArticleRepository) List(ctx context.Context, limit, offset int64) ([]domain.Article, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT title, content, category, status, id, UNIX_TIMESTAMP(created_date) FROM posts ORDER BY id ASC LIMIT ? OFFSET ?", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	articles := make([]domain.Article, 0)
	for rows.Next() {
		var v domain.Article
		var timestamp int64
		if err := rows.Scan(&v.Title, &v.Content, &v.Category, &v.Status, &v.ID, &timestamp); err != nil {
			return nil, err
		}
		v.Date = time.Unix(timestamp, 0).UTC().Format(time.RFC3339)
		articles = append(articles, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return articles, nil
}
func (r *ArticleRepository) Get(ctx context.Context, id int64) (domain.Article, error) {
	var v domain.Article
	err := r.db.QueryRowContext(ctx, "SELECT title, content, category, status FROM posts WHERE id = ?", id).Scan(&v.Title, &v.Content, &v.Category, &v.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return v, domain.ErrNotFound
	}
	return v, err
}
func (r *ArticleRepository) Update(ctx context.Context, id int64, v domain.Article) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Lock the row so unchanged updates succeed and deletes cannot race the existence check.
	var existingID int64
	err = tx.QueryRowContext(ctx, "SELECT id FROM posts WHERE id = ? FOR UPDATE", id).Scan(&existingID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE posts SET title = ?, content = ?, category = ?, status = ? WHERE id = ?", v.Title, v.Content, v.Category, v.Status, id)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (r *ArticleRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM posts WHERE id = ?", id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return domain.ErrNotFound
	}
	return nil
}
