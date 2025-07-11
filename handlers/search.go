package handlers

import (
    "database/sql" // For database operations
    "fmt"          // For debug logging
    "net/http"     // For HTTP status codes
    "strconv"      // For converting page parameter to integer
    "strings"      // For string manipulation (trim, lowercase, etc.)
    "time"         // For handling date parsing and filtering

    "github.com/gin-gonic/gin" // Gin web framework
)

// Debug toggle
const debug = false // Controls debug logging: true to enable logs for troubleshooting, false to disable

// debugLog prints debug messages to console if debug is true
func debugLog(format string, args ...interface{}) {
    if debug {
        fmt.Printf("[DEBUG] "+format+"\n", args...)
    }
}

// Search_Post defines the structure for post search results
type Search_Post struct {
    ID             int            `json:"id"`             // Post ID from notes table
    Title          string         `json:"title"`          // Post title
    Content        string         `json:"content"`        // Post content
    CreatedAt      time.Time      `json:"created_at"`     // Post creation timestamp
    Username       sql.NullString `json:"username"`       // Author username (nullable)
    ProfilePicture sql.NullString `json:"profile_picture"` // Author profile picture (nullable)
}

// Search_User defines the structure for user search results
type Search_User struct {
    ID             int            `json:"id"`             // User ID from users table
    Username       sql.NullString `json:"username"`       // User username (nullable)
    ProfilePicture sql.NullString `json:"profile_picture"` // User profile picture (nullable)
    Bio            sql.NullString `json:"bio"`            // User bio (nullable)
}

// SearchResult holds search results for posts and users
type SearchResult struct {
    Posts []Search_Post // List of matching posts
    Users []Search_User // List of matching users
}

