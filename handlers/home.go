package handlers

import (
	//"context"
	"database/sql"
	"fmt"
	"html/template"
	"literary-lions/cookiejar"
	"net/http"
	"strconv"
	"strings"
	"time"
	"sync"
	"log"
	"io"

	"github.com/google/uuid"
)

// Note represents a single note (post) in the system.
type Note struct {
	ID             int       `json:"id"`              // Unique identifier for the note
	Title          string    `json:"title"`           // Title of the note
	Content        string    `json:"content"`         // Content body of the note
	Category       string    `json:"category"`        // Category the note belongs to
	CreatedAt      time.Time `json:"created_at"`      // Timestamp when the note was created
	IsPublic       bool      `json:"is_public"`       // Indicates if the note is publicly accessible
	Replies        int       `json:"replies"`         // Number of replies to the note
	Likes          int       `json:"likes"`           // Number of likes on the note
	Dislikes       int       `json:"dislikes"`        // Number of dislikes on the note
	UserID         int       `json:"user_id"`         // ID of the user who created the note
	Username       string    `json:"username"`        // Username of the note's creator
	ProfilePicture string    `json:"profile_picture"` // URL or path to the creator's profile picture
}

// Reply represents a reply to a note.
type Reply struct {
	ID              int       `json:"id"`                // Unique identifier for the reply
	PostID          int       `json:"post_id"`           // ID of the note being replied to
	ReplyUserID     int       `json:"reply_user_id"`     // ID of the user who posted the reply
	Content         string    `json:"content"`           // Content of the reply
	CreatedAt       time.Time `json:"created_at"`        // Timestamp when the reply was created
	DaysAgo         int       `json:"days_ago"`          // Days since the reply was posted
	Likes           int       `json:"likes"`             // Number of likes on the reply
	Dislikes        int       `json:"dislikes"`          // Number of dislikes on the reply
	ReplyUsername   string    `json:"reply_username"`    // Username of the reply's author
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
/*type Notification struct {
	ID        int       `json:"id"`                 // Unique identifier for the notification
	UserID    int       `json:"user_id"`            // ID of the user receiving the notification
	Type      string    `json:"type"`               // Type of notification (e.g., "post_like", "reply_like", "post_reply")
	Message   string    `json:"message"`            // Notification message content
	PostID    int       `json:"post_id"`            // ID of the associated note
	ReplyID   *int      `json:"reply_id,omitempty"` // ID of the associated reply (optional)
	CreatedAt time.Time `json:"created_at"`         // Timestamp when the notification was created
	IsRead    bool      `json:"is_read"`            // Indicates if the notification has been read
	TimeAgo   string    `json:"time_ago"`           // Human-readable time since notification creation
	LinkURL   string    `json:"link_url"`           // URL to the related content
}*/
type Notification struct {
    ID        int
    Type      string
    Message   string
    PostID    int
    ReplyID   *int
    CreatedAt time.Time
    IsRead    bool
    DaysAgo   int
}

// Global templates variable, initialized in main.go
var templates *template.Template

// InitTemplates sets the global templates variable
func InitTemplates(tmpl *template.Template) {
	templates = tmpl
}

// CSRF token storage
var (
	csrfTokens     = make(map[string]bool)
	csrfTokensLock sync.Mutex
)

func storeCSRFToken(token string) {
	csrfTokensLock.Lock()
	defer csrfTokensLock.Unlock()
	csrfTokens[token] = true
}

func validateCSRFToken(token string, r *http.Request) bool {
	csrfTokensLock.Lock()
	defer csrfTokensLock.Unlock()
	if _, exists := csrfTokens[token]; exists {
		delete(csrfTokens, token) // Single-use token
		return true
	}
	return false
}


// getUserFromSession retrieves the authenticated user from the request context.
// Parameters:
//   - r: HTTP request containing the context
//
// Returns:
//   - *User: Pointer to the authenticated user, or nil if not authenticated
func getUserFromSession(r *http.Request) *User {
	user, ok := cookiejar.GetUserFromContext(r)
	if !ok {
		return nil
	}
	return &User{
		ID:             user.ID,
		Username:       sql.NullString{String: user.Username, Valid: user.Username != ""},
		ProfilePicture: sql.NullString{String: user.ProfilePicture, Valid: user.ProfilePicture != ""},
		Bio:            sql.NullString{String: "", Valid: false}, // Bio not included in cookiejar.User
	}
}

// ShowCreateNotePage renders the page for creating a new note.
// Parameters:
//   - db: Database connection
//
// Returns:
//   - http.HandlerFunc: Handler for the create note page
func ShowCreateNotePage(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        log.Printf("ShowCreateNotePage: Method=%s, URL=%s", r.Method, r.URL.Path)
        if r.Method != http.MethodGet {
            http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
            return
        }
        // Get authenticated user from session
        user := getUserFromSession(r)
        if user == nil {
            http.Redirect(w, r, "/login", http.StatusSeeOther)
            return
        }

        // Fetch categories and notifications
        categories := getCategories(db)
        var notifications []Notification
        var notificationCount int
        if user != nil {
            notifications = getUserNotifications(db, user.ID)
            notificationCount = getNotificationCount(db, user.ID)
        }

        // Generate CSRF token
        csrfToken := uuid.NewString()
        storeCSRFToken(csrfToken)

        // Render the create note page
        tmpl := templates.Lookup("create_n.html")
        if tmpl == nil {
            log.Printf("ShowCreateNotePage: Template create_n.html not found")
            http.Error(w, "Internal Server Error: Template not found", http.StatusInternalServerError)
            return
        }
        data := map[string]interface{}{
            "Categories":       categories,
            "user":             user,
            "Notifications":    notifications,
            "NotificationCount": notificationCount,
            "CSRFToken":        csrfToken,
        }
        w.Header().Set("Content-Type", "text/html; charset=utf-8")
        if err := tmpl.Execute(w, data); err != nil {
            log.Printf("ShowCreateNotePage: Error rendering create_n.html: %v", err)
            w.WriteHeader(http.StatusInternalServerError)
            io.WriteString(w, "Internal Server Error")
        }
    }
}

