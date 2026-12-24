package application

import (
	"database/sql"
	"net/http"

	"backend/internal/handler"
	"backend/internal/repository/mysql"
	"backend/internal/route"
	"backend/internal/service"
)

// NewHTTPHandler wires the adapters and use cases in one composition root.
func NewHTTPHandler(db *sql.DB) http.Handler {
	repository := mysql.NewArticleRepository(db)
	articles := service.NewArticleService(repository)
	return pagesCORS(route.New(handler.NewArticleHandler(articles)))
}

func pagesCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		if r.Header.Get("Origin") == "https://azharsh.github.io" {
			w.Header().Set("Access-Control-Allow-Origin", "https://azharsh.github.io")
			w.Header().Set("Access-Control-Expose-Headers", "Location")
			if r.Method == http.MethodOptions {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
