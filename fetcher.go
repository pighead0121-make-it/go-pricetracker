package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type PriceFetcher interface {
	FetchByURL(ctx context.Context, targetURL string) (*Product, error)
}

type Fetcher struct {
	client *http.Client
}

func NewFetcher(client *http.Client) *Fetcher {
	return &Fetcher{
		client: client,
	}
}

func (f *Fetcher) FetchByURL(ctx context.Context, targetURL string) (*Product, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: api request: %v", ErrUpstreamFailed, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("%w: api status 404", ErrProductNotFound)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: api status %d", ErrUpstreamFailed, resp.StatusCode)
	}

	var raw struct {
		ID     int      `json:"id"`
		Title  string   `json:"title"`
		Price  float64  `json:"price"`
		Images []string `json:"images"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if raw.ID == 0 {
		return nil, fmt.Errorf("%w", ErrProductNotFound)
	}

	var imgURL string
	if len(raw.Images) > 0 {
		imgURL = raw.Images[0]
	}

	currentPrice := int(raw.Price) * 10

	return &Product{
		Source:       "demo",
		ProductCode:  fmt.Sprintf("%d", raw.ID),
		TargetURL:    targetURL,
		Name:         raw.Title,
		OriginPrice:  currentPrice + 100,
		CurrentPrice: currentPrice,
		ImageURL:     imgURL,
	}, nil
}
