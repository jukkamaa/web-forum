package handlers

import (
	"database/sql"
	"literary-lions/cookiejar"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// RegisterPageData holds data for the register page
type RegisterPageData struct {
	Title      string
	IsLoggedIn bool
	Username   string
	Email      string
	Error      string
}

// ShowRegisterUserPage renders the registration page
func ShowRegisterUserPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get authenticated user from context for dynamic rendering
	user := getUserFromSession(r)
	data := RegisterPageData{
		Title:      "Register",
		IsLoggedIn: user != nil,
	}
	if user != nil && user.Username.Valid {
		data.Username = user.Username.String
	}

	tmpl := templates.Lookup("register.html")
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// RegisterUser handles user registration and session creation
func RegisterUser(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		email := strings.TrimSpace(r.FormValue("email"))
		username := strings.TrimSpace(r.FormValue("username"))
		password := r.FormValue("password")

		// Validate input
		if email == "" || username == "" || password == "" {
			tmpl := templates.Lookup("register.html")
			data := RegisterPageData{
				Title:      "Register",
				IsLoggedIn: false,
				Email:      email,
				Username:   username,
				Error:      "All fields are required.",
			}
			if err := tmpl.Execute(w, data); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		// Check for duplicates
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM users WHERE email = ? OR username = ?", email, username).Scan(&count)
		if err != nil {
			tmpl := templates.Lookup("register.html")
			data := RegisterPageData{
				Title:      "Register",
				IsLoggedIn: false,
				Email:      email,
				Username:   username,
				Error:      "Database error. Please try again.",
			}
			if err := tmpl.Execute(w, data); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
		if count > 0 {
			tmpl := templates.Lookup("register.html")
			data := RegisterPageData{
				Title:      "Register",
				IsLoggedIn: false,
				Email:      email,
				Username:   username,
				Error:      "Email or username already in use.",
			}
			if err := tmpl.Execute(w, data); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		// Hash password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			tmpl := templates.Lookup("register.html")
			data := RegisterPageData{
				Title:      "Register",
				IsLoggedIn: false,
				Email:      email,
				Username:   username,
				Error:      "Could not hash password. Please try again.",
			}
			if err := tmpl.Execute(w, data); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		// Insert user into database
		result, err := db.Exec("INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)",
			email, username, hashedPassword)
		if err != nil {
			tmpl := templates.Lookup("register.html")
			data := RegisterPageData{
				Title:      "Register",
				IsLoggedIn: false,
				Email:      email,
				Username:   username,
				Error:      "Failed to create user. Please try again.",
			}
			if err := tmpl.Execute(w, data); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		userID, err := result.LastInsertId()
		if err != nil {
			renderError(w, "Failed to retrieve user ID")
			return
		}

		// Create session token
		sessionToken := uuid.NewString()

		// Store session in database
		_, err = db.Exec("INSERT INTO sessions (user_id, session_token, created_at) VALUES (?, ?, ?)",
			userID, sessionToken, time.Now())
		if err != nil {
			tmpl := templates.Lookup("register.html")
			data := RegisterPageData{
				Title:      "Register",
				IsLoggedIn: false,
				Email:      email,
				Username:   username,
				Error:      "Failed to create session. Please try again.",
			}
			if err := tmpl.Execute(w, data); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		// Set session cookie
		cookiejar.SetSessionCookie(w, sessionToken)

		// Redirect to profile edit page
		http.Redirect(w, r, "/profile/edit", http.StatusSeeOther)
	}
}
