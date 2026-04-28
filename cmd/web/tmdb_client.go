package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type TMDbClient struct {
	apiKey     string
	apiToken   string
	baseURL    string
	httpClient *http.Client
}

type TMDbMovie struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	ReleaseDate string `json:"release_date"`
	PosterPath  string `json:"poster_path"`
}

func NewTMDbClient(apiKey, apiToken string) *TMDbClient {
	return &TMDbClient{
		apiKey:   apiKey,
		apiToken: apiToken,
		baseURL:  "https://api.themoviedb.org/3",
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *TMDbClient) SearchMovies(ctx context.Context, query string) ([]TMDbMovie, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []TMDbMovie{}, nil
	}

	if c.apiKey == "" && c.apiToken == "" {
		return nil, errors.New("TMDb credentials are not configured")
	}

	endpoint, err := url.Parse(c.baseURL + "/search/movie")
	if err != nil {
		return nil, err
	}

	params := endpoint.Query()
	params.Set("query", query)
	params.Set("language", "ru-RU")
	params.Set("include_adult", "false")
	params.Set("page", "1")
	if c.apiToken == "" {
		params.Set("api_key", c.apiKey)
	}
	endpoint.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if c.apiToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TMDb search failed with status %d", resp.StatusCode)
	}

	var payload struct {
		Results []TMDbMovie `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	if len(payload.Results) > 8 {
		payload.Results = payload.Results[:8]
	}

	return payload.Results, nil
}

func (c *TMDbClient) GetMovie(ctx context.Context, id int64) (*TMDbMovie, error) {
	if id <= 0 {
		return nil, errors.New("TMDb movie id is required")
	}

	if c.apiKey == "" && c.apiToken == "" {
		return nil, errors.New("TMDb credentials are not configured")
	}

	endpoint, err := url.Parse(fmt.Sprintf("%s/movie/%d", c.baseURL, id))
	if err != nil {
		return nil, err
	}

	params := endpoint.Query()
	params.Set("language", "ru-RU")
	if c.apiToken == "" {
		params.Set("api_key", c.apiKey)
	}
	endpoint.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if c.apiToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TMDb movie details failed with status %d", resp.StatusCode)
	}

	var movie TMDbMovie
	if err := json.NewDecoder(resp.Body).Decode(&movie); err != nil {
		return nil, err
	}

	return &movie, nil
}

func (m TMDbMovie) Year() string {
	if len(m.ReleaseDate) < 4 {
		return ""
	}

	return m.ReleaseDate[:4]
}

func (m TMDbMovie) PosterURL() string {
	if m.PosterPath == "" {
		return ""
	}

	return "https://image.tmdb.org/t/p/w342" + m.PosterPath
}
