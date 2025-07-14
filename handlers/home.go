package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"log"

	"github.com/gin-gonic/gin"
)

// Note represents a single note (post) in the system.
type Note struct {
	ID             int       `json:"id"`             // Unique identifier for the note
	Title          string    `json:"title"`          // Title of the note
	Content        string    `json:"content"`        // Content body of the note
	Category       string    `json:"category"`       // Category the note belongs to
	CreatedAt      time.Time `json:"created_at"`     // Timestamp when the note was created
	IsPublic       bool      `json:"is_public"`      // Indicates if the note is publicly accessible
	Replies        int       `json:"replies"`        // Number of replies to the note
	Likes          int       `json:"likes"`          // Number of likes on the note
	Dislikes	   int		 `json:"dislikes"`       // Number of dislikes on the note
	UserID         int       `json:"user_id"`        // ID of the user who created the note
	Username       string    `json:"username"`       // Username of the note's creator
	ProfilePicture string    `json:"profile_picture"` // URL or path to the creator's profile picture
	DaysAgo        int		 `json:"days_ago"`
}
// Reply represents a reply to a note.
type Reply struct {
	ID              int       `json:"id"`               // Unique identifier for the reply
	PostID          int       `json:"post_id"`          // ID of the note being replied to
	ReplyUserID     int       `json:"reply_user_id"`    // ID of the user who posted the reply
	Content         string    `json:"content"`          // Content of the reply
	CreatedAt       time.Time `json:"created_at"`       // Timestamp when the reply was created
	DaysAgo         int       `json:"days_ago"`         // Days since the reply was posted
	Likes           int       `json:"likes"`            // Number of likes on the reply
	Dislikes		int		  `json:"dislikes"`
	ReplyUsername   string    `json:"reply_username"`   // Username of the reply's author
	ReplyProfilePic string    `json:"reply_profile_pic"` // URL or path to the reply author's profile picture
}

// Category represents a note category with its associated color.
type Category struct {
	Name  string `json:"name"`  // Name of the category
	Color string `json:"color"` // Color associated with the category
}

// User represents a user in the system, with optional fields for nullable database columns.
type User struct {
	ID             int            `json:"id"`              // Unique identifier for the user
	Username       sql.NullString `json:"username"`        // Username of the user (nullable)
	ProfilePicture sql.NullString `json:"profile_picture"` // URL or path to the user's profile picture (nullable)
	Bio            sql.NullString `json:"bio"`             // User's bio (nullable)
}

// Notification represents a user notification.
type Notification struct {
	ID        int       `json:"id"`              // Unique identifier for the notification
	UserID    int       `json:"user_id"`         // ID of the user receiving the notification
	Type      string    `json:"type"`            // Type of notification (e.g., "post_like", "reply_like", "post_reply")
	Message   string    `json:"message"`         // Notification message content
	PostID    int       `json:"post_id"`         // ID of the associated note
	ReplyID   *int      `json:"reply_id,omitempty"` // ID of the associated reply (optional)
	CreatedAt time.Time `json:"created_at"`      // Timestamp when the notification was created
	IsRead    bool      `json:"is_read"`         // Indicates if the notification has been read
	TimeAgo   string    `json:"time_ago"`        // Human-readable time since notification creation
	LinkURL   string    `json:"link_url"`        // URL to the related content
}

// getUserFromSession retrieves the authenticated user from the session token stored in a cookie.
// Parameters:
//   - db: Database connection
//   - c: Gin context for accessing the session cookie
// Returns:
//   - *User: Pointer to the authenticated user, or nil if not authenticated
func getUserFromSession(db *sql.DB, c *gin.Context) *User {
	// Retrieve session token from cookie
	sessionToken, err := c.Cookie("session_token")
	if err != nil {
		return nil
	}

	// Query user details using session token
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

// ShowCreateNotePage renders the page for creating a new note.
// Parameters:
//   - db: Database connection
// Returns:
//   - gin.HandlerFunc: Handler for the create note page
func ShowCreateNotePage(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Fetch categories for the dropdown
		categories := getCategories(db)
		// Get authenticated user from session
		user := getUserFromSession(db, c)
		// Render the create note page
		c.HTML(http.StatusOK, "create_n.html", gin.H{
			"Categories": categories,
			"user":       user,
		})
	}
}

