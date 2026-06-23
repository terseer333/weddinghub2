# WeddingHub Backend

The backend is a Go module organized around standard Go project conventions.

## Layout

- `cmd/api/` - application entry point for the HTTP API.
- `internal/` - private application packages.
- `internal/config/` - environment-driven configuration.
- `internal/httpserver/` - HTTP server wiring and middleware.
- `internal/health/` - health check endpoint.

## Development

```sh
go run ./cmd/api
```

The API listens on `:8080` by default. Override it with:

```sh
HTTP_ADDR=:3000 go run ./cmd/api
```

Health check:

```sh
curl http://localhost:8080/healthz
```

## Demo Account

```text
email: sarahandjames@forever.com
password: weddinghub-demo
```

Use the returned token as `Authorization: Bearer <token>` for protected endpoints.

## API Flow

- `POST /api/auth/register` - create an account from the create-account page.
- `POST /api/auth/login` - sign in and receive a bearer token.
- `POST /api/auth/reset-password` - accept a password-reset request.
- `GET /api/me` - current authenticated user.
- `GET /api/profile` and `PUT /api/profile` - settings/profile and wedding details.
- `GET /api/dashboard` - dashboard summary, tasks, guest stats, and active template.
- `GET /api/guests` and `POST /api/guests` - guest list management.
- `PUT /api/guests/{id}` and `DELETE /api/guests/{id}` - guest editing.
- `GET /api/guests/export.csv` - guest CSV export.
- `POST /api/rsvps` - public RSVP form submission.
- `GET /api/analytics` - analytics page data.
- `GET /api/gallery` and `POST /api/gallery` - gallery management.
- `GET /api/invitations/templates` - invitation/stationery templates.
- `GET /api/wedding-site` - public wedding website/template data.
