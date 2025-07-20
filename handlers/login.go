package handlers

import (
	"database/sql"
	"literary-lions/cookiejar"
	"net/http"
	"time"
	"log"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// LoginPageData holds data for the login page
type LoginPageData struct {
	Title           string
	IsLoggedIn      bool
	Username        string
	Error           string
	user            *User // For header.html
	NotificationCount int
	Notifications    []Notification
	Categories       []Category
}

func ShowLoginPage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		user := getUserFromSession(r)
		if user != nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		data := LoginPageData{
			Title:           "Login",
			IsLoggedIn:      false,
			Username:        "",
			user:            nil,
			NotificationCount: 0,
			Notifications:   nil,
			Categories:      getCategories(db),
		}
		tmpl := templates.Lookup("login.html")
		if tmpl == nil {
			log.Printf("Template login.html not found")
			http.Error(w, "Internal Server Error: Template not found", http.StatusInternalServerError)
			return
		}
		if err := tmpl.Execute(w, data); err != nil {
			log.Printf("Error rendering login.html: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}
}

// LoginUser handles user login and session creation
func LoginUser(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := r.ParseForm(); err != nil {
			renderError(w, "Bad Request")
			return
		}

		email := r.FormValue("email")
		password := r.FormValue("password")

		var userID int
		var passwordHash string

		// Lookup user by email
		err := db.QueryRow(`SELECT id, password_hash FROM users WHERE email = ?`, email).
			Scan(&userID, &passwordHash)
		if err != nil {
			tmpl := templates.Lookup("login.html")
			data := LoginPageData{
				Title:      "Login",
				IsLoggedIn: false,
				Username:   "",
				Error:      "Invalid email or password",
			}
			if err := tmpl.Execute(w, data); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		// Check password
		if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
			tmpl := templates.Lookup("login.html")
			data := LoginPageData{
				Title:      "Login",
				IsLoggedIn: false,
				Username:   "",
				Error:      "Invalid email or password",
			}
			if err := tmpl.Execute(w, data); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		// Create session
		sessionToken := uuid.NewString()
		_, err = db.Exec("INSERT INTO sessions (user_id, session_token, created_at) VALUES (?, ?, ?)",
			userID, sessionToken, time.Now())
		if err != nil {
			tmpl := templates.Lookup("login.html")
			data := LoginPageData{
				Title:      "Login",
				IsLoggedIn: false,
				Username:   "",
				Error:      "Could not create session",
			}
			if err := tmpl.Execute(w, data); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		// Set session cookie
		cookiejar.SetSessionCookie(w, sessionToken)

		// Redirect to homepage
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}