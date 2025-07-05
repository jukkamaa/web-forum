package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"literary-lions/cookiejar"

	"github.com/google/uuid"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func ShowRegisterUserPage(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", nil)
}

func RegisterUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		email := strings.TrimSpace(c.PostForm("email"))
		username := strings.TrimSpace(c.PostForm("username"))
		password := c.PostForm("password")

		if email == "" || username == "" || password == "" {
			c.String(http.StatusBadRequest, "All fields are required.")
			return
		}

		// Check for duplicates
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

		// Hash password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			c.String(http.StatusInternalServerError, "Could not hash password.")
			return
		}

		// Handle optional profile picture upload
		var profilePicturePath string = "/assets/profiles/default_icon.png" // Default image

		file, err := c.FormFile("profile_picture")
		if err == nil && file != nil {
			// File was uploaded
			fileExt := filepath.Ext(file.Filename)
			fileName := fmt.Sprintf("%s%s", username, fileExt)
			uploadPath := fmt.Sprintf("./Frontend/assets/profiles/%s", fileName)

			// Save the file
			if err := c.SaveUploadedFile(file, uploadPath); err == nil {
				profilePicturePath = fmt.Sprintf("/assets/profiles/%s", fileName)
			}
			// If save fails, we'll use default image
		}

		// Insert user into database (add profile_picture column)
		result, err := db.Exec("INSERT INTO users (email, username, password_hash, profile_picture) VALUES (?, ?, ?, ?)",
			email, username, hashedPassword, profilePicturePath)
		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to create user.")
			return
		}

		userID, _ := result.LastInsertId()

		// Create session token
		sessionToken := uuid.NewString()

		// Store session in DB
		_, err = db.Exec("INSERT INTO sessions (user_id, session_token, created_at) VALUES (?, ?, ?)",
			userID, sessionToken, time.Now())
		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to create session.")
			return
		}

		// Set session cookie using your cookiejar
		cookiejar.SetSessionCookie(c, sessionToken)

		// Redirect to logged-in page
		c.Redirect(http.StatusFound, "/notes")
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
