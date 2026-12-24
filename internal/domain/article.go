package domain

import "errors"

type Article struct {
	ID       int64  `json:"id,omitempty"`
	Date     string `json:"date,omitempty"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	Category string `json:"category"`
	Status   string `json:"status"`
}

var ErrNotFound = errors.New("article not found")
var ErrInvalidID = errors.New("id must be a positive integer")
var ErrInvalidPagination = errors.New("limit must be positive and offset must be nonnegative integers")

type ValidationError struct{ Fields map[string]string }

func (e *ValidationError) Error() string { return "validation failed" }
