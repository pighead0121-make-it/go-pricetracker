# Go PriceTracker

A lightweight, multi-user product price tracker built with Go, PostgreSQL, and a Vanilla JS frontend.

> **Note:** For this public portfolio repository, the upstream store scraper is replaced with a mock adapter (`fetcher.go`) using DummyJSON while keeping the core business logic, database schema, and API contracts intact.

## Quick Start

Ensure Docker and Docker Compose are installed:

```bash
docker compose up --build
```

1. Open `http://localhost:8080` in browser.
2. Enter a demo API key: `demo-key` (or `guest-key` to test user isolation).
3. Track a sample product URL, e.g., `https://dummyjson.com/products/1`.

## API Endpoints

| Method | Endpoint | Auth Header | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/track` | `X-API-Key` | Track or update a product by URL |
| `GET` | `/api/list` | `X-API-Key` | List user's tracked items (price drops first) |
| `DELETE` | `/api/products/{source}/{code}` | `X-API-Key` | Remove a tracked product |
| `POST` | `/api/cron/check` | `X-Cron-Secret` | Trigger price check across all unique items |

### Trigger Price Check Example

```bash
curl -X POST http://localhost:8080/api/cron/check \
  -H "X-Cron-Secret: demo-cron-secret"
```
