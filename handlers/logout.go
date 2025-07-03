package handlers

import (
	"database/sql"
	"net/http"

	"literary-lions/cookiejar"

	"github.com/gin-gonic/gin"
)

func LogoutUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the session token from context
		sessionTokenAny, exists := c.Get(cookiejar.SessionCookieName)
		if !exists {
			// No session found, just redirect
			c.Redirect(http.StatusFound, "/login")
			return
		}

		sessionToken := sessionTokenAny.(string)

		// Remove session from DB
		_, err := db.Exec("DELETE FROM sessions WHERE session_token = ?", sessionToken)
		if err != nil {
			// Log the error, but don't block logout
			c.String(http.StatusInternalServerError, "Failed to clear session.")
			return
		}

		// Remove the session cookie
		cookiejar.ClearSessionCookie(c)

		// Redirect to login page
		c.Redirect(http.StatusFound, "/login")
	}
}
