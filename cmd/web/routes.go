package main

import "net/http"

func (app *application) routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", app.home)
	mux.HandleFunc("/movies/search", app.movieSearch)
	mux.HandleFunc("/reviews/new", app.reviewCreateForm)
	mux.HandleFunc("/reviews/create", app.reviewCreatePost)

	fileServer := http.FileServer(http.Dir("./ui/static"))
	mux.Handle("/static/", http.StripPrefix("/static", fileServer))

	return mux
}
