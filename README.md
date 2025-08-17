# OTP Auth Service (Go)

OTP-based login/registration with user management. Choose **in-memory** (default) or **Postgres**.

## Run locally

```bash
go run ./cmd/server
# Swagger: http://localhost:8080/swagger/index.html
```
To regenerate Swagger locally (optional):
```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/server/main.go -o docs
```

## Docker

```bash
docker compose up --build
# App: http://localhost:8080
# Swagger: http://localhost:8080/swagger/index.html
```

### Choose DB
- In-memory (default): `DB_TYPE=memory`
- Postgres: `DB_TYPE=postgres` and set `DATABASE_DSN`

Example with Postgres:
```bash
DB_TYPE=postgres docker compose up --build
```

## API

- `POST /auth/request-otp` → `{ "phone": "string" }`
- `POST /auth/verify-otp` → `{ "phone": "string", "otp": "123456" }` → `{ "token": "JWT" }`
- `GET /users` (JWT) → `?page=1&page_size=10&search=+123`
- `GET /users/{id}` (JWT)

## Rate limiting & OTP
- Max **3** OTP requests in **10 minutes** per phone (env: `OTP_REQUEST_LIMIT`, `OTP_REQUEST_WINDOW_MINUTES`)
- OTP expiry **2 minutes** (env: `OTP_EXPIRY_MINUTES`)

## JWT
Set `JWT_SECRET` (default `dev-secret-change-me`), expires in `JWT_EXPIRY_HOURS` (default 24h).
