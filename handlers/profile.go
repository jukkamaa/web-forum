package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProfileViewData struct {
	Username       string
	ProfilePicture string
	Bio            string
	Categories     []string
	LikedPosts     []Post
	Comments       []Comment
}

type Post struct {
	ID    int
	Title string
}

type Comment struct {
	PostID    int
	PostTitle string
	Content   string
}

// ShowProfilePage displays the profile page of the logged-in user

func ShowProfilePage(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get session token from context or cookie
		sessionToken, err := c.Cookie("session_token")
		if err != nil {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}

		// Look up user by session token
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

		// Render profile page
		c.HTML(http.StatusOK, "profile.html", gin.H{
			"Username":       user.Username,
			"ProfilePicture": user.ProfilePicture,
			"Bio":            user.Bio,
			"Categories":     categories,
			"user":           &user,
		})
	}
}
