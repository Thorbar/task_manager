package auth

import (
	"context"
	"net/http"
	"strings"
	"task-manager/backend-go/internal/httpx"
)

type contextKey struct{}

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			httpx.Error(w, http.StatusUnauthorized, "invalidToken")
			return
		}
		id, err := ParseToken(parts[1])
		if err != nil {
			httpx.Error(w, http.StatusUnauthorized, "invalidToken")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, id)))
	}
}

func UserIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(contextKey{}).(int)
	return id, ok
}