// ShowFilterSearchPage renders the page for filtering and searching notes.
// Parameters:
//   - db: Database connection
//
// Returns:
//   - http.HandlerFunc: Handler for the filter/search page
func ShowFilterSearchPage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		// Fetch categories for the filter dropdown
		categories := getCategories(db)
		// Get authenticated user from session
		user := getUserFromSession(r)
		// Render the filter/search page
		tmpl := templates.Lookup("filter_search.html")
		data := map[string]interface{}{
			"Categories": categories,
			"user":       user,
		}
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

// CreateNote handles the creation of a new note, including tag processing.
// Parameters:
//   - db: Database connection
//
// Returns:
//   - http.HandlerFunc: Handler for creating a new note
func CreateNote(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		// Validate CSRF token
		if err := r.ParseForm(); err != nil {
			renderError(w, "Bad Request")
			return
		}
		csrfToken := r.FormValue("csrf_token")
		if !validateCSRFToken(csrfToken, r) {
			renderError(w, "Invalid CSRF token")
			return
		}

		// Get authenticated user ID from context
		userID, ok := cookiejar.GetUserIDFromContext(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Extract form data
		title := r.FormValue("title")
		content := r.FormValue("content")
		category := r.FormValue("category")
		isPublic := r.FormValue("is_public") == "on"
		tags := r.FormValue("tags")
		if title == "" || content == "" || category == "" {
			renderError(w, "Title, content, and category are required")
			return
		}

		// Begin database transaction
		tx, err := db.Begin()
		if err != nil {
			log.Printf("Error starting transaction: %v", err)
			renderError(w, "Failed to start transaction")
			return
		}

		// Insert note into database
		result, err := tx.Exec(`INSERT INTO notes (title, content, category, is_public, user_id, created_at) 
		                        VALUES (?, ?, ?, ?, ?, ?)`,
			title, content, category, isPublic, userID, time.Now())
		if err != nil {
			tx.Rollback()
			log.Printf("Error creating note: %v", err)
			renderError(w, "Failed to create post")
			return
		}

		// Retrieve the ID of the newly created note
		noteID, err := result.LastInsertId()
		if err != nil {
			tx.Rollback()
			log.Printf("Error getting note ID: %v", err)
			renderError(w, "Failed to get note ID")
			return
		}

		// Process and store tags
		if tags != "" {
			tagList := strings.Split(tags, ",")
			for _, tag := range tagList {
				tag = strings.TrimSpace(strings.ToLower(tag))
				if tag == "" {
					continue
				}
				var tagID int
				err = tx.QueryRow("SELECT id FROM tags WHERE name = ?", tag).Scan(&tagID)
				if err == sql.ErrNoRows {
					// Create new tag
					tagResult, err := tx.Exec("INSERT INTO tags (name, created_at) VALUES (?, ?)", tag, time.Now())
					if err != nil {
						tx.Rollback()
						log.Printf("Error creating tag: %v", err)
						renderError(w, "Failed to create tag")
						return
					}
					tagID64, err := tagResult.LastInsertId()
					if err != nil {
						tx.Rollback()
						log.Printf("Error getting tag ID: %v", err)
						renderError(w, "Failed to get tag ID")
						return
					}
					tagID = int(tagID64)
				} else if err != nil {
					tx.Rollback()
					log.Printf("Error checking tag: %v", err)
					renderError(w, "Failed to check tag")
					return
				}
				// Associate tag with note
				_, err = tx.Exec("INSERT INTO note_tags (note_id, tag_id, created_at) VALUES (?, ?, ?)", noteID, tagID, time.Now())
				if err != nil {
					tx.Rollback()
					log.Printf("Error associating tag with note: %v", err)
					renderError(w, "Failed to associate tag with note")
					return
				}
			}
		}

		// Commit transaction
		if err := tx.Commit(); err != nil {
			log.Printf("Error committing transaction: %v", err)
			renderError(w, "Failed to commit transaction")
			return
		}

		// Redirect to homepage
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// ListNotes retrieves and displays a list of notes based on filter and category parameters.
// Parameters:
//   - db: Database connection
//
// Returns:
//   - http.HandlerFunc: Handler for listing notes
func ListNotes(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        log.Printf("ListNotes: Method=%s, URL=%s", r.Method, r.URL.Path)
        if r.Method != http.MethodGet {
            http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
            return
        }
        // Get query parameters for filtering
        query := r.URL.Query()
        filterType := query.Get("filter")
        if filterType == "" {
            filterType = "latest"
        }
        category := query.Get("category")
        user := getUserFromSession(r)

        var notes []Note

        // Handle "liked" filter for authenticated users
        if filterType == "liked" && user != nil {
            query := `SELECT notes.id, notes.title, notes.content, notes.category, notes.is_public, notes.created_at, notes.user_id, users.username, users.profile_picture,
                      COALESCE(like_counts.like_count, 0) as likes,
                      COALESCE(dislike_counts.dislike_count, 0) as dislikes,
                      COALESCE(reply_counts.reply_count, 0) as replies
                      FROM notes 
                      LEFT JOIN users ON notes.user_id = users.id 
                      LEFT JOIN likes ON notes.id = likes.post_id AND likes.user_id = ?
                      LEFT JOIN (SELECT post_id, COUNT(*) as like_count FROM likes GROUP BY post_id) like_counts ON notes.id = like_counts.post_id
                      LEFT JOIN (SELECT post_id, COUNT(*) as dislike_count FROM dislikes GROUP BY post_id) dislike_counts ON notes.id = dislike_counts.post_id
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
                log.Printf("ListNotes: Error querying liked posts: %v", err)
                renderError(w, "Failed to retrieve liked posts")
                return
            }
            defer rows.Close()

            for rows.Next() {
                var note Note
                if err := rows.Scan(&note.ID, &note.Title, &note.Content, &note.Category, &note.IsPublic, &note.CreatedAt, &note.UserID, &note.Username, &note.ProfilePicture, &note.Likes, &note.Dislikes, &note.Replies); err != nil {
                    log.Printf("ListNotes: Error scanning liked posts: %v", err)
                    renderError(w, "Error while scanning liked posts")
                    return
                }
                notes = append(notes, note)
            }
        } else {
            // Handle other filters (latest, top, all)
            query := `SELECT notes.id, notes.title, notes.content, notes.category, notes.is_public, notes.created_at, notes.user_id, users.username, users.profile_picture,
                      COALESCE(like_counts.like_count, 0) as likes,
                      COALESCE(dislike_counts.dislike_count, 0) as dislikes,
                      COALESCE(reply_counts.reply_count, 0) as replies
                      FROM notes 
                      LEFT JOIN users ON notes.user_id = users.id 
                      LEFT JOIN (SELECT post_id, COUNT(*) as like_count FROM likes GROUP BY post_id) like_counts ON notes.id = like_counts.post_id
                      LEFT JOIN (SELECT post_id, COUNT(*) as dislike_count FROM dislikes GROUP BY post_id) dislike_counts ON notes.id = dislike_counts.post_id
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
                log.Printf("ListNotes: Error querying posts: %v", err)
                renderError(w, "Failed to retrieve posts")
                return
            }
            defer rows.Close()

            for rows.Next() {
                var note Note
                if err := rows.Scan(&note.ID, &note.Title, &note.Content, &note.Category, &note.IsPublic, &note.CreatedAt, &note.UserID, &note.Username, &note.ProfilePicture, &note.Likes, &note.Dislikes, &note.Replies); err != nil {
                    log.Printf("ListNotes: Error scanning posts: %v", err)
                    renderError(w, "Error while scanning posts")
                    return
                }
                notes = append(notes, note)
            }
        }

        // Fetch categories for sidebar
        categories := getCategories(db)

        // Get current category color if a category is selected
        var currentCategoryColor string
        if category != "" && category != "categories" {
            for _, cat := range categories {
                if cat.Name == category {
                    currentCategoryColor = cat.Color
                    break
                }
            }
        }

        // Fetch notifications for authenticated user
        var notifications []Notification
        var notificationCount int
        if user != nil {
            notifications = getUserNotifications(db, user.ID)
            notificationCount = getNotificationCount(db, user.ID)
        }

        // Render the homepage with notes and filters
        tmpl := templates.Lookup("home.html")
        if tmpl == nil {
            log.Printf("ListNotes: Template home.html not found")
            http.Error(w, "Internal Server Error: Template not found", http.StatusInternalServerError)
            return
        }
        data := map[string]interface{}{
            "Notes":                notes,
            "Categories":           categories,
            "CurrentFilter":        filterType,
            "CurrentCategory":      category,
            "CurrentCategoryColor": currentCategoryColor,
            "user":                 user,
            "Notifications":        notifications,
            "NotificationCount":    notificationCount,
        }
        w.Header().Set("Content-Type", "text/html; charset=utf-8")
        if err := tmpl.Execute(w, data); err != nil {
            log.Printf("ListNotes: Error rendering home.html: %v", err)
            w.WriteHeader(http.StatusInternalServerError)
            io.WriteString(w, "Internal Server Error")
        }
    }
}