// SearchPage handles both basic and advanced search requests for posts and users
func SearchPage(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Attempt to fetch logged-in user (optional, no redirect if nil)
        user := getUserFromSession(db, c)
        debugLog("Logged-in user: %+v", user) // Log user details (nil if not logged in)

        // Fetch categories for the advanced filter dropdown in filter_search.html and sidebar.html
        categories := getCategories(db)
        debugLog("Categories: %+v", categories) // Log categories for debugging

        // Initialize template data for filter_search.html, header.html, and sidebar.html
        data := gin.H{
            "user":             user,       // Logged-in user (nil if not logged in) for header.html
            "Categories":       categories, // Categories for dropdowns in filter_search.html and sidebar.html
            "Query":            "",         // Search query (empty default)
            "Type":             "posts",    // Default search type (posts or users)
            "NotificationCount": 0,          // Default notification count for header.html
            "Notifications":    nil,         // Default notifications list for header.html
        }

        // Handle GET or POST parameters
        query := c.Query("query") // Get query from URL (GET)
        if query == "" {
            query = c.PostForm("query") // Fallback to form data (POST)
        }
        query = strings.TrimSpace(query) // Remove leading/trailing whitespace
        debugLog("Query: %s, Method: %s", query, c.Request.Method) // Log query and method

        // Get search type (posts or users)
        searchType := c.Query("type")
        if searchType == "" {
            searchType = c.PostForm("type") // Fallback to POST
            if searchType == "" {
                searchType = "posts" // Default to posts if not specified
            }
        }

        // Get advanced filter parameters (category, tags, posted_by, date_filter, posted_date)
        category := c.Query("category")
        if category == "" {
            category = c.PostForm("category")
        }
        tags := c.Query("tags")
        if tags == "" {
            tags = c.PostForm("tags")
        }
        postedBy := c.Query("posted_by")
        if postedBy == "" {
            postedBy = c.PostForm("posted_by")
        }
        dateFilter := c.Query("date_filter")
        if dateFilter == "" {
            dateFilter = c.PostForm("date_filter")
        }
        postedDate := c.Query("posted_date")
        if postedDate == "" {
            postedDate = c.PostForm("posted_date")
        }
        debugLog("Parameters: type=%s, category=%s, tags=%s, postedBy=%s, dateFilter=%s, postedDate=%s",
            searchType, category, tags, postedBy, dateFilter, postedDate) // Log all parameters

        // Handle pagination
        pageStr := c.Query("page") // Get page number from URL
        page := 1                  // Default to page 1
        if pageStr != "" {
            if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
                page = p // Set page if valid
            } else {
                debugLog("Invalid page parameter: %s, defaulting to page 1", pageStr)
            }
        }
        limit := 5                 // Number of results per page
        offset := (page - 1) * limit // Calculate offset for SQL query
        debugLog("Pagination: page=%d, limit=%d, offset=%d", page, limit, offset)

        var result SearchResult // Initialize result struct for posts or users

        // Check if any search criteria are provided (query or advanced filters)
        hasCriteria := query != "" || category != "" || tags != "" || postedBy != "" || (postedDate != "" && dateFilter != "")
        debugLog("Has search criteria: %v", hasCriteria)

        // Require at least one criterion to proceed
        if !hasCriteria && (c.Request.Method == "GET" || c.Request.Method == "POST") {
            data["Error"] = "Please provide at least one search criterion"
            debugLog("No search criteria provided, rendering filter_search.html with error")
            c.HTML(http.StatusOK, "filter_search.html", data) // Render with error message
            return
        }

        if searchType == "posts" {
            // Build SQL query for posts (set is_public = 0 for dev, change to 1 for public posts)
            // Note: is_public = 0 is used for development to search non-public posts
            sqlQuery := `
                SELECT n.id, n.title, n.content, n.created_at, u.username, u.profile_picture
                FROM notes n
                LEFT JOIN users u ON n.user_id = u.id
                WHERE n.is_public = 0`
            args := []interface{}{} // Store query parameters

            // Add query condition if provided (case-insensitive search)
            if query != "" {
                sqlQuery += ` AND (LOWER(n.title) LIKE ? OR LOWER(n.content) LIKE ?)`
                args = append(args, "%"+strings.ToLower(query)+"%", "%"+strings.ToLower(query)+"%")
            }

            // Add category filter if provided
            if category != "" {
                sqlQuery += ` AND n.category = ?`
                args = append(args, category)
            }

            // Add tags filter if provided
            if tags != "" {
                tagList := strings.Split(tags, ",") // Split comma-separated tags
                for i, tag := range tagList {
                    tagList[i] = strings.TrimSpace(strings.ToLower(tag)) // Normalize tags
                }
                // Subquery to match posts with specified tags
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

            // Add posted_by filter if provided
            if postedBy != "" {
                sqlQuery += ` AND n.user_id IN (SELECT id FROM users WHERE username = ?)`
                args = append(args, postedBy)
            }

            // Add date filter if both posted_date and date_filter are provided
            if postedDate != "" && dateFilter != "" {
                _, err := time.Parse("2006-01-02", postedDate) // Validate date format
                if err != nil {
                    debugLog("Invalid posted_date format: %s, error: %v", postedDate, err)
                    data["Error"] = "Invalid date format"
                    c.HTML(http.StatusOK, "filter_search.html", data)
                    return
                }
                if dateFilter == "before" {
                    sqlQuery += ` AND n.created_at < ?`
                } else if dateFilter == "after" {
                    sqlQuery += ` AND n.created_at > ?`
                }
                args = append(args, postedDate)
            }

            // Add pagination to query
            sqlQuery += ` LIMIT ? OFFSET ?`
            args = append(args, limit, offset)

            debugLog("Posts SQL Query: %s, Args: %v", sqlQuery, args) // Log query and args

            // Execute query
            rows, err := db.Query(sqlQuery, args...)
            if err != nil {
                debugLog("Posts query error: %v", err)
                data["Error"] = "An error occurred while searching. Please try again."
                c.HTML(http.StatusOK, "filter_search.html", data)
                return
            }
            defer rows.Close() // Ensure rows are closed after use

            // Scan query results into Search_Post structs
            for rows.Next() {
                var post Search_Post
                if err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.Username, &post.ProfilePicture); err != nil {
                    debugLog("Posts scan error: %v", err)
                    continue // Skip invalid rows
                }
                result.Posts = append(result.Posts, post)
            }
            debugLog("Found %d posts", len(result.Posts)) // Log number of posts found
        } else if searchType == "users" {
            // Build SQL query for users
            sqlQuery := `SELECT id, username, profile_picture, bio FROM users WHERE 1=1`
            args := []interface{}{}

            // Add query condition for username if provided (case-insensitive)
            if query != "" {
                sqlQuery += ` AND LOWER(username) LIKE ?`
                args = append(args, "%"+strings.ToLower(query)+"%")
            }

            // Add pagination
            sqlQuery += ` LIMIT ? OFFSET ?`
            args = append(args, limit, offset)
            debugLog("Users SQL Query: %s, Args: %v", sqlQuery, args)

            // Execute query
            rows, err := db.Query(sqlQuery, args...)
            if err != nil {
                debugLog("Users query error: %v", err)
                data["Error"] = "An error occurred while searching. Please try again."
                c.HTML(http.StatusOK, "filter_search.html", data)
                return
            }
            defer rows.Close()

            // Scan query results into Search_User structs
            for rows.Next() {
                var user Search_User
                if err := rows.Scan(&user.ID, &user.Username, &user.ProfilePicture, &user.Bio); err != nil {
                    debugLog("Users scan error: %v", err)
                    continue // Skip invalid rows
                }
                result.Users = append(result.Users, user)
            }
            debugLog("Found %d users", len(result.Users)) // Log number of users found
        }

        // Add search results and parameters to template data for filter_search.html
        data["Result"] = result
        data["Query"] = query
        data["Type"] = searchType
        data["Category"] = category
        data["Tags"] = tags
        data["PostedBy"] = postedBy
        data["DateFilter"] = dateFilter
        data["PostedDate"] = postedDate
        data["Page"] = page
        debugLog("Template data: %+v", data) // Log template data

        // Render the search results page
        debugLog("Rendering filter_search.html")
        c.HTML(http.StatusOK, "filter_search.html", data)
    }
}