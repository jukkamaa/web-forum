package handlers

import (
	"net/http"

	"database/sql"
	"literary-lions/cookiejar"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Define a struct to hold data for the login page
type LoginPageData struct {
	Title      string
	IsLoggedIn bool
	Username   string
	Error      string
}

func ShowLoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

func LoginUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.PostForm("username")
		email := c.PostForm("email")
		password := c.PostForm("password")

		var userID int
		var passwordHash string

		// Lookup user by username or email
		err := db.QueryRow(`SELECT id, password_hash FROM users WHERE username = ? OR email = ?`, username, email).
			Scan(&userID, &passwordHash)
		if err != nil {
			c.HTML(http.StatusUnauthorized, "login.html", LoginPageData{Error: "Invalid username or password"})
			return
		}

		// Check password
		if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
			c.HTML(http.StatusUnauthorized, "login.html", LoginPageData{Error: "Invalid username or password"})
			return
		}

		// Create session
		sessionToken := uuid.NewString()
		_, err = db.Exec("INSERT INTO sessions (user_id, session_token, created_at) VALUES (?, ?, ?)",
			userID, sessionToken, time.Now())
		if err != nil {
			c.HTML(http.StatusInternalServerError, "login.html", LoginPageData{Error: "Could not create session"})
			return
		}

		// Set session cookie
		cookiejar.SetSessionCookie(c, sessionToken)

		c.Redirect(http.StatusSeeOther, "/")
	}
}

// passwordHash	is read a hash from DB
