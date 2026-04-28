package models

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(dsn string) (*SQLiteStore, error) {
	if dsn == "" {
		return nil, errors.New("sqlite dsn is required")
	}

	if dir := filepath.Dir(dsn); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, err
		}
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	store := &SQLiteStore{db: db}

	if err := store.Migrate(); err != nil {
		db.Close()
		return nil, err
	}

	return store, nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

func (s *SQLiteStore) Migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS reviews (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tmdb_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			body TEXT NOT NULL,
			sentiment_label TEXT NOT NULL,
			sentiment_score REAL NOT NULL,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE INDEX IF NOT EXISTS idx_reviews_created_at ON reviews(created_at);`,
		`CREATE INDEX IF NOT EXISTS idx_reviews_tmdb_id ON reviews(tmdb_id);`,
	}

	for _, query := range queries {
		if _, err := s.db.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

func (s *SQLiteStore) Insert(review *Review) error {
	query := `
		INSERT INTO reviews (tmdb_id, title, body, sentiment_label, sentiment_score)
		VALUES (?, ?, ?, ?, ?)
	`

	result, err := s.db.Exec(query,
		review.TMDBID,
		review.Title,
		review.Body,
		review.SentimentLabel,
		review.SentimentScore,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err == nil {
		review.ID = id
	}

	return nil
}

func (s *SQLiteStore) Latest(limit int) ([]*Review, error) {
	query := `
		SELECT id, tmdb_id, title, body, sentiment_label, sentiment_score, created_at
		FROM reviews
		ORDER BY created_at DESC, id DESC
		LIMIT ?
	`

	return s.queryReviews(query, normalizeLimit(limit))
}

func (s *SQLiteStore) ByMovie(tmdbID int64, limit int) ([]*Review, error) {
	query := `
		SELECT id, tmdb_id, title, body, sentiment_label, sentiment_score, created_at
		FROM reviews
		WHERE tmdb_id = ?
		ORDER BY created_at DESC, id DESC
		LIMIT ?
	`

	return s.queryReviews(query, tmdbID, normalizeLimit(limit))
}

func (s *SQLiteStore) queryReviews(query string, args ...any) ([]*Review, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reviews := []*Review{}

	for rows.Next() {
		review := &Review{}
		var createdAt string

		err := rows.Scan(
			&review.ID,
			&review.TMDBID,
			&review.Title,
			&review.Body,
			&review.SentimentLabel,
			&review.SentimentScore,
			&createdAt,
		)
		if err != nil {
			return nil, err
		}

		review.CreatedAt = parseSQLiteTime(createdAt)
		reviews = append(reviews, review)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return reviews, nil
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return 20
	}

	if limit > 100 {
		return 100
	}

	return limit
}

func parseSQLiteTime(value string) time.Time {
	layouts := []string{
		"2006-01-02 15:04:05",
		time.RFC3339,
	}

	for _, layout := range layouts {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed
		}
	}

	return time.Time{}
}
