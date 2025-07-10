package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"time"
	"strings"

	"github.com/gin-gonic/gin"
)

type Note struct {
	ID             int       `json:"id"`
	Title          string    `json:"title"`
	Content        string    `json:"content"`
	Category       string    `json:"category"`
	CreatedAt      time.Time `json:"created_at"`
	IsPublic       bool      `json:"is_public"`
	Replies        int       `json:"replies"`
	Likes          int       `json:"likes"`
	UserID         int       `json:"user_id"`
	Username       string    `json:"username"`
	ProfilePicture string    `json:"profile_picture"`
}

type Reply struct {
	ID              int       `json:"id"`
	PostID          int       `json:"post_id"`
	ReplyUserID     int       `json:"reply_user_id"`
	Content         string    `json:"content"`
	CreatedAt       time.Time `json:"created_at"`
	DaysAgo         int       `json:"days_ago"`
	Likes           int       `json:"likes"`
	ReplyUsername   string    `json:"reply_username"`
	ReplyProfilePic string    `json:"reply_profile_pic"`
}

type Category struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type User struct {
	ID             int            `json:"id"`
	Username       sql.NullString `json:"username"`
	ProfilePicture sql.NullString `json:"profile_picture"`
	Bio            sql.NullString `json:"bio"`
}