// getCategories retrieves all categories from the database.
// Parameters:
//   - db: Database connection
//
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
//
// Returns:
//   - http.HandlerFunc: Handler for deleting a note
func DeleteNote(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		// Extract note ID from URL path
		id := strings.TrimPrefix(r.URL.Path, "/notes/")
		// Delete the note from the database
		_, err := db.Exec(`DELETE FROM notes WHERE id = ?`, id)
		if err != nil {
			renderError(w, "Failed to delete note")
			return
		}
		// Redirect to homepage
		http.Redirect(w, r, "/", http.StatusFound)
	}
}

// ShowPostPage displays a specific note and its replies.
// Parameters:
//   - db: Database connection
//
// Returns:
//   - http.HandlerFunc: Handler for displaying a note page
// ShowPostPage displays a specific note and its replies.
func ShowPostPage(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        log.Printf("ShowPostPage: Method=%s, URL=%s", r.Method, r.URL.Path)
        if r.Method != http.MethodGet {
            http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
            return
        }
        // Extract note ID from URL path
        parts := strings.Split(r.URL.Path, "/")
        if len(parts) < 3 {
            http.Error(w, "Invalid post ID", http.StatusBadRequest)
            return
        }
        id, err := strconv.Atoi(parts[2])
        if err != nil {
            http.Error(w, "Invalid post ID", http.StatusBadRequest)
            return
        }

        // Fetch note details
        var note Note
        query := `SELECT n.id, n.title, n.content, n.category, n.created_at, n.user_id, 
                         COALESCE(u.username, 'User'), COALESCE(u.profile_picture, '/assets/profiles/default_icon.png'),
                         COALESCE((SELECT COUNT(*) FROM likes WHERE post_id = n.id), 0),
                         COALESCE((SELECT COUNT(*) FROM dislikes WHERE post_id = n.id), 0),
                         COALESCE((SELECT COUNT(*) FROM replies WHERE post_id = n.id), 0)
                  FROM notes n 
                  LEFT JOIN users u ON n.user_id = u.id 
                  WHERE n.id = ? AND n.is_public = 1`
        err = db.QueryRow(query, id).Scan(&note.ID, &note.Title, &note.Content, &note.Category, &note.CreatedAt, 
            &note.UserID, &note.Username, &note.ProfilePicture, &note.Likes, &note.Dislikes, &note.Replies)
        if err == sql.ErrNoRows {
            tmpl := templates.Lookup("404.html")
            if tmpl == nil {
                log.Printf("ShowPostPage: Template 404.html not found")
                http.Error(w, "Internal Server Error: Template not found", http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusNotFound)
            if err := tmpl.Execute(w, nil); err != nil {
                log.Printf("ShowPostPage: Error rendering 404.html: %v", err)
                w.WriteHeader(http.StatusInternalServerError)
                io.WriteString(w, "Internal Server Error")
            }
            return
        }
        if err != nil {
            log.Printf("ShowPostPage: Error querying post: %v", err)
            http.Error(w, "Internal Server Error", http.StatusInternalServerError)
            return
        }

        // Fetch categories for sidebar
        categories := getCategories(db)

        // Fetch replies for the note
        var replies []Reply
        repliesQuery := `SELECT r.id, r.post_id, r.user_id, r.content, r.created_at, 
                               COALESCE(u.username, 'User'), COALESCE(u.profile_picture, '/assets/profiles/default_icon.png'),
                               COALESCE((SELECT COUNT(*) FROM reply_likes WHERE reply_id = r.id), 0),
                               COALESCE((SELECT COUNT(*) FROM reply_dislikes WHERE reply_id = r.id), 0)
                        FROM replies r 
                        LEFT JOIN users u ON r.user_id = u.id 
                        WHERE r.post_id = ? 
                        ORDER BY r.created_at ASC`
        replyRows, err := db.Query(repliesQuery, id)
        if err == nil {
            defer replyRows.Close()
            for replyRows.Next() {
                var reply Reply
                if err := replyRows.Scan(&reply.ID, &reply.PostID, &reply.ReplyUserID, &reply.Content, &reply.CreatedAt, 
                    &reply.ReplyUsername, &reply.ReplyProfilePic, &reply.Likes, &reply.Dislikes); err != nil {
                    log.Printf("ShowPostPage: Error scanning reply: %v", err)
                    continue
                }
                reply.DaysAgo = int(time.Since(reply.CreatedAt).Hours() / 24)
                replies = append(replies, reply)
            }
        }

        // Get authenticated user from session
        user := getUserFromSession(r)

        // Check if reply form should be shown
        showReplyForm := r.URL.Query().Get("reply") == "true"

        // Fetch notifications for authenticated user
        var notifications []Notification
        var notificationCount int
        if user != nil {
            notifications = getUserNotifications(db, user.ID)
            notificationCount = getNotificationCount(db, user.ID)
        }

        // Calculate days ago for the main post
        daysAgo := int(time.Since(note.CreatedAt).Hours() / 24)

        // Generate CSRF token
        csrfToken := uuid.NewString()
        storeCSRFToken(csrfToken)

        // Render the note page
        tmpl := templates.Lookup("post.html")
        if tmpl == nil {
            log.Printf("ShowPostPage: Template post.html not found")
            http.Error(w, "Internal Server Error: Template not found", http.StatusInternalServerError)
            return
        }
        data := map[string]interface{}{
            "PostID":           note.ID,
            "PostTitle":        note.Title,
            "PostContent":      note.Content,
            "Category":         note.Category,
            "CreatedAt":        note.CreatedAt,
            "Categories":       categories,
            "Replies":          note.Replies,
            "Likes":            note.Likes,
            "Dislikes":         note.Dislikes,
            "ReplyList":        replies,
            "user":             user,
            "Username":         note.Username,
            "UserID":           note.UserID,
            "ProfilePicture":   note.ProfilePicture,
            "Notifications":    notifications,
            "NotificationCount": notificationCount,
            "ShowReplyForm":    showReplyForm,
            "DaysAgo":          daysAgo,
            "CSRFToken":        csrfToken,
        }
        w.Header().Set("Content-Type", "text/html; charset=utf-8")
        if err := tmpl.Execute(w, data); err != nil {
            log.Printf("ShowPostPage: Error rendering post.html: %v", err)
            w.WriteHeader(http.StatusInternalServerError)
            io.WriteString(w, "Internal Server Error")
        }
    }
}