// ShowFilterSearchPage renders the page for filtering and searching notes.
// Parameters:
//   - db: Database connection
// Returns:
//   - gin.HandlerFunc: Handler for the filter/search page
func ShowFilterSearchPage(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Fetch categories for the filter dropdown
		categories := getCategories(db)
		// Get authenticated user from session
		user := getUserFromSession(db, c)
		// Render the filter/search page
		c.HTML(http.StatusOK, "filter_search.html", gin.H{
			"Categories": categories,
			"user":       user,
		})
	}
}

// CreateNote handles the creation of a new note, including tag processing.
// Parameters:
//   - db: Database connection
// Returns:
//   - gin.HandlerFunc: Handler for creating a new note
func CreateNote(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract form data
		title := c.PostForm("title")
		content := c.PostForm("content")
		category := c.PostForm("category")
		isPublic := c.PostForm("is_public") == "on"
		tags := c.PostForm("tags")

		// Get authenticated user ID from session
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

		// Begin database transaction
		tx, err := db.Begin()
		if err != nil {
			c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": "Failed to start transaction"})
			return
		}

		// Insert note into database
		result, err := tx.Exec(`INSERT INTO notes (title, content, category, is_public, user_id) VALUES (?, ?, ?, ?, ?)`,
			title, content, category, isPublic, userID)
		if err != nil {
			tx.Rollback()
			c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": "Failed to create post"})
			return
		}

		// Retrieve the ID of the newly created note
		noteID, err := result.LastInsertId()
		if err != nil {
			tx.Rollback()
			c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": "Failed to get note ID"})
			return
		}

		// Process and store tags
		if tags != "" {
			tagList := strings.Split(tags, ",")
			for _, tag := range tagList {
				// Normalize tag by trimming and converting to lowercase
				tag = strings.TrimSpace(strings.ToLower(tag))
				if tag == "" {
					continue
				}

				// Check if tag already exists
				var tagID int
				err = tx.QueryRow("SELECT id FROM tags WHERE name = ?", tag).Scan(&tagID)
				if err == sql.ErrNoRows {
					// Create new tag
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

				// Associate tag with note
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

		// Redirect to homepage
		c.Redirect(http.StatusFound, "/")
	}
}

// ListNotes retrieves and displays a list of notes based on filter and category parameters.
// Parameters:
//   - db: Database connection
// Returns:
//   - gin.HandlerFunc: Handler for listing notes
func ListNotes(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get query parameters for filtering
		filterType := c.DefaultQuery("filter", "latest")
		category := c.DefaultQuery("category", "")
		user := getUserFromSession(db, c)

		var notes []Note

		// Handle "liked" filter for authenticated users
		if filterType == "liked" {
			if user != nil {
				query := `SELECT notes.id, notes.title, notes.content, notes.category, notes.is_public, notes.created_at, notes.user_id, users.username, users.profile_picture,
                          COALESCE(like_counts.like_count, 0) as likes,
                          COALESCE(reply_counts.reply_count, 0) as replies
                          FROM notes 
                          LEFT JOIN users ON notes.user_id = users.id 
                          LEFT JOIN likes ON notes.id = likes.post_id AND likes.user_id = ?
                          LEFT JOIN (SELECT post_id, COUNT(*) as like_count FROM likes GROUP BY post_id) like_counts ON notes.id = like_counts.post_id
                          LEFT JOIN (SELECT post_id, COUNT(*) as reply_count FROM replies GROUP BY post_id) reply_counts ON notes.id = reply_counts.post_id
                          WHERE likes.user_id = ?`
				args := []interface{}{user.ID, user.ID}
				if category != "" && category != "categories" {
					query += " AND notes.category = ?"
					args = append(args, category)
				}
				query += " ORDER BY notes.created_at DESC"
				rows, err := db.Query(query, args...)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve liked posts"})
					return
				}
				defer rows.Close()

				for rows.Next() {
					var note Note
					if err := rows.Scan(&note.ID, &note.Title, &note.Content, &note.Category, &note.IsPublic, &note.CreatedAt, &note.UserID, &note.Username, &note.ProfilePicture, &note.Likes, &note.Replies); err != nil {
						c.JSON(http.StatusInternalServerError, gin.H{"error": "Error while scanning liked posts"})
						return
					}
					notes = append(notes, note)
				}
			} else {
				notes = []Note{}
			}
		} else {
			// Handle other filters (latest, top, all)
			query := `SELECT notes.id, notes.title, notes.content, notes.category, notes.is_public, notes.created_at, notes.user_id, users.username, users.profile_picture,
                      COALESCE(like_counts.like_count, 0) as likes,
                      COALESCE(reply_counts.reply_count, 0) as replies
                      FROM notes 
                      LEFT JOIN users ON notes.user_id = users.id 
                      LEFT JOIN (SELECT post_id, COUNT(*) as like_count FROM likes GROUP BY post_id) like_counts ON notes.id = like_counts.post_id
                      LEFT JOIN (SELECT post_id, COUNT(*) as reply_count FROM replies GROUP BY post_id) reply_counts ON notes.id = reply_counts.post_id
                      WHERE 1=1`
			args := []interface{}{}

			if category != "" && category != "categories" {
				query += " AND notes.category = ?"
				args = append(args, category)
			}

			// Apply sorting based on filter type
			switch filterType {
			case "latest":
				query += " ORDER BY notes.created_at DESC"
			case "top":
				query += " ORDER BY like_counts.like_count DESC, notes.created_at DESC"
			case "all":
				query += " ORDER BY notes.created_at DESC"
			default:
				query += " ORDER BY notes.created_at DESC"
			}

			rows, err := db.Query(query, args...)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve posts"})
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

		// Fetch categories for sidebar
		categories := getCategories(db)

		// Fetch notifications for authenticated user
		var notifications []Notification
		var notificationCount int
		if user != nil {
			notifications = getUserNotifications(db, user.ID)
			notificationCount = getNotificationCount(db, user.ID)
		}

		// Render the homepage with notes and filters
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

// getCategories retrieves all categories from the database.
// Parameters:
//   - db: Database connection
// Returns:
//   - []Category: List of categories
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

// DeleteNote deletes a note by its ID.
// Parameters:
//   - db: Database connection
// Returns:
//   - gin.HandlerFunc: Handler for deleting a note
func DeleteNote(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract note ID from URL parameter
		id := c.Param("id")

		// Delete the note from the database
		_, err := db.Exec(`DELETE FROM notes WHERE id = ?`, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete note"})
			return
		}

		// Redirect to homepage
		c.Redirect(http.StatusFound, "/")
	}
}

// ShowPostPage displays a specific note and its replies.
// Parameters:
//   - db: Database connection
// Returns:
//   - gin.HandlerFunc: Handler for displaying a note page
func ShowPostPage(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Extract note ID from URL parameter
        id := c.Param("id")
        postIDInt, err := strconv.Atoi(id)
        if err != nil {
            log.Printf("Invalid post ID: %v", err)
            c.HTML(http.StatusBadRequest, "post.html", gin.H{"Error": "Invalid post ID"})
            return
        }

        // Fetch note details
        var note Note
        query := `SELECT notes.id, notes.title, notes.content, notes.category, notes.created_at, notes.user_id, users.username, users.profile_picture,
                  COALESCE(like_counts.like_count, 0) as likes,
                  COALESCE(dislike_counts.dislike_count, 0) as dislikes,
                  COALESCE(reply_counts.reply_count, 0) as replies
                  FROM notes 
                  LEFT JOIN users ON notes.user_id = users.id 
                  LEFT JOIN (SELECT post_id, COUNT(*) as like_count FROM likes GROUP BY post_id) like_counts ON notes.id = like_counts.post_id
                  LEFT JOIN (SELECT post_id, COUNT(*) as dislike_count FROM dislikes GROUP BY post_id) dislike_counts ON notes.id = dislike_counts.post_id
                  LEFT JOIN (SELECT post_id, COUNT(*) as reply_count FROM replies GROUP BY post_id) reply_counts ON notes.id = reply_counts.post_id
                  WHERE notes.id = ?`
        err = db.QueryRow(query, postIDInt).Scan(&note.ID, &note.Title, &note.Content, &note.Category, &note.CreatedAt, &note.UserID, &note.Username, &note.ProfilePicture, &note.Likes, &note.Dislikes, &note.Replies)
        if err == sql.ErrNoRows {
            log.Printf("Post not found for ID: %d", postIDInt)
            c.HTML(http.StatusNotFound, "404.html", nil)
            return
        }
        if err != nil {
            log.Printf("Failed to fetch post: %v", err)
            c.HTML(http.StatusInternalServerError, "post.html", gin.H{"Error": "Failed to fetch post"})
            return
        }

        // Calculate days since post creation
        note.DaysAgo = int(time.Since(note.CreatedAt).Hours() / 24)

        // Fetch categories for sidebar
        categories := getCategories(db)
        if categories == nil {
            log.Printf("Categories returned nil, using empty slice")
            categories = []Category{}
        }

        // Fetch replies for the note
        var replies []Reply
        repliesQuery := `SELECT replies.id, replies.post_id, replies.user_id, replies.content, replies.created_at, users.username, users.profile_picture,
                        COALESCE(reply_like_counts.like_count, 0) as likes,
                        COALESCE(reply_dislike_counts.dislike_count, 0) as dislikes
                        FROM replies 
                        LEFT JOIN users ON replies.user_id = users.id 
                        LEFT JOIN (SELECT reply_id, COUNT(*) as like_count FROM reply_likes GROUP BY reply_id) reply_like_counts ON replies.id = reply_like_counts.reply_id
                        LEFT JOIN (SELECT reply_id, COUNT(*) as dislike_count FROM reply_dislikes GROUP BY reply_id) reply_dislike_counts ON replies.id = reply_dislike_counts.reply_id
                        WHERE replies.post_id = ? 
                        ORDER BY replies.created_at ASC`
        replyRows, err := db.Query(repliesQuery, postIDInt)
        if err != nil {
            log.Printf("Failed to fetch replies: %v", err)
            c.HTML(http.StatusInternalServerError, "post.html", gin.H{
                "Error":          "Failed to fetch replies",
                "PostID":        note.ID,
                "PostTitle":     note.Title,
                "PostContent":   note.Content,
                "Category":      note.Category,
                "CreatedAt":     note.CreatedAt,
                "DaysAgo":       note.DaysAgo,
                "Categories":    categories,
                "replies":       note.Replies,
                "likes":         note.Likes,
                "dislikes":      note.Dislikes,
                "Replies":       []Reply{},
                "user":          nil,
                "username":      note.Username,
                "UserID":        note.UserID,
                "ProfilePicture": note.ProfilePicture,
                "Notifications":  []Notification{},
                "NotificationCount": 0,
            })
            return
        }
        defer replyRows.Close()

        for replyRows.Next() {
            var reply Reply
            if err := replyRows.Scan(&reply.ID, &reply.PostID, &reply.ReplyUserID, &reply.Content, &reply.CreatedAt, &reply.ReplyUsername, &reply.ReplyProfilePic, &reply.Likes, &reply.Dislikes); err != nil {
                log.Printf("Failed to scan reply: %v", err)
                c.HTML(http.StatusInternalServerError, "post.html", gin.H{
                    "Error":          "Failed to scan replies",
                    "PostID":        note.ID,
                    "PostTitle":     note.Title,
                    "PostContent":   note.Content,
                    "Category":      note.Category,
                    "CreatedAt":     note.CreatedAt,
                    "DaysAgo":       note.DaysAgo,
                    "Categories":    categories,
                    "replies":       note.Replies,
                    "likes":         note.Likes,
                    "dislikes":      note.Dislikes,
                    "Replies":       []Reply{},
                    "user":          nil,
                    "username":      note.Username,
                    "UserID":        note.UserID,
                    "ProfilePicture": note.ProfilePicture,
                    "Notifications":  []Notification{},
                    "NotificationCount": 0,
                })
                return
            }
            reply.DaysAgo = int(time.Since(reply.CreatedAt).Hours() / 24)
            replies = append(replies, reply)
        }

        // Get authenticated user from session
        user := getUserFromSession(db, c)

        // Fetch notifications for authenticated user
        var notifications []Notification
        var notificationCount int
        if user != nil {
            notifications = getUserNotifications(db, user.ID)
            notificationCount = getNotificationCount(db, user.ID)
            if notifications == nil {
                notifications = []Notification{}
            }
        }

        // Check for error query parameter
        errorMsg := c.Query("error")

        // Render the note page
        c.HTML(http.StatusOK, "post.html", gin.H{
            "PostID":            note.ID,
            "PostTitle":         note.Title,
            "PostContent":       note.Content,
            "Category":          note.Category,
            "CreatedAt":         note.CreatedAt,
            "DaysAgo":           note.DaysAgo,
            "Categories":        categories,
            "replies":           note.Replies,
            "likes":             note.Likes,
            "dislikes":          note.Dislikes,
            "Replies":           replies,
            "user":              user,
            "username":          note.Username,
            "UserID":            note.UserID,
            "ProfilePicture":    note.ProfilePicture,
            "Notifications":     notifications,
            "NotificationCount": notificationCount,
            "Error":             errorMsg,
        })
    }
}

// PreviewSharedNote displays a public note for preview without requiring authentication.
// Parameters:
//   - db: Database connection
// Returns:
//   - gin.HandlerFunc: Handler for previewing a shared note
func PreviewSharedNote(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract note ID from URL parameter
		id := c.Param("id")

		// Fetch public note details
		var note Note
		query := "SELECT id, title, content, category, created_at FROM notes WHERE id = ? AND is_public = 1"
		err := db.QueryRow(query, id).Scan(&note.ID, &note.Title, &note.Content, &note.Category, &note.CreatedAt)
		if err != nil {
			c.HTML(http.StatusNotFound, "404.html", nil)
			return
		}

		// Render the preview page
		c.HTML(http.StatusOK, "preview.html", note)
	}
}

