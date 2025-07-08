package handlers

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func ShowEditProfilePage(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionToken, err := c.Cookie("session_token")
		if err != nil {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}

		var user User
		query := `
			SELECT users.id, users.username, users.profile_picture, users.bio
			FROM users
			JOIN sessions ON users.id = sessions.user_id
			WHERE sessions.session_token = ?
		`
		err = db.QueryRow(query, sessionToken).Scan(&user.ID, &user.Username, &user.ProfilePicture, &user.Bio)
		if err != nil {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}

		// Get categories for sidebar
		categories := getCategories(db)

		c.HTML(http.StatusOK, "profile_edit.html", gin.H{
			"Username":       user.Username,
			"ProfilePicture": user.ProfilePicture,
			"Bio":            user.Bio,
			"Categories":     categories,
			"user":           &user,
		})
	}
}

func EditProfile(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionToken, err := c.Cookie("session_token")
		if err != nil {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}

		var userID int
		err = db.QueryRow("SELECT user_id FROM sessions WHERE session_token = ?", sessionToken).Scan(&userID)
		if err != nil {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}

		newUsername := c.PostForm("username")
		newBio := c.PostForm("bio")

		if newUsername == "" {
			c.String(http.StatusBadRequest, "Username must not be empty")
			return
		}

		// Check for username conflicts
		var exists int
		err = db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ? AND id != ?", newUsername, userID).Scan(&exists)
		if err == nil && exists > 0 {
			c.String(http.StatusConflict, "Username already taken")
			return
		}

		// Handle profile picture upload
		file, header, err := c.Request.FormFile("profile_picture")
		var profilePicPath string
		if err == nil && header.Filename != "" {
			// Save to ./Frontend/assets/profiles/<userID>_<filename>
			dstPath := fmt.Sprintf("Frontend/assets/profiles/%d_%s", userID, header.Filename)
			out, err := os.Create(dstPath)
			if err != nil {
				c.String(http.StatusInternalServerError, "Could not save profile picture")
				return
			}
			defer out.Close()
			_, err = io.Copy(out, file)
			if err != nil {
				c.String(http.StatusInternalServerError, "Error saving profile picture")
				return
			}
			profilePicPath = "/" + strings.TrimPrefix(dstPath, "Frontend/") // becomes /assets/profiles/...
		} else {
			// Keep existing picture if no upload
			_ = db.QueryRow("SELECT profile_picture FROM users WHERE id = ?", userID).Scan(&profilePicPath)
		}

		_, err = db.Exec("UPDATE users SET username = ?, profile_picture = ?, bio = ? WHERE id = ?", newUsername, profilePicPath, newBio, userID)
		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to update profile")
			return
		}

		c.Redirect(http.StatusSeeOther, "/profile")
	}
}
