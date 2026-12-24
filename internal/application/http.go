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
	return route.New(handler.NewArticleHandler(articles))
}
