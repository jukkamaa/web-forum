package handlers

import (
	"database/sql"
	"net/http"
	"fmt"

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
        // Get session token
        sessionToken, err := c.Cookie("session_token")
        if err != nil {
            fmt.Println("ShowProfilePage: No session cookie:", err)
            c.Redirect(http.StatusSeeOther, "/login")
            return
        }

        // Get logged-in user
        var user User
        query := `
            SELECT users.id, users.username, users.profile_picture, users.bio
            FROM users
            JOIN sessions ON users.id = sessions.user_id
            WHERE sessions.session_token = ?
        `
        err = db.QueryRow(query, sessionToken).Scan(&user.ID, &user.Username, &user.ProfilePicture, &user.Bio)
        if err != nil {
            fmt.Println("ShowProfilePage: User query error:", err)
            c.Redirect(http.StatusSeeOther, "/login")
            return
        }

        // Get categories
        categories := getCategories(db)

        // Get liked posts
        var likedPosts []Post
        rows, err := db.Query(`
            SELECT n.id, n.title
            FROM notes n
            JOIN likes l ON n.id = l.post_id
            WHERE l.user_id = ?
        `, user.ID)
        if err != nil {
            fmt.Println("ShowProfilePage: Liked posts query error:", err)
        } else {
            defer rows.Close()
            for rows.Next() {
                var post Post
                if err := rows.Scan(&post.ID, &post.Title); err != nil {
                    fmt.Println("ShowProfilePage: Liked posts scan error:", err)
                    continue
                }
                likedPosts = append(likedPosts, post)
            }
        }

        // Get comments (replies)
        var comments []Comment
        rows, err = db.Query(`
            SELECT r.post_id, n.title, r.content
            FROM replies r
            JOIN notes n ON r.post_id = n.id
            WHERE r.user_id = ?
        `, user.ID)
        if err != nil {
            fmt.Println("ShowProfilePage: Comments query error:", err)
        } else {
            defer rows.Close()
            for rows.Next() {
                var comment Comment
                if err := rows.Scan(&comment.PostID, &comment.PostTitle, &comment.Content); err != nil {
                    fmt.Println("ShowProfilePage: Comments scan error:", err)
                    continue
                }
                comments = append(comments, comment)
            }
        }

        // Log results for debugging
        //fmt.Printf("ShowProfilePage: LikedPosts = %v, Comments = %v\n", len(likedPosts), len(comments))

        // Render profile page
        c.HTML(http.StatusOK, "profile.html", gin.H{
            "user":         &user, // For header.html
            "profile_user": user,  // For profile.html
            "Categories":   categories,
            "LikedPosts":   likedPosts,
            "Comments":     comments,
        })
    }
}
