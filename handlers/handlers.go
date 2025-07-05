package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	IsPublic  bool      `json:"is_public"`
}

func ShowCreateNotePage(c *gin.Context) {
	c.HTML(http.StatusOK, "create_n.html", nil)
}

func ShowFilterSearchPage(c *gin.Context) {
	c.HTML(http.StatusOK, "filter_search.html", nil)
}

func CreateNote(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		title := c.PostForm("title")
		content := c.PostForm("content")
		isPublic := c.PostForm("is_public") == "on"

		_, err := db.Exec(`INSERT INTO notes (title, content, is_public) VALUES (?, ?, ?)`, title, content, isPublic)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create post"})
			return
		}

		c.Redirect(http.StatusFound, "/")
	}
}

func ListNotes(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get filter parameters from query
		filterType := c.DefaultQuery("filter", "latest")
		category := c.DefaultQuery("category", "")

		// Build SQL query based on filters
		query := "SELECT id, title, content, is_public, created_at FROM notes WHERE 1=1"
		args := []interface{}{}

		// Add category filter if specified
		if category != "" && category != "categories" {
			query += " AND title LIKE ?"
			args = append(args, "%"+category+"%")
		}

		// Add ordering based on filter type
		switch filterType {
		case "latest":
			query += " ORDER BY created_at DESC"
		case "top":
			query += " ORDER BY id DESC" // You can modify this based on your ranking logic
		case "liked":
			query += " ORDER BY created_at DESC" // You can add liked functionality later
		case "all":
			query += " ORDER BY created_at DESC"
		default:
			query += " ORDER BY created_at DESC"
		}

		rows, err := db.Query(query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve post"})
			return
		}
		defer rows.Close()

		var notes []Note
		for rows.Next() {
			var note Note
			if err := rows.Scan(&note.ID, &note.Title, &note.Content, &note.IsPublic, &note.CreatedAt); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Error while scanning posts"})
				return
			}
			notes = append(notes, note)
		}

		// Get unique categories from note titles (you can modify this logic)
		categories := []string{"Technology", "Sports", "Music", "Art", "Gaming"}

		c.HTML(http.StatusOK, "home.html", gin.H{
			"Notes":           notes,
			"Categories":      categories,
			"CurrentFilter":   filterType,
			"CurrentCategory": category,
		})
	}
}

func DeleteNote(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		_, err := db.Exec(`DELETE FROM notes WHERE id = ?`, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete note"})
			return
		}

		c.Redirect(http.StatusFound, "/")
	}
}

func PreviewSharedNote(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var note Note
		query := "SELECT id, title, content, created_at FROM notes WHERE id = ? AND is_public = 1"
		err := db.QueryRow(query, id).Scan(&note.ID, &note.Title, &note.Content, &note.CreatedAt)
		if err != nil {
			c.HTML(http.StatusNotFound, "404.html", nil)
			return
		}

		c.HTML(http.StatusOK, "preview.html", note)
	}
}
