package api

import (
	"context"
	"net/http"

	"weddinghub/backend/internal/domain"
)

type userContextKey struct{}

func requestWithUser(r *http.Request, user domain.User) *http.Request {
	ctx := context.WithValue(r.Context(), userContextKey{}, user)
	return r.WithContext(ctx)
}

func userFromContext(r *http.Request) domain.User {
	user, _ := r.Context().Value(userContextKey{}).(domain.User)
	return user
}
