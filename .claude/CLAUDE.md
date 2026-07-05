# InvestInsight — Monorepo

Investment insight platform: crypto, gold (gram), and stock market (BIST) sections with buy/hold/sell insights, plus a personal portfolio tracker where users log their holdings (grams of gold/silver, crypto amounts, stock lots) and track total value.

## Repo Layout

```
/backend        → Go Fiber REST API (layered architecture)
/frontend       → React 18 + TypeScript + Vite + Tailwind
/docker-compose.yml
/Makefile       → make dev, make backend, make frontend, make test
```

## Backend (`/backend`) — Go Fiber, Layered Architecture

**Strict layering. Dependencies flow one way: controller → service → repository → models. Never skip a layer, never import upward.**

```
cmd/api/main.go           → entrypoint, wiring only
internal/
  config/                 → env config (envconfig or viper)
  models/                 → GORM entities + domain types
  dto/                    → request/response structs, validation tags
  repository/             → DB access only, interface + implementation
  service/                → business logic, interface + implementation
  controller/             → Fiber handlers; parse/validate → call service → respond
  middleware/             → JWT auth, logging, recover, CORS, rate limit
  router/                 → route registration, grouped by resource
  pkg/                    → jwt utils, password hashing, apperrors, response helpers
migrations/               → golang-migrate SQL files
```

### Backend Rules
- Go 1.22+, Fiber v2, GORM, PostgreSQL. Validation with go-playground/validator.
- Every repository and service is defined as an **interface** and injected via constructor (manual DI in main.go). This keeps layers testable.
- Standard API response envelope for ALL endpoints:
  ```json
  { "success": true, "data": {...}, "error": null }
  { "success": false, "data": null, "error": { "code": "USER_NOT_FOUND", "message": "..." } }
  ```
- Errors: central `apperrors` package with typed errors; a single Fiber error handler maps them to HTTP status codes. Controllers never write status codes ad hoc.
- Auth: access token (JWT, 15 min) + refresh token (7 days, httpOnly cookie). Endpoints: `POST /api/v1/auth/register`, `/login`, `/refresh`, `/logout`. Passwords hashed with bcrypt.
- Money/amounts: store as `decimal` (shopspring/decimal), never float64.
- All routes under `/api/v1`. Protected routes use the JWT middleware.
- Table names snake_case, JSON fields camelCase.

### Domain
- `users` — id, email (unique), password_hash, first_name, last_name, timestamps
- `assets` — seeded catalog: type (crypto | gold | silver | stock), symbol (BTC, ETH, GRAM_GOLD, GRAM_SILVER, THYAO…), name, unit (gram | piece | lot)
- `holdings` — user_id, asset_id, amount (decimal), avg_buy_price (decimal), currency, timestamps. One user has many holdings.
- `insights` — asset_id, recommendation (buy | hold | sell), rationale (text), confidence (0-100), created_at. Served per section (crypto/gold/stock).
- Prices: fetched from external APIs (start with a mock `PriceProvider` interface + static provider; real providers later). Cache prices in-memory with TTL.

## Frontend (`/frontend`) — mirror of cyber-sec-frontend structure

```
src/
  components/     → grouped by feature: AuthComponents/, CommonComponents/,
                    DashboardComponents/, PortfolioComponents/, InsightComponents/
                    (each component in its own folder with index.tsx)
  context/        → AuthProvider, PortfolioProvider
  hooks/          → useAuth, useRefreshToken, useAxiosPrivate, useInput, useToggle, useLocalStorage
  layouts/        → AuthLayout (login/register), MainLayout (sidebar + content)
  services/       → api.ts (axios instance, baseURL from env, interceptors)
  views/          → Login, Register, Home (market overview), Crypto, Gold, Stocks,
                    Portfolio (my holdings CRUD), Profile, NotFound, Unauthorized
  App.tsx         → routes with RequireAuth + PersistLogin wrappers
```

### Frontend Rules
- React 18 + TypeScript strict, Vite, Tailwind, react-router-dom v6, axios.
- Auth flow identical to cyber-sec-frontend: access token in memory (context), refresh token in httpOnly cookie; `PersistLogin` refreshes on reload; `useAxiosPrivate` attaches Bearer header and retries once on 401.
- No `any`. All API responses typed against the backend envelope.
- Recharts for portfolio distribution (pie) and price history (line).
- Toasts via react-hot-toast. Dark theme, Tailwind config with a small custom palette.

## Commands

```
make dev          → docker compose up (postgres) + backend (air) + frontend (vite)
make test         → go test ./... && cd frontend && npm run test
make migrate-up   → run migrations
make lint         → golangci-lint run && npm run lint
```

## Working Agreements (for Claude Code)
- Work in small vertical slices; after each slice, run `make lint` and `make test` and fix failures before moving on.
- Never put business logic in controllers or repositories.
- When adding an endpoint: dto → repository (if needed) → service → controller → router → frontend service/hook → view. Update this file if conventions change.
- Write table-driven tests for services; mock repositories via interfaces.
- Do not commit secrets; use `.env.example` for both apps.
