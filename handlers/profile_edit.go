package handlers

import (
	"database/sql"
	"fmt"
	"io"
	"literary-lions/cookiejar"
	"net/http"
	"os"
	"strings"
)

// ShowEditProfilePage renders the page for editing a user’s profile
func ShowEditProfilePage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		// Get authenticated user from context
		user, ok := cookiejar.GetUserFromContext(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Convert cookiejar.User to handlers.User for template compatibility
		handlersUser := User{
			ID:             user.ID,
			Username:       sql.NullString{String: user.Username, Valid: user.Username != ""},
			ProfilePicture: sql.NullString{String: user.ProfilePicture, Valid: user.ProfilePicture != ""},
			Bio:            sql.NullString{String: "", Valid: false}, // Bio not included in cookiejar.User
		}

		// Fetch bio from database since it’s not in cookiejar.User
		err := db.QueryRow("SELECT bio FROM users WHERE id = ?", user.ID).Scan(&handlersUser.Bio)
		if err != nil && err != sql.ErrNoRows {
			renderError(w, "Failed to load user data")
			return
		}

		// Get categories for sidebar
		categories := getCategories(db)

		// Render the profile edit page
		tmpl := templates.Lookup("profile_edit.html")
		data := map[string]interface{}{
			"Username":       handlersUser.Username,
			"ProfilePicture": handlersUser.ProfilePicture,
			"Bio":            handlersUser.Bio,
			"Categories":     categories,
			"user":           &handlersUser,
		}
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

// EditProfile handles updates to a user’s profile, including username, bio, and profile picture
func EditProfile(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := r.ParseMultipartForm(10 << 20); err != nil { // 10MB max
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		// Get authenticated user ID from context
		userID, ok := cookiejar.GetUserIDFromContext(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		newUsername := r.FormValue("username")
		newBio := r.FormValue("bio")

		if newUsername == "" {
			http.Error(w, "Username must not be empty", http.StatusBadRequest)
			return
		}

		// Check for username conflicts
		var exists int
		err := db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ? AND id != ?", newUsername, userID).Scan(&exists)
		if err == nil && exists > 0 {
			http.Error(w, "Username already taken", http.StatusConflict)
			return
		} else if err != nil {
			renderError(w, "Failed to check username availability")
			return
		}

		// Handle profile picture upload
		var profilePicPath string
		file, header, err := r.FormFile("profile_picture")
		if err == nil && header != nil && header.Filename != "" {
			// Save to ./Frontend/assets/profiles/<userID>_<filename>
			dstPath := fmt.Sprintf("Frontend/assets/profiles/%d_%s", userID, header.Filename)
			out, err := os.Create(dstPath)
			if err != nil {
				renderError(w, "Could not save profile picture")
				return
			}
			defer out.Close()
			_, err = io.Copy(out, file)
			if err != nil {
				renderError(w, "Error saving profile picture")
				return
			}
			profilePicPath = "/" + strings.TrimPrefix(dstPath, "Frontend/") // e.g., /assets/profiles/...
		} else {
			// Keep existing picture if no upload
			err = db.QueryRow("SELECT profile_picture FROM users WHERE id = ?", userID).Scan(&profilePicPath)
			if err != nil && err != sql.ErrNoRows {
				renderError(w, "Failed to retrieve current profile picture")
				return
			}
		}

		// Update user profile in database
		_, err = db.Exec("UPDATE users SET username = ?, profile_picture = ?, bio = ? WHERE id = ?", newUsername, profilePicPath, newBio, userID)
		if err != nil {
			renderError(w, "Failed to update profile")
			return
		}

		// Redirect to profile page
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
	}
}