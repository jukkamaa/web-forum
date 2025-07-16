package handlers

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"literary-lions/cookiejar"

	"github.com/google/uuid"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Define a struct to hold data for the register page
type RegisterPageData struct {
	Title      string
	IsLoggedIn bool
	Username   string
	Email      string
	Error      string
}

func ShowRegisterUserPage(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", RegisterPageData{})
}

func RegisterUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		email := strings.TrimSpace(c.PostForm("email"))
		username := strings.TrimSpace(c.PostForm("username"))
		password := c.PostForm("password")

		if email == "" || username == "" || password == "" {
			c.HTML(http.StatusBadRequest, "register.html", RegisterPageData{
				Error:    "All fields are required.",
				Email:    email,
				Username: username,
			})
			return
		}

		// Check for duplicates
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM users WHERE email = ? OR username = ?", email, username).Scan(&count)
		if err != nil {
			c.HTML(http.StatusInternalServerError, "register.html", RegisterPageData{
				Error:    "Database error. Please try again.",
				Email:    email,
				Username: username,
			})
			return
		}
		if count > 0 {
			c.HTML(http.StatusConflict, "register.html", RegisterPageData{
				Error:    "Email or username already in use.",
				Email:    email,
				Username: username,
			})
			return
		}

		// Hash password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			c.HTML(http.StatusInternalServerError, "register.html", RegisterPageData{
				Error:    "Could not hash password. Please try again.",
				Email:    email,
				Username: username,
			})
			return
		}

		// Insert user into database
		result, err := db.Exec("INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)",
			email, username, hashedPassword)
		if err != nil {
			c.HTML(http.StatusInternalServerError, "register.html", RegisterPageData{
				Error:    "Failed to create user. Please try again.",
				Email:    email,
				Username: username,
			})
			return
		}

		userID, _ := result.LastInsertId()

		// Create session token
		sessionToken := uuid.NewString()

		// Store session in DB
		_, err = db.Exec("INSERT INTO sessions (user_id, session_token, created_at) VALUES (?, ?, ?)",
			userID, sessionToken, time.Now())
		if err != nil {
			c.HTML(http.StatusInternalServerError, "register.html", RegisterPageData{
				Error:    "Failed to create session. Please try again.",
				Email:    email,
				Username: username,
			})
			return
		}

		// Set session cookie using your cookiejar
		cookiejar.SetSessionCookie(c, sessionToken)

		// Redirect to logged-in page
		c.Redirect(http.StatusFound, "/profile/edit")
	}
}

// This function is a placeholder for the registration logic.
// It will handle user registration, including password hashing,
// session management, and CSRF token generation.

// 1. Collecting user input (username, password, etc.)
// 2. Validating the input
// 3. Hashing the password here var	hashedPassword	generating a hash
// 4. Creating a new user record in the database
// 5. Generating a session token and CSRF token
