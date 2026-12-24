package application_test

import (
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"backend/internal/application"
	"backend/internal/domain"
)

func validArticle() domain.Article {
	return domain.Article{Title: strings.Repeat("界", 20), Content: strings.Repeat("文", 200), Category: "Tech", Status: "publish"}
}
func TestEndpoints(t *testing.T) {
	v := validArticle()
	payload, _ := json.Marshal(v)
	listed := v
	listed.ID = 42
	listed.Date = "2026-01-01T00:00:00Z"
	listPayload, _ := json.Marshal([]domain.Article{listed})
	columns := []string{"title", "content", "category", "status"}
	tests := []struct {
		name, method, path, body string
		code                     int
		want                     string
		setup                    func(sqlmock.Sqlmock)
	}{
		{"create", "POST", "/article/", string(payload), 201, "{}", func(m sqlmock.Sqlmock) {
			m.ExpectExec("INSERT INTO posts").WithArgs(v.Title, v.Content, v.Category, v.Status).WillReturnResult(sqlmock.NewResult(7, 1))
		}},
		{"list", "GET", "/article/10/2", "", 200, string(listPayload), func(m sqlmock.Sqlmock) {
			m.ExpectQuery("SELECT title.*ORDER BY id ASC LIMIT \\? OFFSET \\?").WithArgs(int64(10), int64(2)).WillReturnRows(sqlmock.NewRows(append(columns, "id", "timestamp")).AddRow(v.Title, v.Content, v.Category, v.Status, 42, 1767225600))
		}},
		{"empty list", "GET", "/article/10/0", "", 200, "[]", func(m sqlmock.Sqlmock) {
			m.ExpectQuery("SELECT title").WithArgs(int64(10), int64(0)).WillReturnRows(sqlmock.NewRows(columns))
		}},
		{"get", "GET", "/article/7", "", 200, string(payload), func(m sqlmock.Sqlmock) {
			m.ExpectQuery("SELECT title.*WHERE id = \\?").WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows(columns).AddRow(v.Title, v.Content, v.Category, v.Status))
		}},
		{"missing get", "GET", "/article/7", "", 404, "", func(m sqlmock.Sqlmock) {
			m.ExpectQuery("SELECT title").WithArgs(int64(7)).WillReturnError(sql.ErrNoRows)
		}},
		{"unchanged update", "PUT", "/article/7", string(payload), 200, "{}", func(m sqlmock.Sqlmock) {
			m.ExpectBegin()
			m.ExpectQuery("SELECT id.*FOR UPDATE").WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
			m.ExpectExec("UPDATE posts SET").WithArgs(v.Title, v.Content, v.Category, v.Status, int64(7)).WillReturnResult(sqlmock.NewResult(0, 0))
			m.ExpectCommit()
		}},
		{"missing update", "PUT", "/article/7", string(payload), 404, "", func(m sqlmock.Sqlmock) {
			m.ExpectBegin()
			m.ExpectQuery("SELECT id").WithArgs(int64(7)).WillReturnError(sql.ErrNoRows)
			m.ExpectRollback()
		}},
		{"delete", "DELETE", "/article/7", "", 200, "{}", func(m sqlmock.Sqlmock) {
			m.ExpectExec("DELETE FROM posts WHERE id = \\?").WithArgs(int64(7)).WillReturnResult(sqlmock.NewResult(0, 1))
		}},
		{"missing delete", "DELETE", "/article/7", "", 404, "", func(m sqlmock.Sqlmock) {
			m.ExpectExec("DELETE FROM posts").WithArgs(int64(7)).WillReturnResult(sqlmock.NewResult(0, 0))
		}},
		{"bad id", "GET", "/article/no", "", 400, "", nil},
		{"bad limit", "GET", "/article/0/0", "", 400, "", nil},
		{"bad offset", "GET", "/article/10/-1", "", 400, "", nil},
		{"invalid create", "POST", "/article/", "{}", 400, "", nil},
		{"invalid update", "PUT", "/article/7", "{}", 400, "", nil},
		{"malformed", "POST", "/article/", "{", 400, "", nil},
		{"null", "POST", "/article/", "null", 400, "", nil},
		{"unknown field", "POST", "/article/", "{\"other\":1}", 400, "", nil},
		{"multiple objects", "POST", "/article/", string(payload) + " {}", 400, "", nil},
		{"oversized body", "POST", "/article/", "{\"content\":\"" + strings.Repeat("x", 1<<20) + "\"}", 413, "", nil},
		{"unsupported method", "PATCH", "/article/7", string(payload), 405, "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, m, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if tt.setup != nil {
				tt.setup(m)
			}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			application.NewHTTPHandler(db).ServeHTTP(w, req)
			if w.Code != tt.code {
				t.Fatalf("status %d want %d: %s", w.Code, tt.code, w.Body)
			}
			if tt.want != "" && strings.TrimSpace(w.Body.String()) != tt.want {
				t.Fatalf("unexpected body: %s", w.Body)
			}
			if tt.name == "create" && w.Header().Get("Location") != "/article/7" {
				t.Fatal("missing Location")
			}
			if err := m.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestContentType(t *testing.T) {
	w := httptest.NewRecorder()
	application.NewHTTPHandler(nil).ServeHTTP(w, httptest.NewRequest("POST", "/article/", strings.NewReader("{}")))
	if w.Code != 415 {
		t.Fatalf("got %d", w.Code)
	}
}
