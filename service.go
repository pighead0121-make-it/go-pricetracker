package main

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"
)

type CheckSummary struct {
	TotalUniqueChecked int `json:"total_unique_checked"`
	PriceDropped       int `json:"price_dropped"`
	Failed             int `json:"failed"`
}

type TrackerService struct {
	fetcher PriceFetcher
	repo    ProductRepository
}

func NewTrackerService(f PriceFetcher, r ProductRepository) *TrackerService {
	return &TrackerService{fetcher: f, repo: r}
}

func (s *TrackerService) TrackNewProduct(ctx context.Context, owner, targetURL string) (*Product, error) {
	product, err := s.fetcher.FetchByURL(ctx, targetURL)
	if err != nil {
		return nil, fmt.Errorf("fetch product: %w", err)
	}
	product.Owner = owner

	if err := s.repo.Upsert(ctx, product); err != nil {
		return nil, fmt.Errorf("save product: %w", err)
	}
	return product, nil
}

func (s *TrackerService) GetUserProducts(ctx context.Context, owner string) ([]Product, error) {
	products, err := s.repo.ListByOwner(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("list user products: %w", err)
	}
	return products, nil
}

func (s *TrackerService) RemoveProduct(ctx context.Context, owner, source, productCode string) error {
	if err := s.repo.Delete(ctx, owner, source, productCode); err != nil {
		return fmt.Errorf("remove product: %w", err)
	}
	return nil
}

func (s *TrackerService) CheckAllPrices(ctx context.Context) (*CheckSummary, error) {
	allRecords, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list all products: %w", err)
	}

	grouped := make(map[string][]Product)
	for _, p := range allRecords {
		key := p.Source + ":" + p.ProductCode
		grouped[key] = append(grouped[key], p)
	}

	summary := &CheckSummary{TotalUniqueChecked: len(grouped)}
	checkedCount := 0

	for _, records := range grouped {
		if err := ctx.Err(); err != nil {
			return summary, fmt.Errorf("check aborted: %w", err)
		}

		sample := records[0]
		latestP, err := s.fetcher.FetchByURL(ctx, sample.TargetURL)
		if err != nil {
			slog.Warn("cron fetch failed", "source", sample.Source, "code", sample.ProductCode, "err", err)
			summary.Failed++
		} else {
			for _, oldRecord := range records {
				if latestP.CurrentPrice < oldRecord.CurrentPrice {
					summary.PriceDropped++
					slog.Info("price dropped!",
						"owner", oldRecord.Owner,
						"source", latestP.Source,
						"code", latestP.ProductCode,
						"name", latestP.Name,
						"old_price", oldRecord.CurrentPrice,
						"new_price", latestP.CurrentPrice,
					)
					// TODO: webhook
				}

				updated := *latestP
				updated.Owner = oldRecord.Owner
				if err := s.repo.Upsert(ctx, &updated); err != nil {
					slog.Warn("cron upsert failed", "owner", oldRecord.Owner, "code", latestP.ProductCode, "err", err)
					summary.Failed++
				}
			}
		}

		checkedCount++
		if checkedCount < len(grouped) {
			delay := time.Duration(1000+rand.IntN(2000)) * time.Millisecond
			select {
			case <-ctx.Done():
				return summary, fmt.Errorf("check aborted during sleep: %w", ctx.Err())
			case <-time.After(delay):
			}
		}
	}
	return summary, nil
}
