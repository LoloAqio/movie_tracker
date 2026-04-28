package models

import "time"

type Review struct {
	ID             int64
	TMDBID         int64
	Title          string
	Body           string
	SentimentLabel string
	SentimentScore float64
	CreatedAt      time.Time
}

type ReviewStore interface {
	Insert(review *Review) error
	Latest(limit int) ([]*Review, error)
	ByMovie(tmdbID int64, limit int) ([]*Review, error)
}
