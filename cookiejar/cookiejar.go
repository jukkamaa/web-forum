package cookiejar

import (
	"context"
	"database/sql"
	"log"
	"net/http"
)

const (
	SessionCookieName = "session_token"
	// Context keys for storing user data
	userIDKey   = "user_id"
	userDataKey = "user"
)

// User represents the user data stored in the context
type User struct {
	ID             int
	Username       string
	ProfilePicture string
}

// CookieJar is a middleware that checks for a session token and attaches user data to the request context
func CookieJar(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get session token from cookie
			cookie, err := r.Cookie(SessionCookieName)
			if err != nil {
				// No session cookie, proceed without user data
				next.ServeHTTP(w, r)
				return
			}

			sessionToken := cookie.Value
			var userID int
			// Query the sessions table to get user_id
			err = db.QueryRow("SELECT user_id FROM sessions WHERE session_token = ?", sessionToken).Scan(&userID)
			if err != nil {
				log.Printf("Invalid session token: %v", err)
				next.ServeHTTP(w, r)
				return
			}

			// Load full user data
			var username, profilePicture string
			err = db.QueryRow("SELECT username, profile_picture FROM users WHERE id = ?", userID).
				Scan(&username, &profilePicture)
			if err != nil {
				log.Printf("Failed to load user data for user_id %d: %v", userID, err)
				next.ServeHTTP(w, r)
				return
			}

			// Create user struct
			user := User{
				ID:             userID,
				Username:       username,
				ProfilePicture: profilePicture,
			}

			// Add user data to request context
			ctx := context.WithValue(r.Context(), userIDKey, userID)
			ctx = context.WithValue(ctx, userDataKey, user)

			// Create new request with updated context
			r = r.WithContext(ctx)

			// Call the next handler
			next.ServeHTTP(w, r)
		})
	}
}

// SetSessionCookie adds a session_token cookie
func SetSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   3600, // 1 hour
		Secure:   false,
		HttpOnly: true,
	})
}

// ClearSessionCookie removes the session_token cookie
func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1, // Expire immediately
		Secure:   false,
		HttpOnly: true,
	})
}

// GetUserFromContext retrieves the user data from the request context
func GetUserFromContext(r *http.Request) (User, bool) {
	user, ok := r.Context().Value(userDataKey).(User)
	return user, ok
}

// GetUserIDFromContext retrieves the user ID from the request context
func GetUserIDFromContext(r *http.Request) (int, bool) {
	userID, ok := r.Context().Value(userIDKey).(int)
	return userID, ok
}