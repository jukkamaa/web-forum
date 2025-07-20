package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Search_Post defines the structure for post search results
type Search_Post struct {
	ID             int            `json:"id"`
	Title          string         `json:"title"`
	Content        string         `json:"content"`
	CreatedAt      time.Time      `json:"created_at"`
	Username       sql.NullString `json:"username"`
	ProfilePicture sql.NullString `json:"profile_picture"`
}

// Search_User defines the structure for user search results
type Search_User struct {
	ID             int            `json:"id"`
	Username       sql.NullString `json:"username"`
	ProfilePicture sql.NullString `json:"profile_picture"`
	Bio            sql.NullString `json:"bio"`
}

// SearchResult holds search results for posts and users
type SearchResult struct {
	Posts []Search_Post
	Users []Search_User
}

// SearchPage handles both basic and advanced search requests for posts and users
func SearchPage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Validate HTTP method
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.Method == http.MethodPost {
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Bad Request", http.StatusBadRequest)
				return
			}
		}

		// Get logged-in user from session
		user := getUserFromSession(r)

		// Fetch categories for the advanced filter dropdown
		categories := getCategories(db)

		// Initialize template data
		data := map[string]interface{}{
			"user":              user,
			"Categories":        categories,
			"Query":             "",
			"Type":              "posts",
			"NotificationCount": 0,
			"Notifications":     nil,
			"Page":             1,
		}

		// Handle GET or POST parameters
		query := r.URL.Query().Get("query")
		if query == "" && r.Method == http.MethodPost {
			query = r.FormValue("query")
		}
		query = strings.TrimSpace(query)

		// Get search type (posts or users)
		searchType := r.URL.Query().Get("type")
		if searchType == "" && r.Method == http.MethodPost {
			searchType = r.FormValue("type")
		}
		if searchType == "" {
			searchType = "posts"
		}

		// Get advanced filter parameters
		category := r.URL.Query().Get("category")
		if category == "" && r.Method == http.MethodPost {
			category = r.FormValue("category")
		}
		tags := r.URL.Query().Get("tags")
		if tags == "" && r.Method == http.MethodPost {
			tags = r.FormValue("tags")
		}
		postedBy := r.URL.Query().Get("posted_by")
		if postedBy == "" && r.Method == http.MethodPost {
			postedBy = r.FormValue("posted_by")
		}
		dateFilter := r.URL.Query().Get("date_filter")
		if dateFilter == "" && r.Method == http.MethodPost {
			dateFilter = r.FormValue("date_filter")
		}
		postedDate := r.URL.Query().Get("posted_date")
		if postedDate == "" && r.Method == http.MethodPost {
			postedDate = r.FormValue("posted_date")
		}

		// Handle pagination
		page := 1
		if pageStr := r.URL.Query().Get("page"); pageStr != "" {
			if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
				page = p
			}
		}
		limit := 5
		offset := (page - 1) * limit

		// Check if any search criteria are provided
		hasCriteria := query != "" || category != "" || tags != "" || postedBy != "" || (postedDate != "" && dateFilter != "")
		if !hasCriteria {
			data["Error"] = "Please provide at least one search criterion"
			tmpl := templates.Lookup("filter_search.html")
			if err := tmpl.Execute(w, data); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		var result SearchResult

		if searchType == "posts" {
			// Build SQL query for posts
			sqlQuery := `
                SELECT n.id, n.title, n.content, n.created_at, u.username, u.profile_picture
                FROM notes n
                LEFT JOIN users u ON n.user_id = u.id
                WHERE n.is_public = 1`
			args := []interface{}{}

			if query != "" {
				sqlQuery += ` AND (LOWER(n.title) LIKE ? OR LOWER(n.content) LIKE ?)`
				args = append(args, "%"+strings.ToLower(query)+"%", "%"+strings.ToLower(query)+"%")
			}
			if category != "" {
				sqlQuery += ` AND n.category = ?`
				args = append(args, category)
			}
			if tags != "" {
				tagList := strings.Split(tags, ",")
				for i, tag := range tagList {
					tagList[i] = strings.TrimSpace(strings.ToLower(tag))
				}
				sqlQuery += ` AND n.id IN (
                    SELECT nt.note_id
                    FROM note_tags nt
                    JOIN tags t ON nt.tag_id = t.id
                    WHERE t.name IN (` + strings.Repeat("?,", len(tagList)-1) + `?)
                )`
				for _, tag := range tagList {
					args = append(args, tag)
				}
			}
			if postedBy != "" {
				sqlQuery += ` AND n.user_id IN (SELECT id FROM users WHERE username = ?)`
				args = append(args, postedBy)
			}
			if postedDate != "" && dateFilter != "" {
				if _, err := time.Parse("2006-01-02", postedDate); err != nil {
					data["Error"] = "Invalid date format"
					tmpl := templates.Lookup("filter_search.html")
					if err := tmpl.Execute(w, data); err != nil {
						http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					}
					return
				}
				if dateFilter == "before" {
					sqlQuery += ` AND n.created_at < ?`
				} else if dateFilter == "after" {
					sqlQuery += ` AND n.created_at > ?`
				}
				args = append(args, postedDate)
			}
			sqlQuery += ` LIMIT ? OFFSET ?`
			args = append(args, limit, offset)

			// Execute query
			rows, err := db.Query(sqlQuery, args...)
			if err != nil {
				data["Error"] = "An error occurred while searching. Please try again."
				tmpl := templates.Lookup("filter_search.html")
				if err := tmpl.Execute(w, data); err != nil {
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				}
				return
			}
			defer rows.Close()

			for rows.Next() {
				var post Search_Post
				if err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.Username, &post.ProfilePicture); err != nil {
					continue
				}
				result.Posts = append(result.Posts, post)
			}
		} else if searchType == "users" {
			// Build SQL query for users
			sqlQuery := `SELECT id, username, profile_picture, bio FROM users WHERE 1=1`
			args := []interface{}{}
			if query != "" {
				sqlQuery += ` AND LOWER(username) LIKE ?`
				args = append(args, "%"+strings.ToLower(query)+"%")
			}
			sqlQuery += ` LIMIT ? OFFSET ?`
			args = append(args, limit, offset)

			// Execute query
			rows, err := db.Query(sqlQuery, args...)
			if err != nil {
				data["Error"] = "An error occurred while searching. Please try again."
				tmpl := templates.Lookup("filter_search.html")
				if err := tmpl.Execute(w, data); err != nil {
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				}
				return
			}
			defer rows.Close()

			for rows.Next() {
				var user Search_User
				if err := rows.Scan(&user.ID, &user.Username, &user.ProfilePicture, &user.Bio); err != nil {
					continue
				}
				result.Users = append(result.Users, user)
			}
		}

		// Add search results and parameters to template data
		data["Result"] = result
		data["Query"] = query
		data["Type"] = searchType
		data["Category"] = category
		data["Tags"] = tags
		data["PostedBy"] = postedBy
		data["DateFilter"] = dateFilter
		data["PostedDate"] = postedDate
		data["Page"] = page

		// Render the search results page
		tmpl := templates.Lookup("filter_search.html")
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}
}