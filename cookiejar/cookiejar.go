package cookiejar

import (
	"database/sql"
	"log"

	"github.com/gin-gonic/gin"
)

const (
	SessionCookieName = "session_token"
)

func CookieJar(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if sessionToken, err := c.Cookie(SessionCookieName); err == nil {
			var userID int
			err := db.QueryRow("SELECT user_id FROM sessions WHERE session_token = ?", sessionToken).Scan(&userID)
			if err == nil {
				c.Set("user_id", userID)

				// load full user data
				var username, profilePicture, bio string
				err := db.QueryRow("SELECT username, profile_picture, bio FROM users WHERE id = ?", userID).
					Scan(&username, &profilePicture, &bio)
				if err == nil {
					c.Set("user", gin.H{
						"id":              userID,
						"username":        username,
						"profile_picture": profilePicture,
						"bio":             bio,
					})
				}
			} else {
				log.Printf("Invalid session token: %v", err)
			}
		}
		c.Next()
	}
}

// SetSessionCookie adds session_token cookie
func SetSessionCookie(c *gin.Context, token string) {
	c.SetCookie(SessionCookieName, token, 3600, "/", "", false, true) // 1 hour
}

// ClearSessionCookie removes session_token cookie
func ClearSessionCookie(c *gin.Context) {
	c.SetCookie(SessionCookieName, "", -1, "/", "", false, true)
}