// PreviewSharedNote displays a public note for preview without requiring authentication.
// Parameters:
//   - db: Database connection
//
// Returns:
//   - http.HandlerFunc: Handler for previewing a shared note
func PreviewSharedNote(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		// Extract note ID from URL path
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 3 {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		// Fetch public note details
		var note Note
		query := `SELECT id, title, content, category, created_at 
		          FROM notes 
		          WHERE id = ? AND is_public = 1`
		err = db.QueryRow(query, id).Scan(&note.ID, &note.Title, &note.Content, &note.Category, &note.CreatedAt)
		if err == sql.ErrNoRows {
			tmpl := templates.Lookup("404.html")
			if err := tmpl.Execute(w, nil); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
		if err != nil {
			log.Printf("Error querying shared note: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Render the preview page
		tmpl := templates.Lookup("preview.html")
		if tmpl == nil {
			log.Printf("Template preview.html not found")
			http.Error(w, "Internal Server Error: Template not found", http.StatusInternalServerError)
			return
		}
		if err := tmpl.Execute(w, note); err != nil {
			log.Printf("Error rendering preview.html: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}
}

// ToggleLike handles liking or unliking a note.
// Parameters:
//   - db: Database connection
//
// Returns:
//   - http.HandlerFunc: Handler for toggling likes on a note
func ToggleLike(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		// Extract note ID from URL path
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 || parts[3] != "like" {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}
		postID, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		// Validate CSRF token
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		csrfToken := r.FormValue("csrf_token")
		if !validateCSRFToken(csrfToken, r) {
			http.Error(w, "Invalid CSRF token", http.StatusForbidden)
			return
		}

		// Get authenticated user ID from context
		userID, ok := cookiejar.GetUserIDFromContext(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Check if user has already liked the note
		var existingID int
		err = db.QueryRow("SELECT id FROM likes WHERE post_id = ? AND user_id = ?", postID, userID).Scan(&existingID)
		if err == sql.ErrNoRows {
			// Add like
			_, err = db.Exec("INSERT INTO likes (post_id, user_id, created_at) VALUES (?, ?, ?)", postID, userID, time.Now())
			if err != nil {
				log.Printf("Error adding like: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			// Remove dislike if exists
			_, err = db.Exec("DELETE FROM dislikes WHERE post_id = ? AND user_id = ?", postID, userID)
			if err != nil {
				log.Printf("Error removing dislike: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			// Create notification for note owner
			var postOwnerID int
			var postTitle string
			err = db.QueryRow("SELECT user_id, title FROM notes WHERE id = ?", postID).Scan(&postOwnerID, &postTitle)
			if err == nil && postOwnerID != userID {
				message := fmt.Sprintf("Your post '%s' received a like", postTitle)
				createNotification(db, postOwnerID, "post_like", message, postID, nil)
			}
		} else if err == nil {
			// Remove like
			_, err = db.Exec("DELETE FROM likes WHERE post_id = ? AND user_id = ?", postID, userID)
			if err != nil {
				log.Printf("Error removing like: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		} else {
			log.Printf("Error checking like: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Redirect back to the post
		http.Redirect(w, r, "/post/"+strconv.Itoa(postID), http.StatusSeeOther)
	}
}

// CreateReply handles the submission of a new reply to a note.
// Parameters:
//   - db: Database connection
//
// Returns:
//   - http.HandlerFunc: Handler for creating a reply
func CreateReply(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		// Extract note ID from URL path
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 || parts[3] != "reply" {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}
		postID, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		// Validate CSRF token
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		csrfToken := r.FormValue("csrf_token")
		if !validateCSRFToken(csrfToken, r) {
			http.Error(w, "Invalid CSRF token", http.StatusForbidden)
			return
		}

		// Get authenticated user ID from context
		userID, ok := cookiejar.GetUserIDFromContext(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Extract and validate reply content
		content := r.FormValue("reply")
		if content == "" {
			http.Redirect(w, r, "/post/"+strconv.Itoa(postID)+"?reply=true", http.StatusSeeOther)
			return
		}

		// Insert reply into database
		_, err = db.Exec("INSERT INTO replies (post_id, user_id, content, created_at) VALUES (?, ?, ?, ?)", 
			postID, userID, content, time.Now())
		if err != nil {
			log.Printf("Error creating reply: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Create notification for note owner
		var postOwnerID int
		var postTitle string
		err = db.QueryRow("SELECT user_id, title FROM notes WHERE id = ?", postID).Scan(&postOwnerID, &postTitle)
		if err == nil && postOwnerID != userID {
			message := fmt.Sprintf("Your post '%s' received a new reply", postTitle)
			createNotification(db, postOwnerID, "post_reply", message, postID, nil)
		}

		// Notify users who liked the post
		rows, err := db.Query("SELECT DISTINCT user_id FROM likes WHERE post_id = ? AND user_id != ?", postID, userID)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var likerID int
				if err := rows.Scan(&likerID); err == nil && likerID != postOwnerID {
					message := fmt.Sprintf("A post you liked, '%s', received a new reply", postTitle)
					createNotification(db, likerID, "post_reply", message, postID, nil)
				}
			}
		}

		// Redirect to the note page
		http.Redirect(w, r, "/post/"+strconv.Itoa(postID), http.StatusSeeOther)
	}
}

// ToggleReplyLike handles liking or unliking a reply.
// Parameters:
//   - db: Database connection
//
// Returns:
//   - http.HandlerFunc: Handler for toggling likes on a reply
func ToggleReplyLike(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		// Extract reply ID from URL path
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 || parts[3] != "like" {
			http.Error(w, "Invalid reply ID", http.StatusBadRequest)
			return
		}
		replyID, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Invalid reply ID", http.StatusBadRequest)
			return
		}

		// Validate CSRF token
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		csrfToken := r.FormValue("csrf_token")
		if !validateCSRFToken(csrfToken, r) {
			http.Error(w, "Invalid CSRF token", http.StatusForbidden)
			return
		}

		// Get authenticated user ID from context
		userID, ok := cookiejar.GetUserIDFromContext(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Get post ID for redirection
		var postID int
		err = db.QueryRow("SELECT post_id FROM replies WHERE id = ?", replyID).Scan(&postID)
		if err == sql.ErrNoRows {
			http.Error(w, "Reply not found", http.StatusNotFound)
			return
		}
		if err != nil {
			log.Printf("Error querying reply: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Check if user has already liked the reply
		var existingID int
		err = db.QueryRow("SELECT id FROM reply_likes WHERE reply_id = ? AND user_id = ?", replyID, userID).Scan(&existingID)
		if err == sql.ErrNoRows {
			// Add like
			_, err = db.Exec("INSERT INTO reply_likes (reply_id, user_id, created_at) VALUES (?, ?, ?)", replyID, userID, time.Now())
			if err != nil {
				log.Printf("Error adding reply like: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			// Remove dislike if exists
			_, err = db.Exec("DELETE FROM reply_dislikes WHERE reply_id = ? AND user_id = ?", replyID, userID)
			if err != nil {
				log.Printf("Error removing reply dislike: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			// Create notification for reply owner
			var replyOwnerID int
			var postTitle string
			err = db.QueryRow("SELECT r.user_id, n.title FROM replies r JOIN notes n ON r.post_id = n.id WHERE r.id = ?", replyID).Scan(&replyOwnerID, &postTitle)
			if err == nil && replyOwnerID != userID {
				message := fmt.Sprintf("Your reply to '%s' received a like", postTitle)
				createNotification(db, replyOwnerID, "reply_like", message, postID, &replyID)
			}
		} else if err == nil {
			// Remove like
			_, err = db.Exec("DELETE FROM reply_likes WHERE reply_id = ? AND user_id = ?", replyID, userID)
			if err != nil {
				log.Printf("Error removing reply like: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		} else {
			log.Printf("Error checking reply like: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Redirect back to the post
		http.Redirect(w, r, "/post/"+strconv.Itoa(postID), http.StatusSeeOther)
	}
}

// ToggleDislike handles disliking or undisliking a note.
// Parameters:
//   - db: Database connection
//
// Returns:
//   - http.HandlerFunc: Handler for toggling dislikes on a note
func ToggleDislike(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		// Extract note ID from URL path
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 || parts[3] != "dislike" {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}
		postID, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		// Validate CSRF token
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		csrfToken := r.FormValue("csrf_token")
		if !validateCSRFToken(csrfToken, r) {
			http.Error(w, "Invalid CSRF token", http.StatusForbidden)
			return
		}

		// Get authenticated user ID from context
		userID, ok := cookiejar.GetUserIDFromContext(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Check if user has already disliked the note
		var existingID int
		err = db.QueryRow("SELECT id FROM dislikes WHERE post_id = ? AND user_id = ?", postID, userID).Scan(&existingID)
		if err == sql.ErrNoRows {
			// Add dislike
			_, err = db.Exec("INSERT INTO dislikes (post_id, user_id, created_at) VALUES (?, ?, ?)", postID, userID, time.Now())
			if err != nil {
				log.Printf("Error adding dislike: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			// Remove like if exists
			_, err = db.Exec("DELETE FROM likes WHERE post_id = ? AND user_id = ?", postID, userID)
			if err != nil {
				log.Printf("Error removing like: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		} else if err == nil {
			// Remove dislike
			_, err = db.Exec("DELETE FROM dislikes WHERE post_id = ? AND user_id = ?", postID, userID)
			if err != nil {
				log.Printf("Error removing dislike: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		} else {
			log.Printf("Error checking dislike: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Redirect back to the post
		http.Redirect(w, r, "/post/"+strconv.Itoa(postID), http.StatusSeeOther)
	}
}

// ToggleReplyDislike handles disliking or undisliking a reply.
// Parameters:
//   - db: Database connection
//
// Returns:
//   - http.HandlerFunc: Handler for toggling dislikes on a reply
func ToggleReplyDislike(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		// Extract reply ID from URL path
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 || parts[3] != "dislike" {
			http.Error(w, "Invalid reply ID", http.StatusBadRequest)
			return
		}
		replyID, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Invalid reply ID", http.StatusBadRequest)
			return
		}

		// Validate CSRF token
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		csrfToken := r.FormValue("csrf_token")
		if !validateCSRFToken(csrfToken, r) {
			http.Error(w, "Invalid CSRF token", http.StatusForbidden)
			return
		}

		// Get authenticated user ID from context
	 userID, ok := cookiejar.GetUserIDFromContext(r)
	 if !ok {
		 http.Redirect(w, r, "/login", http.StatusSeeOther)
		 return
	 }
	 // Get post ID for redirection
	 var postID int
	 err = db.QueryRow("SELECT post_id FROM replies WHERE id = ?", replyID).Scan(&postID)
	 if err == sql.ErrNoRows {
		 http.Error(w, "Reply not found", http.StatusNotFound)
		 return
	 }
	 if err != nil {
		 log.Printf("Error querying reply: %v", err)
		 http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		 return
	 }
	 // Check if user has already disliked the reply
	 var existingID int
	 err = db.QueryRow("SELECT id FROM reply_dislikes WHERE reply_id = ? AND user_id = ?", replyID, userID).Scan(&existingID)
	 if err == sql.ErrNoRows {
		 // Add dislike
		 _, err = db.Exec("INSERT INTO reply_dislikes (reply_id, user_id, created_at) VALUES (?, ?, ?)", replyID, userID, time.Now())
		 if err != nil {
			 log.Printf("Error adding reply dislike: %v", err)
			 http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			 return
		 }
		 // Remove like if exists
		 _, err = db.Exec("DELETE FROM reply_likes WHERE reply_id = ? AND user_id = ?", replyID, userID)
		 if err != nil {
			 log.Printf("Error removing reply like: %v", err)
			 http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			 return
		 }
	 } else if err == nil {
		 // Remove dislike
		 _, err = db.Exec("DELETE FROM reply_dislikes WHERE reply_id = ? AND user_id = ?", replyID, userID)
		 if err != nil {
			 log.Printf("Error removing reply dislike: %v", err)
			 http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			 return
		 }
	 } else {
		 log.Printf("Error checking reply dislike: %v", err)
		 http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		 return
	 }
	 // Redirect back to the post
	 http.Redirect(w, r, "/post/"+strconv.Itoa(postID), http.StatusSeeOther)
	}
}

// createNotification creates a new notification for a user.
// Parameters:
//   - db: Database connection
//   - userID: ID of the user receiving the notification
//   - notifType: Type of notification (e.g., "post_like", "reply_like")
//   - message: Notification message content
//   - postID: ID of the associated note
//   - replyID: Optional ID of the associated reply
func createNotification(db *sql.DB, userID int, notifType, message string, postID int, replyID *int) {
	_, err := db.Exec(`INSERT INTO notifications (user_id, type, message, post_id, reply_id, created_at, is_read) 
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
//
// Returns:
//   - []Notification: List of up to 10 recent notifications
func getUserNotifications(db *sql.DB, userID int) []Notification {
    rows, err := db.Query(`
        SELECT id, type, message, post_id, reply_id, created_at, is_read
        FROM notifications
        WHERE user_id = ?
        ORDER BY created_at DESC`, userID)
    if err != nil {
        log.Printf("getUserNotifications: Error fetching notifications: %v", err)
        return nil
    }
    defer rows.Close()

    var notifications []Notification
    for rows.Next() {
        var n Notification
        var replyID sql.NullInt64
        if err := rows.Scan(&n.ID, &n.Type, &n.Message, &n.PostID, &replyID, &n.CreatedAt, &n.IsRead); err != nil {
            log.Printf("getUserNotifications: Error scanning notification: %v", err)
            continue
        }
        if replyID.Valid {
            rID := int(replyID.Int64)
            n.ReplyID = &rID
        }
        n.DaysAgo = int(time.Since(n.CreatedAt).Hours() / 24)
        notifications = append(notifications, n)
    }
    return notifications
}

// getNotificationCount retrieves the count of unread notifications for a user.
// Parameters:
//   - db: Database connection
//   - userID: ID of the user
//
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

// ShowNotificationsPage displays all notifications for the authenticated user.
func ShowNotificationsPage(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        log.Printf("ShowNotificationsPage: Method=%s, URL=%s", r.Method, r.URL.Path)
        if r.Method != http.MethodGet {
            http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
            return
        }

        // Get authenticated user ID from context
        userID, ok := cookiejar.GetUserIDFromContext(r)
        if !ok {
            log.Printf("ShowNotificationsPage: No user ID in context")
            http.Redirect(w, r, "/login", http.StatusSeeOther)
            return
        }

        // Fetch notifications for the user
        notifications := getUserNotifications(db, userID)

        // Fetch categories for sidebar
        categories := getCategories(db)

        // Get authenticated user from session
        user := getUserFromSession(r)

        // Fetch notification count for header
        var notificationCount int
        if user != nil {
            notificationCount = getNotificationCount(db, user.ID)
        }

        // Generate CSRF token for mark as read forms
        csrfToken := uuid.NewString()
        storeCSRFToken(csrfToken)

        // Render the notifications page
        tmpl := templates.Lookup("notifications.html")
        if tmpl == nil {
            log.Printf("ShowNotificationsPage: Template notifications.html not found")
            http.Error(w, "Internal Server Error: Template not found", http.StatusInternalServerError)
            return
        }

        data := map[string]interface{}{
            "Notifications":     notifications,
            "Categories":       categories,
            "user":             user,
            "NotificationCount": notificationCount,
            "CSRFToken":        csrfToken,
        }

        w.Header().Set("Content-Type", "text/html; charset=utf-8")
        if err := tmpl.Execute(w, data); err != nil {
            log.Printf("ShowNotificationsPage: Error rendering notifications.html: %v", err)
            // Simplified error handling to avoid superfluous WriteHeader
            w.WriteHeader(http.StatusInternalServerError)
            io.WriteString(w, "Internal Server Error")
        }
    }
}

// MarkNotificationRead marks a notification as read.
func MarkNotificationRead(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        log.Printf("MarkNotificationRead: Method=%s, URL=%s", r.Method, r.URL.Path)
        if r.Method != http.MethodPost {
            http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
            return
        }

        // Validate CSRF token
        if err := r.ParseForm(); err != nil {
            log.Printf("MarkNotificationRead: Error parsing form: %v", err)
            http.Error(w, "Bad Request", http.StatusBadRequest)
            return
        }
        csrfToken := r.FormValue("csrf_token")
        if !validateCSRFToken(csrfToken, r) {
            log.Printf("MarkNotificationRead: Invalid CSRF token")
            http.Error(w, "Invalid CSRF token", http.StatusForbidden)
            return
        }

        // Get authenticated user ID
        userID, ok := cookiejar.GetUserIDFromContext(r)
        if !ok {
            log.Printf("MarkNotificationRead: No user ID in context")
            http.Redirect(w, r, "/login", http.StatusSeeOther)
            return
        }

        // Extract notification ID
        parts := strings.Split(r.URL.Path, "/")
        if len(parts) < 3 {
            log.Printf("MarkNotificationRead: Invalid notification ID")
            http.Error(w, "Invalid notification ID", http.StatusBadRequest)
            return
        }
        notificationID, err := strconv.Atoi(parts[2])
        if err != nil {
            log.Printf("MarkNotificationRead: Invalid notification ID: %v", err)
            http.Error(w, "Invalid notification ID", http.StatusBadRequest)
            return
        }

        // Update notification as read
        _, err = db.Exec("UPDATE notifications SET is_read = ? WHERE id = ? AND user_id = ?", true, notificationID, userID)
        if err != nil {
            log.Printf("MarkNotificationRead: Error updating notification: %v", err)
            http.Error(w, "Failed to mark notification as read", http.StatusInternalServerError)
            return
        }

        // Redirect back to notifications page
        http.Redirect(w, r, "/notifications", http.StatusSeeOther)
    }
}

// renderError is a helper function to render an error page
func renderError(w http.ResponseWriter, message string) {
	tmpl := templates.Lookup("error.html")
	data := map[string]interface{}{"error": message}
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}