package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type Login struct {
	HashingPassword string
	SessionToken    string
	CSRFToken       string
}

func ShowRegisterUserPage(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", nil)
}

func RegisterUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Get form input
		email := strings.TrimSpace(c.PostForm("email"))
		username := strings.TrimSpace(c.PostForm("username"))
		password := c.PostForm("password")

		if email == "" || username == "" || password == "" {
			c.String(http.StatusBadRequest, "All fields are required.")
			return
		}

		// 2. Check if user exists
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM users WHERE email = ? OR username = ?", email, username).Scan(&count)
		if err != nil {
			c.String(http.StatusInternalServerError, "Database error.")
			return
		}
		if count > 0 {
			c.String(http.StatusConflict, "Email or username already in use.")
			return
		}

		// 3. Hash password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			c.String(http.StatusInternalServerError, "Could not hash password.")
			return
		}

		// 4. Insert user
		_, err = db.Exec("INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)", email, username, hashedPassword)
		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to create user.")
			return
		}

		// Redirect to home
		c.Redirect(http.StatusFound, "/")
	}
}

// This function is a placeholder for the registration logic.
// It will handle user registration, including password hashing,
// session management, and CSRF token generation.

// 1. Collecting user input (username, password, etc.)
// 2. Validating the input
// 3. Hashing the password
// 4. Creating a new user record in the database
// 5. Generating a session token and CSRF token
