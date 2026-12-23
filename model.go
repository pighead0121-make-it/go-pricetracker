package main

import "errors"

var (
	ErrInvalidURL      = errors.New("invalid url")
	ErrProductNotFound = errors.New("product not found")
	ErrUpstreamFailed  = errors.New("upstream failed")
)

type Product struct {
	Owner        string `json:"-"`
	Source       string `json:"source"`
	ProductCode  string `json:"product_code"`
	TargetURL    string `json:"target_url"`
	Name         string `json:"name"`
	OriginPrice  int    `json:"origin_price"`
	CurrentPrice int    `json:"current_price"`
	ImageURL     string `json:"image_url"`
	IsDelisted   bool   `json:"is_delisted"`
}
