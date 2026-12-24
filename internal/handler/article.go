package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"
	"time"

	"backend/internal/domain"
)

// ArticleUseCases keeps the HTTP adapter independent of the service implementation.
type ArticleUseCases interface {
	Create(context.Context, domain.Article) (int64, error)
	List(context.Context, int64, int64) ([]domain.Article, error)
	Get(context.Context, int64) (domain.Article, error)
	Update(context.Context, int64, domain.Article) error
	Delete(context.Context, int64) error
}
type ArticleHandler struct{ service ArticleUseCases }

func NewArticleHandler(service ArticleUseCases) *ArticleHandler {
	return &ArticleHandler{service: service}
}

func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write response: %v", err)
	}
}

func fail(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
}

func serviceError(w http.ResponseWriter, err error) {
	var validation *domain.ValidationError
	switch {
	case errors.As(err, &validation):
		respond(w, 400, map[string]any{"error": "validation failed", "fields": validation.Fields})
	case errors.Is(err, domain.ErrNotFound):
		fail(w, 404, domain.ErrNotFound.Error())
	case errors.Is(err, domain.ErrInvalidID), errors.Is(err, domain.ErrInvalidPagination):
		fail(w, 400, err.Error())
	default:
		log.Printf("article operation: %v", err)
		fail(w, 500, "internal server error")
	}
}

func readArticle(w http.ResponseWriter, r *http.Request) (domain.Article, bool) {
	var v domain.Article
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		fail(w, 415, "Content-Type must be application/json")
		return v, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&v); err != nil {
		invalidJSON(w, err)
		return v, false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		invalidJSON(w, err)
		return v, false
	}
	return v, true
}

func invalidJSON(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		fail(w, 413, "request body too large")
		return
	}
	fail(w, 400, "body must be one JSON object with title, content, category, and status strings")
}

func getID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || id <= 0 {
		fail(w, 400, "id must be a positive integer")
		return 0, false
	}
	return id, true
}

func (a *ArticleHandler) Create(w http.ResponseWriter, r *http.Request) {
	v, ok := readArticle(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id, err := a.service.Create(ctx, v)
	if err != nil {
		serviceError(w, err)
		return
	}
	w.Header().Set("Location", "/article/"+strconv.FormatInt(id, 10))
	respond(w, 201, struct{}{})
}
func (a *ArticleHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, errL := strconv.ParseInt(r.PathValue("limit"), 10, 32)
	offset, errO := strconv.ParseInt(r.PathValue("offset"), 10, 32)
	if errL != nil || errO != nil {
		serviceError(w, domain.ErrInvalidPagination)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	articles, err := a.service.List(ctx, limit, offset)
	if err != nil {
		serviceError(w, err)
		return
	}
	if articles == nil {
		articles = []domain.Article{}
	}
	respond(w, 200, articles)
}
func (a *ArticleHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := getID(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	v, err := a.service.Get(ctx, id)
	if err != nil {
		serviceError(w, err)
		return
	}
	respond(w, 200, v)
}
func (a *ArticleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := getID(w, r)
	if !ok {
		return
	}
	v, ok := readArticle(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := a.service.Update(ctx, id, v); err != nil {
		serviceError(w, err)
		return
	}
	respond(w, 200, struct{}{})
}
func (a *ArticleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := getID(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := a.service.Delete(ctx, id); err != nil {
		serviceError(w, err)
		return
	}
	respond(w, 200, struct{}{})
}
