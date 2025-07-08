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
	Category  string    `json:"category"`
	CreatedAt time.Time `json:"created_at"`
	IsPublic  bool      `json:"is_public"`
	Replies   int       `json:"replies"`
}

type Category struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

func ShowCreateNotePage(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		categories := getCategories(db)
		c.HTML(http.StatusOK, "create_n.html", gin.H{
			"Categories": categories,
		})
	}
}

func ShowFilterSearchPage(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		categories := getCategories(db)
		c.HTML(http.StatusOK, "filter_search.html", gin.H{
			"Categories": categories,
		})
	}
}

func CreateNote(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		title := c.PostForm("title")
		content := c.PostForm("content")
		category := c.PostForm("category")
		isPublic := c.PostForm("is_public") == "on"

		_, err := db.Exec(`INSERT INTO notes (title, content, category, is_public) VALUES (?, ?, ?, ?)`, title, content, category, isPublic)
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

		var notes []Note

		// Handle liked posts separately (requires login)
		if filterType == "liked" {
			// For liked posts, return empty array and let template handle the message
			notes = []Note{}
		} else {
			// Build SQL query based on filters
			query := "SELECT id, title, content, category, is_public, created_at FROM notes WHERE 1=1"
			args := []interface{}{}

			// Add category filter if specified
			if category != "" && category != "categories" {
				query += " AND category = ?"
				args = append(args, category)
			}

			// Add ordering based on filter type
			switch filterType {
			case "latest":
				query += " ORDER BY created_at DESC"
			case "top":
				query += " ORDER BY id DESC" // You can modify this based on your ranking logic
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

			for rows.Next() {
				var note Note
				if err := rows.Scan(&note.ID, &note.Title, &note.Content, &note.Category, &note.IsPublic, &note.CreatedAt); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Error while scanning posts"})
					return
				}
				// Set replies count to 0 for now (TODO: implement replies table)
				note.Replies = 0
				notes = append(notes, note)
			}
		}

		// Get categories dynamically (you can add categories later)
		categories := getCategories(db)

		c.HTML(http.StatusOK, "home.html", gin.H{
			"Notes":           notes,
			"Categories":      categories,
			"CurrentFilter":   filterType,
			"CurrentCategory": category,
		})
	}
}

// Helper function to get categories from database
func getCategories(db *sql.DB) []Category {
	rows, err := db.Query("SELECT name, color FROM categories ORDER BY name")
	if err != nil {
		return []Category{}
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var category Category
		if err := rows.Scan(&category.Name, &category.Color); err != nil {
			continue
		}
		categories = append(categories, category)
	}
	return categories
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

// ShowPostPage displays an individual post
func ShowPostPage(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var note Note
		query := "SELECT id, title, content, category, created_at FROM notes WHERE id = ?"
		err := db.QueryRow(query, id).Scan(&note.ID, &note.Title, &note.Content, &note.Category, &note.CreatedAt)
		if err != nil {
			c.HTML(http.StatusNotFound, "404.html", nil)
			return
		}

		// Get categories for sidebar
		categories := getCategories(db)

		// Count replies for this post (currently 0 since no replies table exists)
		var repliesCount int = 0
		// TODO: When replies table is implemented, use:
		// db.QueryRow("SELECT COUNT(*) FROM comments WHERE post_id = ?", id).Scan(&repliesCount)

		c.HTML(http.StatusOK, "post.html", gin.H{
			"PostTitle":   note.Title,
			"PostContent": note.Content,
			"Category":    note.Category,
			"CreatedAt":   note.CreatedAt,
			"Categories":  categories,
			"replies":     repliesCount,
			"likes":       0, // placeholder for likes
		})
	}
}

func PreviewSharedNote(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var note Note
		query := "SELECT id, title, content, category, created_at FROM notes WHERE id = ? AND is_public = 1"
		err := db.QueryRow(query, id).Scan(&note.ID, &note.Title, &note.Content, &note.Category, &note.CreatedAt)
		if err != nil {
			c.HTML(http.StatusNotFound, "404.html", nil)
			return
		}

		c.HTML(http.StatusOK, "preview.html", note)
	}
}