// ToggleLike handles liking or unliking a note.
// Parameters:
//   - db: Database connection
// Returns:
//   - gin.HandlerFunc: Handler for toggling likes on a note
func ToggleLike(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        postID := c.Param("id")
        postIDInt, err := strconv.Atoi(postID)
        if err != nil {
            c.Redirect(http.StatusFound, "/?error=Invalid+post+ID")
            return
        }

        sessionToken, err := c.Cookie("session_token")
        if err != nil {
            c.Redirect(http.StatusFound, "/login?error=Please+login+to+like+posts")
            return
        }

        var userID int
        err = db.QueryRow("SELECT user_id FROM sessions WHERE session_token = ?", sessionToken).Scan(&userID)
        if err != nil {
            c.Redirect(http.StatusFound, "/login?error=Please+login+to+like+posts")
            return
        }

        tx, err := db.Begin()
        if err != nil {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+process+like", postIDInt))
            return
        }
        defer tx.Rollback()

        var existingID int
        var likeExists, dislikeExists bool
        err = tx.QueryRow("SELECT id FROM likes WHERE post_id = ? AND user_id = ?", postIDInt, userID).Scan(&existingID)
        if err == nil {
            likeExists = true
        } else if err != sql.ErrNoRows {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Database+error+checking+likes", postIDInt))
            return
        }

        err = tx.QueryRow("SELECT id FROM dislikes WHERE post_id = ? AND user_id = ?", postIDInt, userID).Scan(&existingID)
        if err == nil {
            dislikeExists = true
        } else if err != sql.ErrNoRows {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Database+error+checking+dislikes", postIDInt))
            return
        }

        if !likeExists && !dislikeExists {
            _, err = tx.Exec("INSERT INTO likes (post_id, user_id) VALUES (?, ?)", postIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+like+post", postIDInt))
                return
            }

            var postOwnerID int
            var postTitle string
            err = tx.QueryRow("SELECT user_id, title FROM notes WHERE id = ?", postIDInt).Scan(&postOwnerID, &postTitle)
            if err == sql.ErrNoRows {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Post+not+found", postIDInt))
                return
            }
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+fetch+post+details", postIDInt))
                return
            }
            if postOwnerID != userID {
                message := fmt.Sprintf("Your post '%s' received a like", postTitle)
                createNotification(tx, postOwnerID, "post_like", message, postIDInt, nil)
            }
        } else if likeExists {
            _, err = tx.Exec("DELETE FROM likes WHERE post_id = ? AND user_id = ?", postIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+remove+like", postIDInt))
                return
            }
        } else if dislikeExists {
            _, err = tx.Exec("DELETE FROM dislikes WHERE post_id = ? AND user_id = ?", postIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+remove+dislike", postIDInt))
                return
            }
            _, err = tx.Exec("INSERT INTO likes (post_id, user_id) VALUES (?, ?)", postIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+like+post", postIDInt))
                return
            }
        }

        if err := tx.Commit(); err != nil {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+commit+transaction", postIDInt))
            return
        }

        c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d", postIDInt))
    }
}

