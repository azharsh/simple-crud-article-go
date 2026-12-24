package application_test

import (
	"backend/internal/application"
	"net/http/httptest"
	"testing"
)

func TestPagesPreflight(t *testing.T) {
	for _, origin := range []string{"https://azharsh.github.io", "https://other.github.io"} {
		req := httptest.NewRequest("OPTIONS", "/article/42", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", "PUT")
		w := httptest.NewRecorder()
		application.NewHTTPHandler(nil).ServeHTTP(w, req)
		allowed := w.Header().Get("Access-Control-Allow-Origin")
		if origin == "https://azharsh.github.io" {
			if w.Code != 204 || allowed != origin || w.Header().Get("Access-Control-Expose-Headers") != "Location" {
				t.Fatal(w.Result())
			}
		} else if allowed != "" {
			t.Fatal("unexpected origin allowed")
		}
	}
}