type Notification struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Type      string    `json:"type"` // "post_like", "reply_like", "post_reply"
	Message   string    `json:"message"`
	PostID    int       `json:"post_id"`
	ReplyID   *int      `json:"reply_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	IsRead    bool      `json:"is_read"`
	TimeAgo   string    `json:"time_ago"`
	LinkURL   string    `json:"link_url"`
}

// Helper function to get user data from session
func getUserFromSession(db *sql.DB, c *gin.Context) *User {
	sessionToken, err := c.Cookie("session_token")
	if err != nil {
		return nil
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
		return nil
	}

	return &user
}

func ShowCreateNotePage(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		categories := getCategories(db)
		user := getUserFromSession(db, c)
		c.HTML(http.StatusOK, "create_n.html", gin.H{
			"Categories": categories,
			"user":       user,
		})
	}
}

func ShowFilterSearchPage(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		categories := getCategories(db)
		user := getUserFromSession(db, c)
		c.HTML(http.StatusOK, "filter_search.html", gin.H{
			"Categories": categories,
			"user":       user,
		})
	}
}

func CreateNote(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        title := c.PostForm("title")
        content := c.PostForm("content")
        category := c.PostForm("category")
        isPublic := c.PostForm("is_public") == "on"
        tags := c.PostForm("tags")

        // Get user ID from session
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

        // Start a transaction
        tx, err := db.Begin()
        if err != nil {
            c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": "Failed to start transaction"})
            return
        }

        // Insert note
        result, err := tx.Exec(`INSERT INTO notes (title, content, category, is_public, user_id) VALUES (?, ?, ?, ?, ?)`,
            title, content, category, isPublic, userID)
        if err != nil {
            tx.Rollback()
            c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": "Failed to create post"})
            return
        }

        noteID, err := result.LastInsertId()
        if err != nil {
            tx.Rollback()
            c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": "Failed to get note ID"})
            return
        }

        // Process tags
        if tags != "" {
            tagList := strings.Split(tags, ",")
            for _, tag := range tagList {
                tag = strings.TrimSpace(strings.ToLower(tag)) // Normalize tag
                if tag == "" {
                    continue
                }

                // Check if tag exists
                var tagID int
                err = tx.QueryRow("SELECT id FROM tags WHERE name = ?", tag).Scan(&tagID)
                if err == sql.ErrNoRows {
                    // Insert new tag
                    tagResult, err := tx.Exec("INSERT INTO tags (name) VALUES (?)", tag)
                    if err != nil {
                        tx.Rollback()
                        c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": "Failed to create tag"})
                        return
                    }
                    tagID64, err := tagResult.LastInsertId()
                    if err != nil {
                        tx.Rollback()
                        c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": "Failed to get tag ID"})
                        return
                    }
                    tagID = int(tagID64)
                } else if err != nil {
                    tx.Rollback()
                    c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": "Failed to check tag"})
                    return
                }

                // Insert note_tags mapping
                _, err = tx.Exec("INSERT INTO note_tags (note_id, tag_id) VALUES (?, ?)", noteID, tagID)
                if err != nil {
                    tx.Rollback()
                    c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": "Failed to associate tag with note"})
                    return
                }
            }
        }

        // Commit transaction
        if err := tx.Commit(); err != nil {
            c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": "Failed to commit transaction"})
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
			// Build SQL query based on filters with JOIN to get user information and count likes
			query := `SELECT notes.id, notes.title, notes.content, notes.category, notes.is_public, notes.created_at, notes.user_id, users.username, users.profile_picture,
				  COALESCE(like_counts.like_count, 0) as likes,
				  COALESCE(reply_counts.reply_count, 0) as replies
				  FROM notes 
				  LEFT JOIN users ON notes.user_id = users.id 
				  LEFT JOIN (SELECT post_id, COUNT(*) as like_count FROM likes GROUP BY post_id) like_counts ON notes.id = like_counts.post_id
				  LEFT JOIN (SELECT post_id, COUNT(*) as reply_count FROM replies GROUP BY post_id) reply_counts ON notes.id = reply_counts.post_id
				  WHERE 1=1`
			args := []interface{}{}

			// Add category filter if specified
			if category != "" && category != "categories" {
				query += " AND notes.category = ?"
				args = append(args, category)
			}

			// Add ordering based on filter type
			switch filterType {
			case "latest":
				query += " ORDER BY notes.created_at DESC"
			case "top":
				query += " ORDER BY notes.id DESC" // You can modify this based on your ranking logic
			case "all":
				query += " ORDER BY notes.created_at DESC"
			default:
				query += " ORDER BY notes.created_at DESC"
			}

			rows, err := db.Query(query, args...)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve post"})
				return
			}
			defer rows.Close()

			for rows.Next() {
				var note Note
				if err := rows.Scan(&note.ID, &note.Title, &note.Content, &note.Category, &note.IsPublic, &note.CreatedAt, &note.UserID, &note.Username, &note.ProfilePicture, &note.Likes, &note.Replies); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Error while scanning posts"})
					return
				}
				notes = append(notes, note)
			}
		}

		// Get categories dynamically (you can add categories later)
		categories := getCategories(db)

		// Get user data for header
		user := getUserFromSession(db, c)

		var notifications []Notification
		var notificationCount int

		if user != nil {
			notifications = getUserNotifications(db, user.ID)
			notificationCount = getNotificationCount(db, user.ID)
		}

		c.HTML(http.StatusOK, "home.html", gin.H{
			"Notes":             notes,
			"Categories":        categories,
			"CurrentFilter":     filterType,
			"CurrentCategory":   category,
			"user":              user,
			"Notifications":     notifications,
			"NotificationCount": notificationCount,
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
		query := `SELECT notes.id, notes.title, notes.content, notes.category, notes.created_at, notes.user_id, users.username, users.profile_picture,
			  COALESCE(like_counts.like_count, 0) as likes,
			  COALESCE(reply_counts.reply_count, 0) as replies
			  FROM notes 
			  LEFT JOIN users ON notes.user_id = users.id 
			  LEFT JOIN (SELECT post_id, COUNT(*) as like_count FROM likes GROUP BY post_id) like_counts ON notes.id = like_counts.post_id
			  LEFT JOIN (SELECT post_id, COUNT(*) as reply_count FROM replies GROUP BY post_id) reply_counts ON notes.id = reply_counts.post_id
			  WHERE notes.id = ?`
		err := db.QueryRow(query, id).Scan(&note.ID, &note.Title, &note.Content, &note.Category, &note.CreatedAt, &note.UserID, &note.Username, &note.ProfilePicture, &note.Likes, &note.Replies)
		if err != nil {
			c.HTML(http.StatusNotFound, "404.html", nil)
			return
		}

		// Get categories for sidebar
		categories := getCategories(db)

		// Fetch replies for this post
		var replies []Reply
		repliesQuery := `SELECT replies.id, replies.post_id, replies.user_id, replies.content, replies.created_at, users.username, users.profile_picture,
					 COALESCE(reply_like_counts.like_count, 0) as likes
					 FROM replies 
					 LEFT JOIN users ON replies.user_id = users.id 
					 LEFT JOIN (SELECT reply_id, COUNT(*) as like_count FROM reply_likes GROUP BY reply_id) reply_like_counts ON replies.id = reply_like_counts.reply_id
					 WHERE replies.post_id = ? 
					 ORDER BY replies.created_at ASC`

		replyRows, err := db.Query(repliesQuery, id)
		if err == nil {
			defer replyRows.Close()
			for replyRows.Next() {
				var reply Reply
				if err := replyRows.Scan(&reply.ID, &reply.PostID, &reply.ReplyUserID, &reply.Content, &reply.CreatedAt, &reply.ReplyUsername, &reply.ReplyProfilePic, &reply.Likes); err == nil {
					// Calculate days ago
					reply.DaysAgo = int(time.Since(reply.CreatedAt).Hours() / 24)
					replies = append(replies, reply)
				}
			}
		}

		// Get user data for header
		user := getUserFromSession(db, c)

		var notifications []Notification
		var notificationCount int

		if user != nil {
			notifications = getUserNotifications(db, user.ID)
			notificationCount = getNotificationCount(db, user.ID)
		}

		c.HTML(http.StatusOK, "post.html", gin.H{
			"PostID":            note.ID,
			"PostTitle":         note.Title,
			"PostContent":       note.Content,
			"Category":          note.Category,
			"CreatedAt":         note.CreatedAt,
			"Categories":        categories,
			"replies":           note.Replies,
			"likes":             note.Likes,
			"Replies":           replies,
			"user":              user,
			"username":          note.Username,
			"UserID":            note.UserID,
			"ProfilePicture":    note.ProfilePicture,
			"Notifications":     notifications,
			"NotificationCount": notificationCount,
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

// ToggleLike handles like/unlike for posts
func ToggleLike(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		postID := c.Param("id")

		// Get user ID from session
		sessionToken, err := c.Cookie("session_token")
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Please login to like posts"})
			return
		}

		var userID int
		err = db.QueryRow("SELECT user_id FROM sessions WHERE session_token = ?", sessionToken).Scan(&userID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Please login to like posts"})
			return
		}

		// Check if user already liked this post
		var existingID int
		err = db.QueryRow("SELECT id FROM likes WHERE post_id = ? AND user_id = ?", postID, userID).Scan(&existingID)

		if err == sql.ErrNoRows {
			// User hasn't liked, so add like
			_, err = db.Exec("INSERT INTO likes (post_id, user_id) VALUES (?, ?)", postID, userID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to like post"})
				return
			}

			// CREATE NOTIFICATION - Convert postID to int
			var postOwnerID int
			var postTitle string
			err = db.QueryRow("SELECT user_id, title FROM notes WHERE id = ?", postID).Scan(&postOwnerID, &postTitle)
			if err == nil && postOwnerID != userID { // Don't notify yourself
				message := fmt.Sprintf("Your post '%s' received a like", postTitle)
				postIDInt, _ := strconv.Atoi(postID) // ADD THIS CONVERSION
				createNotification(db, postOwnerID, "post_like", message, postIDInt, nil)
			}

			c.JSON(http.StatusOK, gin.H{"liked": true})
		} else if err == nil {
			// User already liked, so remove like
			_, err = db.Exec("DELETE FROM likes WHERE post_id = ? AND user_id = ?", postID, userID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unlike post"})
				return
			}
			c.JSON(http.StatusOK, gin.H{"liked": false})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		}
	}
}

// CreateReply handles reply submission
func CreateReply(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		postID := c.Param("id")
		content := c.PostForm("reply")

		if content == "" {
			c.Redirect(http.StatusSeeOther, "/post/"+postID)
			return
		}

		// Get user ID from session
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

		// Insert reply
		_, err = db.Exec("INSERT INTO replies (post_id, user_id, content) VALUES (?, ?, ?)", postID, userID, content)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create reply"})
			return
		}

		// CREATE NOTIFICATION - Get post owner and create notification
		var postOwnerID int
		var postTitle string
		err = db.QueryRow("SELECT user_id, title FROM notes WHERE id = ?", postID).Scan(&postOwnerID, &postTitle)
		if err == nil && postOwnerID != userID { // Don't notify yourself
			message := fmt.Sprintf("Your post '%s' received a new reply", postTitle)
			postIDInt, _ := strconv.Atoi(postID)
			createNotification(db, postOwnerID, "post_reply", message, postIDInt, nil)
		}

		c.Redirect(http.StatusSeeOther, "/post/"+postID)
	}
}

// ToggleReplyLike handles like/unlike for replies
func ToggleReplyLike(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		replyID := c.Param("id")

		// Get user ID from session
		sessionToken, err := c.Cookie("session_token")
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Please login to like replies"})
			return
		}

		var userID int
		err = db.QueryRow("SELECT user_id FROM sessions WHERE session_token = ?", sessionToken).Scan(&userID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Please login to like replies"})
			return
		}

		// Check if user already liked this reply
		var existingID int
		err = db.QueryRow("SELECT id FROM reply_likes WHERE reply_id = ? AND user_id = ?", replyID, userID).Scan(&existingID)

		if err == sql.ErrNoRows {
			// User hasn't liked, so add like
			_, err = db.Exec("INSERT INTO reply_likes (reply_id, user_id) VALUES (?, ?)", replyID, userID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to like reply"})
				return
			}

			// CREATE NOTIFICATION - Fix type conversions
			var replyOwnerID, postID int
			err = db.QueryRow("SELECT user_id, post_id FROM replies WHERE id = ?", replyID).Scan(&replyOwnerID, &postID)
			if err == nil && replyOwnerID != userID {
				message := "Your reply received a like"
				replyIDInt, _ := strconv.Atoi(replyID)                                           // replyID is string from URL
				createNotification(db, replyOwnerID, "reply_like", message, postID, &replyIDInt) // postID is int from DB
			}

			c.JSON(http.StatusOK, gin.H{"liked": true})
		} else if err == nil {
			// User already liked, so remove like
			_, err = db.Exec("DELETE FROM reply_likes WHERE reply_id = ? AND user_id = ?", replyID, userID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unlike reply"})
				return
			}
			c.JSON(http.StatusOK, gin.H{"liked": false})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		}
	}
}

// Create notification
func createNotification(db *sql.DB, userID int, notifType, message string, postID int, replyID *int) {
	_, err := db.Exec(`INSERT INTO notifications (user_id, type, message, post_id, reply_id, created_at, is_read) 
                      VALUES (?, ?, ?, ?, ?, ?, ?)`,
		userID, notifType, message, postID, replyID, time.Now(), false)
	if err != nil {
		// Log error but don't fail the main action
		return
	}
}

// Get notifications for user
func getUserNotifications(db *sql.DB, userID int) []Notification {
	var notifications []Notification

	query := `SELECT id, user_id, type, message, post_id, reply_id, created_at, is_read 
              FROM notifications 
              WHERE user_id = ? 
              ORDER BY created_at DESC 
              LIMIT 10`

	rows, err := db.Query(query, userID)
	if err != nil {
		return notifications
	}
	defer rows.Close()

	for rows.Next() {
		var notif Notification
		var replyID sql.NullInt64

		err := rows.Scan(&notif.ID, &notif.UserID, &notif.Type, &notif.Message,
			&notif.PostID, &replyID, &notif.CreatedAt, &notif.IsRead)
		if err != nil {
			continue
		}

		if replyID.Valid {
			val := int(replyID.Int64)
			notif.ReplyID = &val
		}

		// Calculate time ago
		hours := int(time.Since(notif.CreatedAt).Hours())
		if hours < 1 {
			notif.TimeAgo = "Just now"
		} else if hours < 24 {
			notif.TimeAgo = fmt.Sprintf("%d hours ago", hours)
		} else {
			days := hours / 24
			notif.TimeAgo = fmt.Sprintf("%d days ago", days)
		}

		// Set link URL
		notif.LinkURL = fmt.Sprintf("/post/%d", notif.PostID)

		notifications = append(notifications, notif)
	}

	return notifications
}

// Get notification count
func getNotificationCount(db *sql.DB, userID int) int {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = ?", userID, false).Scan(&count)
	if err != nil {
		return 0
	}
	return count
}