// ToggleDisLike handles liking or unliking a note.
// Parameters:
//   - db: Database connection
// Returns:
//   - gin.HandlerFunc: Handler for toggling likes on a note
func ToggleDisLike(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Extract and validate post ID
        postID := c.Param("id")
        postIDInt, err := strconv.Atoi(postID)
        if err != nil {
            c.Redirect(http.StatusFound, "/?error=Invalid+post+ID")
            return
        }

        // Get authenticated user ID from session
        sessionToken, err := c.Cookie("session_token")
        if err != nil {
            c.Redirect(http.StatusFound, "/login?error=Please+login+to+dislike+posts")
            return
        }

        var userID int
        err = db.QueryRow("SELECT user_id FROM sessions WHERE session_token = ?", sessionToken).Scan(&userID)
        if err != nil {
            c.Redirect(http.StatusFound, "/login?error=Please+login+to+dislike+posts")
            return
        }

        // Start transaction
        tx, err := db.Begin()
        if err != nil {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+process+dislike", postIDInt))
            return
        }
        defer tx.Rollback()

        // Check for existing like or dislike
        var existingID int
        var likeExists, dislikeExists bool
        err = tx.QueryRow("SELECT id FROM likes WHERE post_id = ? AND user_id = ?", postIDInt, userID).Scan(&existingID)
        if err == nil {
            likeExists = true
        } else if err != sql.ErrNoRows {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Database+error+checking+likes", postIDInt))
            return
        }

        err = tx.QueryRow("SELECT id FROM dislikes WHERE post_id = ? AND user_id = ?", postIDInt, userID).Scan(&existingID)
        if err == nil {
            dislikeExists = true
        } else if err != sql.ErrNoRows {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Database+error+checking+dislikes", postIDInt))
            return
        }

        if !likeExists && !dislikeExists {
            // Add dislike
            _, err = tx.Exec("INSERT INTO dislikes (post_id, user_id) VALUES (?, ?)", postIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+dislike+post", postIDInt))
                return
            }

            // Create notification for post owner
            var postOwnerID int
            var postTitle string
            err = tx.QueryRow("SELECT user_id, title FROM notes WHERE id = ?", postIDInt).Scan(&postOwnerID, &postTitle)
            if err == sql.ErrNoRows {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Post+not+found", postIDInt))
                return
            }
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+fetch+post+details", postIDInt))
                return
            }
            if postOwnerID != userID {
                message := fmt.Sprintf("Your post '%s' received a dislike", postTitle)
                createNotification(tx, postOwnerID, "post_dislike", message, postIDInt, nil)
            }
        } else if dislikeExists {
            // Remove dislike
            _, err = tx.Exec("DELETE FROM dislikes WHERE post_id = ? AND user_id = ?", postIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+remove+dislike", postIDInt))
                return
            }
        } else if likeExists {
            // Remove like and add dislike
            _, err = tx.Exec("DELETE FROM likes WHERE post_id = ? AND user_id = ?", postIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+remove+like", postIDInt))
                return
            }
            _, err = tx.Exec("INSERT INTO dislikes (post_id, user_id) VALUES (?, ?)", postIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+dislike+post", postIDInt))
                return
            }
        }

        // Commit transaction
        if err := tx.Commit(); err != nil {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+commit+transaction", postIDInt))
            return
        }

        // Redirect back to the post page
        c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d", postIDInt))
    }
}

