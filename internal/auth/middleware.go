package auth

import (
	"context"
	"net/http"
	"strings"
)

type Middleware struct {
	tokens *TokenManager
}

type userIDKey struct{}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDKey{}).(int64)
	return userID, ok
}

func NewMiddleware(tokens *TokenManager) *Middleware {
	return &Middleware{
		tokens: tokens,
	}
}

func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")

		if !strings.HasPrefix(header, "Bearer ") {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(header, "Bearer ")

		userID, err := m.tokens.Parse(token)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey{}, userID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
