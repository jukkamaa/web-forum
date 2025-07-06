package handlers

/*
import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProfileData struct {
	Username    string
	LikedNotes  []Note
	PostedNotes []Note
}

// ShowProfilePage displays the user's profile
func ShowProfilePage(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if user is logged in (you probably store user_id in cookie/session)
		session, err := c.Cookie("session_token")
		if err != nil {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}

		// Get user ID from session table
		var userID int
		var username string
		err = db.QueryRow(`
			SELECT users.id, users.username
			FROM users
			JOIN sessions ON sessions.user_id = users.id
			WHERE sessions.session_token = ?
		`, session).Scan(&userID, &username)
		if err != nil {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}

		// Get notes created by this user
		postedRows, err := db.Query(`
			SELECT id, title, content, is_public, created_at
			FROM notes
			WHERE user_id = ?
		`, userID)
		if err != nil {
			c.String(http.StatusInternalServerError, "Error fetching posted notes")
			return
		}
		defer postedRows.Close()

		var posted []Note
		for postedRows.Next() {
			var n Note
			err := postedRows.Scan(&n.ID, &n.Title, &n.Content, &n.IsPublic, &n.CreatedAt)
			if err == nil {
				posted = append(posted, n)
			}
		}

		// Get liked notes
		likedRows, err := db.Query(`
			SELECT notes.id, notes.title, notes.content, notes.is_public, notes.created_at
			FROM notes
			JOIN likes ON likes.note_id = notes.id
			WHERE likes.user_id = ?
		`, userID)
		if err != nil {
			c.String(http.StatusInternalServerError, "Error fetching liked notes")
			return
		}
		defer likedRows.Close()

		var liked []Note
		for likedRows.Next() {
			var n Note
			err := likedRows.Scan(&n.ID, &n.Title, &n.Content, &n.IsPublic, &n.CreatedAt)
			if err == nil {
				liked = append(liked, n)
			}
		}

		// Render profile page
		c.HTML(http.StatusOK, "profile.html", ProfileData{
			Username:    username,
			LikedNotes:  liked,
			PostedNotes: posted,
		})
	}
}
*/
