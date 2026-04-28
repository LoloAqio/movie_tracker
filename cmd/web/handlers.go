package main

import (
	"encoding/json"
	"fourth-lab/internal/models"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

type templateData struct {
	Reviews     []*reviewView
	MovieID     int64
	MovieFilter *TMDbMovie
}

type reviewView struct {
	Title          string
	Excerpt        string
	PublishedDate  string
	SentimentLabel string
	MovieTitle     string
	MovieYear      string
	PosterURL      string
	CardClass      string
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	var movieID int64
	if value := r.URL.Query().Get("movie_id"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed <= 0 {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		movieID = parsed
	}

	var reviews []*models.Review
	var err error
	if movieID > 0 {
		reviews, err = app.reviews.ByMovie(movieID, 20)
	} else {
		reviews, err = app.reviews.Latest(20)
	}
	if err != nil {
		app.serverError(w, err)
		return
	}

	movies := app.movieDetailsByID(r, reviews)
	var movieFilter *TMDbMovie
	if movieID > 0 {
		if movie, ok := movies[movieID]; ok {
			movieFilter = &movie
		} else if movie, err := app.tmdb.GetMovie(r.Context(), movieID); err == nil {
			movieFilter = movie
		} else {
			app.logger.Println(err)
		}
	}

	data := &templateData{
		Reviews:     buildReviewViews(reviews, movies),
		MovieID:     movieID,
		MovieFilter: movieFilter,
	}

	app.render(w, http.StatusOK, "home.html", data)
}

func (app *application) reviewCreateForm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	app.render(w, http.StatusOK, "form.html", nil)
}

func (app *application) movieSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	movies, err := app.tmdb.SearchMovies(r.Context(), query)
	if err != nil {
		app.serverError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(movies); err != nil {
		app.logger.Println(err)
	}
}

func (app *application) reviewCreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	tmdbID, err := strconv.ParseInt(r.PostForm.Get("tmdb_id"), 10, 64)
	if err != nil || tmdbID <= 0 {
		http.Error(w, "TMDb ID is required", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.PostForm.Get("title"))
	if title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	body := strings.TrimSpace(r.PostForm.Get("body"))
	if body == "" {
		http.Error(w, "Review body is required", http.StatusBadRequest)
		return
	}

	sentiment, err := app.sentiment.Analyze(r.Context(), body)
	if err != nil {
		app.serverError(w, err)
		return
	}

	review := &models.Review{
		TMDBID:         tmdbID,
		Title:          title,
		Body:           body,
		SentimentLabel: sentiment.Label,
		SentimentScore: sentiment.Score,
	}

	err = app.reviews.Insert(review)
	if err != nil {
		app.serverError(w, err)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (app *application) render(w http.ResponseWriter, status int, page string, data any) {
	files := []string{
		"./ui/html/base.html",
		"./ui/html/" + page,
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.serverError(w, err)
		return
	}

	w.WriteHeader(status)

	err = ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		app.logger.Println(err)
	}
}

func (app *application) serverError(w http.ResponseWriter, err error) {
	app.logger.Println(err)
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}

func (app *application) movieDetailsByID(r *http.Request, reviews []*models.Review) map[int64]TMDbMovie {
	movies := map[int64]TMDbMovie{}

	for _, review := range reviews {
		if _, exists := movies[review.TMDBID]; exists {
			continue
		}

		movie, err := app.tmdb.GetMovie(r.Context(), review.TMDBID)
		if err != nil {
			app.logger.Println(err)
			movies[review.TMDBID] = TMDbMovie{
				ID:    review.TMDBID,
				Title: "Фильм недоступен",
			}
			continue
		}

		movies[review.TMDBID] = *movie
	}

	return movies
}

func buildReviewViews(reviews []*models.Review, movies map[int64]TMDbMovie) []*reviewView {
	views := make([]*reviewView, 0, len(reviews))

	for _, review := range reviews {
		movie := movies[review.TMDBID]
		views = append(views, &reviewView{
			Title:          review.Title,
			Excerpt:        excerpt(review.Body, 220),
			PublishedDate:  review.CreatedAt.Format("02.01.2006"),
			SentimentLabel: review.SentimentLabel,
			MovieTitle:     movie.Title,
			MovieYear:      movie.Year(),
			PosterURL:      movie.PosterURL(),
			CardClass:      sentimentCardClass(review.SentimentLabel),
		})
	}

	return views
}

func excerpt(value string, limit int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}

	return strings.TrimSpace(string(runes[:limit])) + "..."
}

func sentimentCardClass(label string) string {
	switch strings.ToLower(strings.TrimSpace(label)) {
	case "positive", "positive review", "label_2":
		return "border-emerald-200 bg-emerald-50/70 hover:border-emerald-300"
	case "negative", "negative review", "label_0":
		return "border-rose-200 bg-rose-50/70 hover:border-rose-300"
	default:
		return "border-zinc-200 bg-zinc-100/70 hover:border-zinc-300"
	}
}
