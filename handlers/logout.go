package handlers

import (
	"database/sql"
	"literary-lions/cookiejar"
	"net/http"
)

// LogoutUser handles user logout by clearing the session from the database and removing the session cookie
func LogoutUser(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		// Get authenticated user ID from context
		userID, ok := cookiejar.GetUserIDFromContext(r)
		if ok {
			// Remove session from database
			_, err := db.Exec("DELETE FROM sessions WHERE user_id = ?", userID)
			if err != nil {
				renderError(w, "Failed to clear session")
				return
			}
		}

		// Remove the session cookie
		cookiejar.ClearSessionCookie(w)

		// Redirect to homepage
		http.Redirect(w, r, "/", http.StatusFound)
	}
}