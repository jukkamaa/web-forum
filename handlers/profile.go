package handlers

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProfileViewData struct {
	Username       string
	ProfilePicture string
	Bio            string
	Posts          []Post
	Categories     []string
	LikedPosts     []Post
	DislikedPosts  []Post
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

type FavoriteCategory struct {
	Name             string
	Color            string
	InteractionCount int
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

		// Get filter and tab parameters from URL
		activeFilter := c.Query("filter")
		activeTab := c.Query("tab")
		if activeTab == "" {
			activeTab = "overview"
		}

		// Get favorite categories based on user interactions
		favoriteCategories := getFavoriteCategories(db, user.ID)
		fmt.Printf("Profile page - Favorite categories count: %d\n", len(favoriteCategories))
		for i, cat := range favoriteCategories {
			fmt.Printf("Favorite Category %d: %s (color: %s, interactions: %d)\n", i, cat.Name, cat.Color, cat.InteractionCount)
		}

		userPostsQuery := `
			SELECT id, title
			FROM notes
			WHERE user_id = ?
			ORDER BY created_at DESC
`

		var userPosts []Post
		userRows, err := db.Query(userPostsQuery, user.ID)
		if err != nil {
			fmt.Println("ShowProfilePage: User posts query error:", err)
		} else {
			defer userRows.Close()
			for userRows.Next() {
				var post Post
				if err := userRows.Scan(&post.ID, &post.Title); err != nil {
					fmt.Println("ShowProfilePage: User posts scan error:", err)
					continue
				}
				userPosts = append(userPosts, post)
			}
		}

		// Get liked posts (filtered by category if specified)
		var likedPosts []Post
		var likedPostsQuery string
		var likedPostsArgs []interface{}

		if activeFilter != "" {
			likedPostsQuery = `
				SELECT n.id, n.title
				FROM notes n
				JOIN likes l ON n.id = l.post_id
				WHERE l.user_id = ? AND n.category = ?
			`
			likedPostsArgs = []interface{}{user.ID, activeFilter}
		} else {
			likedPostsQuery = `
				SELECT n.id, n.title
				FROM notes n
				JOIN likes l ON n.id = l.post_id
				WHERE l.user_id = ?
			`
			likedPostsArgs = []interface{}{user.ID}
		}

		rows, err := db.Query(likedPostsQuery, likedPostsArgs...)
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

		// Get disliked posts (filtered by category if specified)
		var dislikedPosts []Post
		var dislikedPostsQuery string
		var dislikedPostsArgs []interface{}

		if activeFilter != "" {
			dislikedPostsQuery = `
		SELECT n.id, n.title
		FROM notes n
		JOIN dislikes d ON n.id = d.post_id
		WHERE d.user_id = ? AND n.category = ?
	`
			dislikedPostsArgs = []interface{}{user.ID, activeFilter}
		} else {
			dislikedPostsQuery = `
		SELECT n.id, n.title
		FROM notes n
		JOIN dislikes d ON n.id = d.post_id
		WHERE d.user_id = ?
	`
			dislikedPostsArgs = []interface{}{user.ID}
		}

		rows, err = db.Query(dislikedPostsQuery, dislikedPostsArgs...)
		if err != nil {
			fmt.Println("ShowProfilePage: Disliked posts query error:", err)
		} else {
			defer rows.Close()
			for rows.Next() {
				var post Post
				if err := rows.Scan(&post.ID, &post.Title); err != nil {
					fmt.Println("ShowProfilePage: Disliked posts scan error:", err)
					continue
				}
				dislikedPosts = append(dislikedPosts, post)
			}
		}

		// Get comments (replies) (filtered by category if specified)
		var comments []Comment
		var commentsQuery string
		var commentsArgs []interface{}

		if activeFilter != "" {
			commentsQuery = `
				SELECT r.post_id, n.title, r.content
				FROM replies r
				JOIN notes n ON r.post_id = n.id
				WHERE r.user_id = ? AND n.category = ?
			`
			commentsArgs = []interface{}{user.ID, activeFilter}
		} else {
			commentsQuery = `
				SELECT r.post_id, n.title, r.content
				FROM replies r
				JOIN notes n ON r.post_id = n.id
				WHERE r.user_id = ?
			`
			commentsArgs = []interface{}{user.ID}
		}

		rows, err = db.Query(commentsQuery, commentsArgs...)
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
			"user":          &user, // For header.html
			"profile_user":  user,  // For profile.html
			"Categories":    favoriteCategories,
			"Posts":         userPosts,
			"LikedPosts":    likedPosts,
			"DislikedPosts": dislikedPosts,
			"Comments":      comments,
			"ActiveFilter":  activeFilter,
			"ActiveTab":     activeTab,
			"CurrentURL":    fmt.Sprintf("http://localhost:8080%s", c.Request.URL.Path),
		})
	}
}

// getFavoriteCategories calculates user's favorite categories based on interactions
func getFavoriteCategories(db *sql.DB, userID int) []FavoriteCategory {
	query := `
        SELECT c.name, c.color, 
               (
                   -- Count likes on posts in this category
                   SELECT COUNT(*) FROM likes l 
                   JOIN notes n ON l.post_id = n.id 
                   WHERE l.user_id = ? AND n.category = c.name
               ) + 
               (
                   -- Count dislikes on posts in this category
                   SELECT COUNT(*) FROM dislikes d 
                   JOIN notes n ON d.post_id = n.id 
                   WHERE d.user_id = ? AND n.category = c.name
               ) + 
               (
                   -- Count comments on posts in this category
                   SELECT COUNT(*) FROM replies r 
                   JOIN notes n ON r.post_id = n.id 
                   WHERE r.user_id = ? AND n.category = c.name
               ) as interaction_count
        FROM categories c
        WHERE (
            SELECT COUNT(*) FROM likes l 
            JOIN notes n ON l.post_id = n.id 
            WHERE l.user_id = ? AND n.category = c.name
        ) + 
        (
            SELECT COUNT(*) FROM dislikes d 
            JOIN notes n ON d.post_id = n.id 
            WHERE d.user_id = ? AND n.category = c.name
        ) + 
        (
            SELECT COUNT(*) FROM replies r 
            JOIN notes n ON r.post_id = n.id 
            WHERE r.user_id = ? AND n.category = c.name
        ) > 0
        ORDER BY interaction_count DESC, c.name
        LIMIT 10
    `

	rows, err := db.Query(query, userID, userID, userID, userID, userID, userID)
	if err != nil {
		fmt.Printf("Error fetching favorite categories: %v\n", err)
		return []FavoriteCategory{}
	}
	defer rows.Close()

	var favoriteCategories []FavoriteCategory
	for rows.Next() {
		var category FavoriteCategory
		if err := rows.Scan(&category.Name, &category.Color, &category.InteractionCount); err != nil {
			fmt.Printf("Error scanning favorite category: %v\n", err)
			continue
		}
		favoriteCategories = append(favoriteCategories, category)
	}

	return favoriteCategories
}