// CreateReply handles the submission of a new reply to a note.
// Parameters:
//   - db: Database connection
// Returns:
//   - gin.HandlerFunc: Handler for creating a reply
func CreateReply(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract note ID and reply content from request
		postID := c.Param("id")
		content := c.PostForm("reply")

		// Validate reply content
		if content == "" {
			c.Redirect(http.StatusSeeOther, "/post/"+postID)
			return
		}

		// Get authenticated user ID from session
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

		// Insert reply into database
		_, err = db.Exec("INSERT INTO replies (post_id, user_id, content) VALUES (?, ?, ?)", postID, userID, content)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create reply"})
		 return
		}

		// Create notification for note owner
		var postOwnerID int
		var postTitle string
		err = db.QueryRow("SELECT user_id, title FROM notes WHERE id = ?", postID).Scan(&postOwnerID, &postTitle)
		if err == nil && postOwnerID != userID {
			message := fmt.Sprintf("Your post '%s' received a new reply", postTitle)
			postIDInt, _ := strconv.Atoi(postID)
			createNotification(db, postOwnerID, "post_reply", message, postIDInt, nil)
		}

		// Redirect to the note page
		c.Redirect(http.StatusSeeOther, "/post/"+postID)
	}
}

// ToggleReplyLike handles liking or unliking a reply.
// Parameters:
//   - db: Database connection
// Returns:
//   - gin.HandlerFunc: Handler for toggling likes on a reply
func ToggleReplyLike(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        replyID := c.Param("id")
        replyIDInt, err := strconv.Atoi(replyID)
        if err != nil {
            log.Printf("Invalid reply ID: %v", err)
            c.Redirect(http.StatusFound, "/?error=Invalid+reply+ID")
            return
        }

        sessionToken, err := c.Cookie("session_token")
        if err != nil {
            c.Redirect(http.StatusFound, "/login?error=Please+login+to+like+replies")
            return
        }

        var userID int
        err = db.QueryRow("SELECT user_id FROM sessions WHERE session_token = ?", sessionToken).Scan(&userID)
        if err != nil {
            c.Redirect(http.StatusFound, "/login?error=Please+login+to+like+replies")
            return
        }

        tx, err := db.Begin()
        if err != nil {
            log.Printf("Failed to start transaction: %v", err)
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+process+like", replyIDInt))
            return
        }
        defer tx.Rollback()

        var existingID int
        var likeExists, dislikeExists bool
        err = tx.QueryRow("SELECT id FROM reply_likes WHERE reply_id = ? AND user_id = ?", replyIDInt, userID).Scan(&existingID)
        if err == nil {
            likeExists = true
        } else if err != sql.ErrNoRows {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Database+error+checking+likes", replyIDInt))
            return
        }

        err = tx.QueryRow("SELECT id FROM reply_dislikes WHERE reply_id = ? AND user_id = ?", replyIDInt, userID).Scan(&existingID)
        if err == nil {
            dislikeExists = true
        } else if err != sql.ErrNoRows {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Database+error+checking+dislikes", replyIDInt))
            return
        }

        var postID int
        err = tx.QueryRow("SELECT post_id FROM replies WHERE id = ?", replyIDInt).Scan(&postID)
        if err == sql.ErrNoRows {
            c.Redirect(http.StatusFound, "/?error=Reply+not+found")
            return
        }
        if err != nil {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+fetch+reply+details", postID))
            return
        }

        if !likeExists && !dislikeExists {
            _, err = tx.Exec("INSERT INTO reply_likes (reply_id, user_id) VALUES (?, ?)", replyIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+like+reply", postID))
                return
            }

            var replyOwnerID int
            var replyContent string
            err = tx.QueryRow("SELECT user_id, content FROM replies WHERE id = ?", replyIDInt).Scan(&replyOwnerID, &replyContent)
            if err == nil && replyOwnerID != userID {
                message := fmt.Sprintf("Your reply '%s' received a like", replyContent)
                createNotification(tx, replyOwnerID, "reply_like", message, postID, &replyIDInt)
            }
        } else if likeExists {
            _, err = tx.Exec("DELETE FROM reply_likes WHERE reply_id = ? AND user_id = ?", replyIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+remove+like", postID))
                return
            }
        } else if dislikeExists {
            _, err = tx.Exec("DELETE FROM reply_dislikes WHERE reply_id = ? AND user_id = ?", replyIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+remove+dislike", postID))
                return
            }
            _, err = tx.Exec("INSERT INTO reply_likes (reply_id, user_id) VALUES (?, ?)", replyIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+like+reply", postID))
                return
            }
        }

        if err := tx.Commit(); err != nil {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+commit+transaction", postID))
            return
        }

        c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d", postID))
    }
}

