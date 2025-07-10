package handlers

import (
    "database/sql"
    "fmt"
    "net/http"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
)

type Search_Post struct {
    ID             int            `json:"id"`
    Title          string         `json:"title"`
    Content        string         `json:"content"`
    CreatedAt      time.Time      `json:"created_at"`
    Username       sql.NullString `json:"username"`
    ProfilePicture sql.NullString `json:"profile_picture"`
}

type Search_User struct {
    ID             int            `json:"id"`
    Username       sql.NullString `json:"username"`
    ProfilePicture sql.NullString `json:"profile_picture"`
    Bio            sql.NullString `json:"bio"`
}

type SearchResult struct {
    Posts []Search_Post
    Users []User
}

func SearchPage(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Get logged-in user
        user := getUserFromSession(db, c)
        if user == nil {
            c.Redirect(http.StatusSeeOther, "/login")
            return
        }

        // Get categories
        categories := getCategories(db)

        // Initialize template data
        data := gin.H{
            "user":       user,
            "Categories": categories,
            "Query":      "",
            "Type":       "posts",
        }

        // Handle POST (search submission)
        if c.Request.Method == "POST" {
            query := c.PostForm("query")
            searchType := c.PostForm("type")
            category := c.PostForm("category")
            tags := c.PostForm("tags")
            postedBy := c.PostForm("posted_by")
            dateFilter := c.PostForm("date_filter")
            postedDate := c.PostForm("posted_date")

            // Log form parameters
            fmt.Printf("SearchPage: Query=%s, Type=%s, Category=%s, Tags=%s, PostedBy=%s, DateFilter=%s, PostedDate=%s\n",
                query, searchType, category, tags, postedBy, dateFilter, postedDate)

            var result SearchResult

            if searchType == "posts" {
                // Build SQL query for posts
                sqlQuery := `
                    SELECT n.id, n.title, n.content, n.created_at, u.username, u.profile_picture
                    FROM notes n
                    LEFT JOIN users u ON n.user_id = u.id
                    WHERE n.is_public = 0`
                args := []interface{}{}

                if query != "" {
                    sqlQuery += ` AND (n.title LIKE ? OR n.content LIKE ?)`
                    args = append(args, "%"+query+"%", "%"+query+"%")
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
                    if dateFilter == "before" {
                        sqlQuery += ` AND n.created_at < ?`
                    } else if dateFilter == "after" {
                        sqlQuery += ` AND n.created_at > ?`
                    }
                    args = append(args, postedDate)
                }

                fmt.Printf("SearchPage: SQL=%s, Args=%v\n", sqlQuery, args)

                rows, err := db.Query(sqlQuery, args...)
                if err != nil {
                    fmt.Println("SearchPage: Posts query error:", err)
                    data["Error"] = "Search failed"
                } else {
                    defer rows.Close()
                    for rows.Next() {
                        var post Search_Post
                        if err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.Username, &post.ProfilePicture); err != nil {
                            fmt.Println("SearchPage: Posts scan error:", err)
                            continue
                        }
                        result.Posts = append(result.Posts, post)
                    }
                    fmt.Printf("SearchPage: Found %d posts: %+v\n", len(result.Posts), result.Posts)
                }
            } else if searchType == "users" {
                sqlQuery := `SELECT id, username, profile_picture, bio FROM users WHERE username LIKE ?`
                rows, err := db.Query(sqlQuery, "%"+query+"%")
                if err != nil {
                    fmt.Println("SearchPage: Users query error:", err)
                    data["Error"] = "Search failed"
                } else {
                    defer rows.Close()
                    for rows.Next() {
                        var user User
                        if err := rows.Scan(&user.ID, &user.Username, &user.ProfilePicture, &user.Bio); err != nil {
                            fmt.Println("SearchPage: Users scan error:", err)
                            continue
                        }
                        result.Users = append(result.Users, user)
                    }
                    fmt.Printf("SearchPage: Found %d users: %+v\n", len(result.Users), result.Users)
                }
            }

            // Add search results to template data
            data["Result"] = result
            data["Query"] = query
            data["Type"] = searchType
            data["Category"] = category
            data["Tags"] = tags
            data["PostedBy"] = postedBy
            data["DateFilter"] = dateFilter
            data["PostedDate"] = postedDate

            // Log template data
            fmt.Printf("SearchPage: Template data = %+v\n", data)
        }

        // Render filter_search.html
        c.HTML(http.StatusOK, "filter_search.html", data)
    }
}