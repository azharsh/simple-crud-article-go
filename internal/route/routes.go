package route

import (
	"net/http"

	"backend/internal/handler"
)

// New registers the complete list of article endpoints.
func New(articles *handler.ArticleHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /article/{$}", articles.Create)
	mux.HandleFunc("GET /article/{limit}/{offset}", articles.List)
	mux.HandleFunc("GET /article/{id}", articles.Get)
	mux.HandleFunc("PUT /article/{id}", articles.Update)
	mux.HandleFunc("DELETE /article/{id}", articles.Delete)
	return mux
}
