# Go PriceTracker

A lightweight, multi-user product price tracker built with Go, PostgreSQL, and a Vanilla JS frontend.

> **Note:** For this public portfolio repository, the upstream store scraper is replaced with a mock adapter (`fetcher.go`) using DummyJSON while keeping the core business logic, database schema, and API contracts intact.

## Features

- **Multi-User Isolation:** Separates tracked watchlists per user via `X-API-Key` authentication.
- **Deduplicated Cron Checks:** Groups identical products across users so each unique item is fetched only once per check cycle, with jittered intervals between requests.
- **Automatic Delisting Detection:** Distinguishes permanent `404` / missing products from transient upstream errors (`5xx` or timeouts). Delisted items are marked `is_delisted = true`, skipped in subsequent cron runs, and dimmed with a badge in the UI.
- **Optional LINE Push Alerts:** Sends real-time price-drop notifications via the LINE Messaging API when configured (automatically disabled if omitted).

## Quick Start

Ensure Docker and Docker Compose are installed:

```bash
docker compose up --build
```

1. Open `http://localhost:8080` in your browser.
2. Enter a demo API key: `demo-key` (or `guest-key` to test user isolation).
3. Track a sample product URL, e.g., `https://dummyjson.com/products/1`.

## Environment Variables

| Variable | Required | Example | Description |
| :--- | :---: | :--- | :--- |
| `DATABASE_URL` | Yes | `postgres://postgres:password@db:5432/pricetracker?sslmode=disable` | PostgreSQL connection string |
| `USER_KEYS` | Yes | `demo-key:demo_user,guest-key:guest_user` | Comma-separated `api_key:owner` pairs |
| `CRON_SECRET` | Yes | `demo-cron-secret` | Secret token for `X-Cron-Secret` header |
| `PORT` | No | `8080` | HTTP server listen port (default `8080`) |
| `LINE_CHANNEL_ACCESS_TOKEN` | No | `your-line-channel-access-token` | LINE Messaging API channel access token |
| `LINE_OWNER_USERS` | No | `demo_user:Uxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx` | Comma-separated `owner:line_user_id` mappings |

## API Endpoints

| Method | Endpoint | Auth Header | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/track` | `X-API-Key` | Track or update a product by URL |
| `GET` | `/api/list` | `X-API-Key` | List user's tracked items (active price drops first, delisted last) |
| `DELETE` | `/api/products/{source}/{code}` | `X-API-Key` | Remove a tracked product |
| `POST` | `/api/cron/check` | `X-Cron-Secret` | Trigger price check across all active unique items |

### Trigger Price Check Example

```bash
curl -X POST http://localhost:8080/api/cron/check \
  -H "X-Cron-Secret: demo-cron-secret"
```