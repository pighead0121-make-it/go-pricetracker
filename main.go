package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		slog.Error("DATABASE_URL is required")
		os.Exit(1)
	}

	keyToOwner, err := parseUserKeys(os.Getenv("USER_KEYS"))
	if err != nil || len(keyToOwner) == 0 {
		slog.Error("valid USER_KEYS is required", "err", err)
		os.Exit(1)
	}

	cronSecret := os.Getenv("CRON_SECRET")
	if cronSecret == "" {
		slog.Error("CRON_SECRET is required")
		os.Exit(1)
	}

	ctx := context.Background()
	repo, err := NewPostgresRepo(ctx, dbURL)
	if err != nil {
		slog.Error("init database failed", "err", err)
		os.Exit(1)
	}
	defer repo.Close()

	httpClient := &http.Client{Timeout: 10 * time.Second}
	fetcher := NewFetcher(httpClient)

	var notifier PriceNotifier
	lineToken := strings.TrimSpace(os.Getenv("LINE_CHANNEL_ACCESS_TOKEN"))
	lineUsersRaw := strings.TrimSpace(os.Getenv("LINE_OWNER_USERS"))
	if lineToken != "" && lineUsersRaw != "" {
		ownerToLineUser, err := parseUserKeys(lineUsersRaw)
		if err != nil {
			slog.Error("invalid LINE_OWNER_USERS format", "err", err)
			os.Exit(1)
		}
		notifier = NewLineNotifier(httpClient, lineToken, ownerToLineUser)
		slog.Info("LINE notification enabled", "mapped_owners", len(ownerToLineUser))
	} else {
		slog.Info("LINE notification disabled (optional env vars not set)")
	}

	trackerSvc := NewTrackerService(fetcher, repo, notifier)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := NewAPIServer(":"+port, keyToOwner, cronSecret, trackerSvc)
	if err := server.Run(); err != nil {
		slog.Error("Server shutdown", "err", err)
		os.Exit(1)
	}
}

func parseUserKeys(raw string) (map[string]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("empty string")
	}
	keyToOwner := make(map[string]string)
	for _, pair := range strings.Split(raw, ",") {
		parts := strings.SplitN(strings.TrimSpace(pair), ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid pair format")
		}
		key := strings.TrimSpace(parts[0])
		owner := strings.TrimSpace(parts[1])
		if key == "" || owner == "" {
			return nil, fmt.Errorf("key or owner cannot be empty")
		}
		keyToOwner[key] = owner
	}
	return keyToOwner, nil
}
