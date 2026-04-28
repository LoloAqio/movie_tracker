package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type SentimentClient struct {
	apiToken   string
	model      string
	baseURL    string
	httpClient *http.Client
}

type SentimentResult struct {
	Label string
	Score float64
}

func NewSentimentClient(apiToken, model string) *SentimentClient {
	if model == "" {
		model = "seara/rubert-tiny2-russian-sentiment"
	}

	return &SentimentClient{
		apiToken: apiToken,
		model:    model,
		baseURL:  "https://router.huggingface.co/hf-inference/models",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *SentimentClient) Analyze(ctx context.Context, text string) (*SentimentResult, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, errors.New("sentiment text is required")
	}

	if c.apiToken == "" {
		return nil, errors.New("Hugging Face token is not configured")
	}

	endpoint := c.baseURL + "/" + strings.Trim(c.model, "/")
	payload := map[string]any{
		"inputs": text,
		"parameters": map[string]any{
			"top_k": 3,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Hugging Face sentiment failed with status %d", resp.StatusCode)
	}

	predictions, err := decodeSentimentPredictions(resp)
	if err != nil {
		return nil, err
	}
	if len(predictions) == 0 {
		return nil, errors.New("Hugging Face returned no sentiment predictions")
	}

	best := predictions[0]
	return &SentimentResult{
		Label: normalizeSentimentLabel(best.Label),
		Score: best.Score,
	}, nil
}

type sentimentPrediction struct {
	Label string  `json:"label"`
	Score float64 `json:"score"`
}

func decodeSentimentPredictions(resp *http.Response) ([]sentimentPrediction, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var predictions []sentimentPrediction
	if err := json.Unmarshal(body, &predictions); err == nil {
		return predictions, nil
	}

	var nested [][]sentimentPrediction
	if err := json.Unmarshal(body, &nested); err == nil && len(nested) > 0 {
		return nested[0], nil
	}

	return nil, errors.New("could not decode Hugging Face sentiment response")
}

func normalizeSentimentLabel(label string) string {
	switch strings.ToLower(strings.TrimSpace(label)) {
	case "positive", "pos", "позитив", "положительный", "label_2", "5 stars", "4 stars":
		return "positive"
	case "negative", "neg", "негатив", "отрицательный", "label_0", "1 star", "2 stars":
		return "negative"
	default:
		return "neutral"
	}
}
