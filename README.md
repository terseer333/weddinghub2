# WeddingHub Luxury Wedding Builder

WeddingHub workspace with a static frontend and a Go backend.

## Folder Layout

- `frontend/` - static HTML pages and CSS.
- `backend/` - Go backend module following standard Go project layout.

Frontend pages are standalone HTML files in `frontend/pages/` and link to matching CSS files in `frontend/assets/css/`.

## Backend

The Go backend lives in `backend/`.

```sh
cd backend
go run ./cmd/api
```

The API starts on `:8080` by default and exposes `GET /healthz`.

## Quick Open

- Project entry: `index.html`
- Landing page: `frontend/pages/luxury-landing-page.html`
- Dashboard: `frontend/pages/dashboard.html`
- Guest list: `frontend/pages/guest-list-manager.html`
- RSVP form: `frontend/pages/rsvp-form.html`
- Wedding template: `frontend/pages/sarah-james-wedding.html`
