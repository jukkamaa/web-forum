package cookiejar

import (
	"github.com/gin-gonic/gin"
)

const (
	SessionCookieName = "session_token"
)

// CookieJar middleware: extracts session token from cookie and sets in context
func CookieJar() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Look for session_token cookie
		if sessionToken, err := c.Cookie(SessionCookieName); err == nil {
			// Store it in context for other handlers/templates
			c.Set(SessionCookieName, sessionToken)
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
