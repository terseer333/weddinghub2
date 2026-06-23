package api

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"weddinghub/backend/internal/domain"
	"weddinghub/backend/internal/health"
	"weddinghub/backend/internal/store"
)

type API struct {
	store  *store.Store
	logger *slog.Logger
}

func New(st *store.Store, logger *slog.Logger) http.Handler {
	api := &API{store: st, logger: logger}
	mux := http.NewServeMux()

	mux.Handle("/healthz", health.Handler())
	mux.HandleFunc("POST /api/auth/register", api.register)
	mux.HandleFunc("POST /api/auth/login", api.login)
	mux.HandleFunc("POST /api/auth/reset-password", api.resetPassword)
	mux.HandleFunc("GET /api/me", api.requireAuth(api.me))
	mux.HandleFunc("GET /api/profile", api.requireAuth(api.profile))
	mux.HandleFunc("PUT /api/profile", api.requireAuth(api.updateProfile))
	mux.HandleFunc("GET /api/dashboard", api.requireAuth(api.dashboard))
	mux.HandleFunc("GET /api/guests", api.requireAuth(api.listGuests))
	mux.HandleFunc("POST /api/guests", api.requireAuth(api.createGuest))
	mux.HandleFunc("GET /api/guests/export.csv", api.requireAuth(api.exportGuests))
	mux.HandleFunc("PUT /api/guests/{id}", api.requireAuth(api.updateGuest))
	mux.HandleFunc("DELETE /api/guests/{id}", api.requireAuth(api.deleteGuest))
	mux.HandleFunc("POST /api/rsvps", api.submitRSVP)
	mux.HandleFunc("GET /api/analytics", api.requireAuth(api.analytics))
	mux.HandleFunc("GET /api/gallery", api.requireAuth(api.gallery))
	mux.HandleFunc("POST /api/gallery", api.requireAuth(api.createPhoto))
	mux.HandleFunc("GET /api/invitations/templates", api.requireAuth(api.templates))
	mux.HandleFunc("GET /api/wedding-site", api.weddingSite)

	return api.cors(api.logging(mux))
}

func (api *API) register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FullName string      `json:"full_name"`
		Email    string      `json:"email"`
		Password string      `json:"password"`
		Role     domain.Role `json:"role"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.FullName == "" || req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "full_name, email, and password are required")
		return
	}
	if req.Role == "" {
		req.Role = domain.RoleBride
	}

	user, token := api.store.Register(req.FullName, req.Email, req.Password, req.Role)
	if token == "" {
		writeError(w, http.StatusConflict, "account already exists")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": user, "token": token})
}

func (api *API) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	user, token, err := api.store.Login(req.Email, req.Password)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user, "token": token})
}

func (api *API) resetPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Email) == "" {
		writeError(w, http.StatusBadRequest, "email is required")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{
		"message": "If this email exists, reset instructions will be sent.",
	})
}

func (api *API) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"user": userFromContext(r)})
}

func (api *API) profile(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"user":    userFromContext(r),
		"wedding": api.store.Wedding(),
	})
}

func (api *API) updateProfile(w http.ResponseWriter, r *http.Request) {
	var req domain.Wedding
	if !decodeJSON(w, r, &req) {
		return
	}
	current := api.store.Wedding()
	if req.CoupleNames == "" {
		req.CoupleNames = current.CoupleNames
	}
	if req.PartnerOne == "" {
		req.PartnerOne = current.PartnerOne
	}
	if req.PartnerTwo == "" {
		req.PartnerTwo = current.PartnerTwo
	}
	if req.Email == "" {
		req.Email = current.Email
	}
	if req.Date.IsZero() {
		req.Date = current.Date
	}
	if req.Venue == "" {
		req.Venue = current.Venue
	}
	if req.GuestCap == 0 {
		req.GuestCap = current.GuestCap
	}
	if req.Subscription == "" {
		req.Subscription = current.Subscription
	}
	if req.WebsiteTemplate == "" {
		req.WebsiteTemplate = current.WebsiteTemplate
	}
	writeJSON(w, http.StatusOK, api.store.UpdateWedding(req))
}

func (api *API) dashboard(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, api.store.Dashboard())
}

func (api *API) listGuests(w http.ResponseWriter, r *http.Request) {
	guests := api.store.Guests()
	group := strings.ToLower(r.URL.Query().Get("group"))
	status := strings.ToLower(r.URL.Query().Get("status"))
	search := strings.ToLower(r.URL.Query().Get("search"))

	filtered := guests[:0]
	for _, guest := range guests {
		if group != "" && strings.ToLower(guest.Group) != group {
			continue
		}
		if status != "" && string(guest.Status) != status {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(guest.Name+" "+guest.Email), search) {
			continue
		}
		filtered = append(filtered, guest)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"guests": filtered,
		"stats":  api.store.GuestStats(),
	})
}

func (api *API) createGuest(w http.ResponseWriter, r *http.Request) {
	var req domain.Guest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Name == "" || req.Email == "" {
		writeError(w, http.StatusBadRequest, "name and email are required")
		return
	}
	writeJSON(w, http.StatusCreated, api.store.CreateGuest(req))
}

func (api *API) updateGuest(w http.ResponseWriter, r *http.Request) {
	var req domain.Guest
	if !decodeJSON(w, r, &req) {
		return
	}
	guest, err := api.store.UpdateGuest(r.PathValue("id"), req)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "guest not found")
		return
	}
	writeJSON(w, http.StatusOK, guest)
}

func (api *API) deleteGuest(w http.ResponseWriter, r *http.Request) {
	if err := api.store.DeleteGuest(r.PathValue("id")); errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "guest not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (api *API) exportGuests(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", `attachment; filename="weddinghub-guests.csv"`)

	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"name", "email", "group", "rsvp_status", "meal_choice", "party_size"})
	for _, guest := range api.store.Guests() {
		_ = writer.Write([]string{guest.Name, guest.Email, guest.Group, string(guest.Status), guest.MealChoice, strconv.Itoa(guest.PartySize)})
	}
	writer.Flush()
}

func (api *API) submitRSVP(w http.ResponseWriter, r *http.Request) {
	var req domain.RSVPSubmission
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Name == "" || req.Email == "" {
		writeError(w, http.StatusBadRequest, "name and email are required")
		return
	}
	writeJSON(w, http.StatusCreated, api.store.SubmitRSVP(req))
}

func (api *API) analytics(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, api.store.Analytics())
}

func (api *API) gallery(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"photos": api.store.Photos()})
}

func (api *API) createPhoto(w http.ResponseWriter, r *http.Request) {
	var req domain.GalleryPhoto
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Title == "" || req.URL == "" {
		writeError(w, http.StatusBadRequest, "title and url are required")
		return
	}
	writeJSON(w, http.StatusCreated, api.store.CreatePhoto(req))
}

func (api *API) templates(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"templates": api.store.Templates()})
}

func (api *API) weddingSite(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"wedding":   api.store.Wedding(),
		"gallery":   api.store.Photos(),
		"templates": api.store.Templates(),
	})
}

func (api *API) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if token == "" {
			writeError(w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		user, err := api.store.UserByToken(token)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid bearer token")
			return
		}
		next(w, requestWithUser(r, user))
	}
}

func (api *API) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		api.logger.Info("http request", "method", r.Method, "path", r.URL.Path)
	})
}

func (api *API) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