func ToggleReplyDisLike(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        replyID := c.Param("id")
        replyIDInt, err := strconv.Atoi(replyID)
        if err != nil {
            log.Printf("Invalid reply ID: %v", err)
            c.Redirect(http.StatusFound, "/?error=Invalid+reply+ID")
            return
        }

        sessionToken, err := c.Cookie("session_token")
        if err != nil {
            c.Redirect(http.StatusFound, "/login?error=Please+login+to+dislike+replies")
            return
        }

        var userID int
        err = db.QueryRow("SELECT user_id FROM sessions WHERE session_token = ?", sessionToken).Scan(&userID)
        if err != nil {
            c.Redirect(http.StatusFound, "/login?error=Please+login+to+dislike+replies")
            return
        }

        tx, err := db.Begin()
        if err != nil {
            log.Printf("Failed to start transaction: %v", err)
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+process+dislike", replyIDInt))
            return
        }
        defer tx.Rollback()

        var existingID int
        var likeExists, dislikeExists bool
        err = tx.QueryRow("SELECT id FROM reply_likes WHERE reply_id = ? AND user_id = ?", replyIDInt, userID).Scan(&existingID)
        if err == nil {
            likeExists = true
        } else if err != sql.ErrNoRows {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Database+error+checking+likes", replyIDInt))
            return
        }

        err = tx.QueryRow("SELECT id FROM reply_dislikes WHERE reply_id = ? AND user_id = ?", replyIDInt, userID).Scan(&existingID)
        if err == nil {
            dislikeExists = true
        } else if err != sql.ErrNoRows {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Database+error+checking+dislikes", replyIDInt))
            return
        }

        var postID int
        err = tx.QueryRow("SELECT post_id FROM replies WHERE id = ?", replyIDInt).Scan(&postID)
        if err == sql.ErrNoRows {
            c.Redirect(http.StatusFound, "/?error=Reply+not+found")
            return
        }
        if err != nil {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+fetch+reply+details", postID))
            return
        }

        if !likeExists && !dislikeExists {
            _, err = tx.Exec("INSERT INTO reply_dislikes (reply_id, user_id) VALUES (?, ?)", replyIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+dislike+reply", postID))
                return
            }

            var replyOwnerID int
            var replyContent string
            err = tx.QueryRow("SELECT user_id, content FROM replies WHERE id = ?", replyIDInt).Scan(&replyOwnerID, &replyContent)
            if err == nil && replyOwnerID != userID {
                message := fmt.Sprintf("Your reply '%s' received a dislike", replyContent)
                createNotification(tx, replyOwnerID, "reply_dislike", message, postID, &replyIDInt)
            }
        } else if dislikeExists {
            _, err = tx.Exec("DELETE FROM reply_dislikes WHERE reply_id = ? AND user_id = ?", replyIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+remove+dislike", postID))
                return
            }
        } else if likeExists {
            _, err = tx.Exec("DELETE FROM reply_likes WHERE reply_id = ? AND user_id = ?", replyIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+remove+like", postID))
                return
            }
            _, err = tx.Exec("INSERT INTO reply_dislikes (reply_id, user_id) VALUES (?, ?)", replyIDInt, userID)
            if err != nil {
                c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+dislike+reply", postID))
                return
            }
        }

        if err := tx.Commit(); err != nil {
            c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d?error=Failed+to+commit+transaction", postID))
            return
        }

        c.Redirect(http.StatusFound, fmt.Sprintf("/post/%d", postID))
    }
}

