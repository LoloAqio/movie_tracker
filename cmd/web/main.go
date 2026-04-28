package main

import (
	"fourth-lab/internal/models"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type application struct {
	logger    *log.Logger
	reviews   models.ReviewStore
	tmdb      *TMDbClient
	sentiment *SentimentClient
}

func main() {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}

	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "data/reviews.db"
	}

	reviews, err := models.NewSQLiteStore(dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer reviews.Close()

	app := &application{
		logger:    log.New(os.Stdout, "movie-reviews\t", log.Ldate|log.Ltime),
		reviews:   reviews,
		tmdb:      NewTMDbClient(os.Getenv("TMDB_API_KEY"), os.Getenv("TMDB_API_TOKEN")),
		sentiment: NewSentimentClient(firstEnv("HF_API_TOKEN", "HF_TOKEN"), os.Getenv("HF_SENTIMENT_MODEL")),
	}

	app.logger.Printf("starting server on :%s", port)

	err = http.ListenAndServe(":"+port, app.routes())
	app.logger.Fatal(err)
}

func firstEnv(names ...string) string {
	for _, name := range names {
		value := os.Getenv(name)
		if value != "" {
			return value
		}
	}

	return ""
}
