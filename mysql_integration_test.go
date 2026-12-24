package main_test

import (
	"backend/internal/application"
	"backend/internal/configuration"
	"backend/internal/repository/mysql"
	"backend/migrations"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestArticleMySQL(t *testing.T) {
	if os.Getenv("ARTICLE_INTEGRATION") != "1" {
		t.Skip("requires a configured MySQL database")
	}
	cfg := configuration.Load()
	if err := migrations.Run(cfg.Database); err != nil {
		t.Fatal(err)
	}
	db, err := mysql.Open(cfg.Database)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := application.NewHTTPHandler(db)
	request := func(method, path, body string, code int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("%s %s returned %d instead of %d", method, path, w.Code, code)
		}
		return w
	}
	title := "Article integration " + rand.Text()
	defer func() {
		if _, err := db.Exec("DELETE FROM posts WHERE title = ?", title); err != nil {
			t.Error(err)
		}
	}()
	body := fmt.Sprintf(`{"title":%q,"content":%q,"category":"Testing","status":"draft"}`, title, strings.Repeat("Uji artikel. ", 20))
	request("POST", "/article/", "{}", 400)
	path := request("POST", "/article/", body, 201).Header().Get("Location")
	var id int
	if err := db.QueryRow("SELECT id FROM posts WHERE title = ?", title).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if path != fmt.Sprintf("/article/%d", id) {
		t.Fatal("unexpected Location")
	}
	var offset int
	if err := db.QueryRow("SELECT COUNT(*) FROM posts WHERE id < ?", id).Scan(&offset); err != nil {
		t.Fatal(err)
	}
	list := request("GET", fmt.Sprintf("/article/1/%d", offset), "", 200)
	if !strings.Contains(list.Body.String(), title) {
		t.Fatal("pagination failed")
	}
	request("PUT", path, "{}", 400)
	for _, status := range []string{"draft", "publish", "thrash"} {
		if status != "draft" {
			request("PUT", path, strings.Replace(body, "draft", status, 1), 200)
		}
		var result struct{ Title, Status string }
		if json.Unmarshal(request("GET", path, "", 200).Body.Bytes(), &result) != nil || result.Title != title || result.Status != status {
			t.Fatal("unexpected article state")
		}
	}
	request("DELETE", path, "", 200)
	request("GET", path, "", 404)
}
