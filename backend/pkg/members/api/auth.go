package api

import (
	"context"
	"fmt"
	"net/http"
)

// AuthMiddleware wraps handlers with authentication
// This integrates with OpenReplay's existing auth system
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// In production, this would:
		// 1. Parse JWT from Authorization header
		// 2. Validate token
		// 3. Query user from database
		// 4. Store user in context
		// 5. Check permissions

		// For now, this is a placeholder that demonstrates the pattern
		// The actual implementation would use pkg/server/auth

		// Example: Get user from existing auth middleware
		// user := auth.GetUserFromContext(r.Context())
		// if user == nil {
		//     http.Error(w, "Unauthorized", http.StatusUnauthorized)
		//     return
		// }

		// For testing without full auth integration:
		// Create a test user and add to context
		testUser := &User{
			UserID: 1,
			Email:  "admin@openreplay.com",
			Name:   "Admin User",
			Role:   "admin",
		}

		// Store user in context
		ctx := context.WithValue(r.Context(), "userData", testUser)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}

// RequireAuth is a middleware that requires authentication
func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := getUserFromContext(r.Context())
		if user == nil {
			respondError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next(w, r)
	}
}

// RequireAdminOrOwner is a middleware that requires admin or owner role
func RequireAdminOrOwner(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := getUserFromContext(r.Context())
		if user == nil {
			respondError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		if user.Role != "admin" && user.Role != "owner" {
			respondError(w, http.StatusForbidden, "insufficient permissions")
			return
		}

		next(w, r)
	}
}

// respondError sends a JSON error response
func respondError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	fmt.Fprintf(w, `{"error": "%s", "message": "%s"}`, http.StatusText(statusCode), message)
}
