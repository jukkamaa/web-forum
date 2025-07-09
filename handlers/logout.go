package handlers

import (
	"database/sql"
	"net/http"
	"fmt"

	"literary-lions/cookiejar"

	"github.com/gin-gonic/gin"
)

func LogoutUser(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Get the session token from cookie
        sessionToken, err := c.Cookie(cookiejar.SessionCookieName)
        if err != nil {
            fmt.Println("LogoutUser: No session cookie:", err)
            // No session cookie, just redirect
            c.Redirect(http.StatusFound, "/login")
            return
        }
        fmt.Println("LogoutUser: Session token:", sessionToken)

        // Remove session from DB
        _, err = db.Exec("DELETE FROM sessions WHERE session_token = ?", sessionToken)
        if err != nil {
            fmt.Println("LogoutUser: Database error:", err)
            c.String(http.StatusInternalServerError, "Failed to clear session.")
            return
        }

        // Remove the session cookie
        cookiejar.ClearSessionCookie(c)

        // Redirect to login page
        c.Redirect(http.StatusFound, "/")
    }
}