// createNotification creates a new notification for a user.
// Parameters:
//   - execer: Database executor (can be *sql.DB or *sql.Tx)
//   - userID: ID of the user receiving the notification
//   - notifType: Type of notification (e.g., "post_like", "reply_like")
//   - message: Notification message content
//   - postID: ID of the associated note
//   - replyID: Optional ID of the associated reply
type execer interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
}

func createNotification(ex execer, userID int, notifType, message string, postID int, replyID *int) {
	_, err := ex.Exec(`INSERT INTO notifications (user_id, type, message, post_id, reply_id, created_at, is_read) 
					  VALUES (?, ?, ?, ?, ?, ?, ?)`,
		userID, notifType, message, postID, replyID, time.Now(), false)
	if err != nil {
		// Log error but continue execution
		return
	}
}

// getUserNotifications retrieves the latest notifications for a user.
// Parameters:
//   - db: Database connection
//   - userID: ID of the user
// Returns:
//   - []Notification: List of up to 10 recent notifications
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

		// Handle nullable reply ID
		if replyID.Valid {
			val := int(replyID.Int64)
			notif.ReplyID = &val
		}

		// Calculate human-readable time ago
		hours := int(time.Since(notif.CreatedAt).Hours())
		if hours < 1 {
			notif.TimeAgo = "Just now"
		} else if hours < 24 {
			notif.TimeAgo = fmt.Sprintf("%d hours ago", hours)
		} else {
			days := hours / 24
			notif.TimeAgo = fmt.Sprintf("%d days ago", days)
		}

		// Set notification link URL
		notif.LinkURL = fmt.Sprintf("/post/%d", notif.PostID)
		notifications = append(notifications, notif)
	}

	return notifications
}

// getNotificationCount retrieves the count of unread notifications for a user.
// Parameters:
//   - db: Database connection
//   - userID: ID of the user
// Returns:
//   - int: Number of unread notifications
func getNotificationCount(db *sql.DB, userID int) int {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = ?", userID, false).Scan(&count)
	if err != nil {
		return 0
	}
	return count
}