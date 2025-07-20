package handlers

import (
	"database/sql"
	"literary-lions/cookiejar"
	"net/http"
)

// ProfileViewData holds data for the profile page
type ProfileViewData struct {
	Username       string
	ProfilePicture string
	Bio            string
	Posts          []Post
	Categories     []FavoriteCategory
	LikedPosts     []Post
	DislikedPosts  []Post
	Comments       []Comment
	ActiveFilter   string
	ActiveTab      string
	CurrentURL     string
}

// Post represents a user's post
type Post struct {
	ID    int
	Title string
}

// Comment represents a user's comment (reply)
type Comment struct {
	PostID    int
	PostTitle string
	Content   string
}

// FavoriteCategory represents a category with user interaction data
type FavoriteCategory struct {
	Name             string
	Color            string
	InteractionCount int
}

// ShowProfilePage renders the profile page for the logged-in user
func ShowProfilePage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		// Get authenticated user from context
		user, ok := cookiejar.GetUserFromContext(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Convert cookiejar.User to handlers.User for template compatibility
		handlersUser := User{
			ID:             user.ID,
			Username:       sql.NullString{String: user.Username, Valid: user.Username != ""},
			ProfilePicture: sql.NullString{String: user.ProfilePicture, Valid: user.ProfilePicture != ""},
			Bio:            sql.NullString{String: "", Valid: false},
		}

		// Fetch bio from database since it’s not in cookiejar.User
		err := db.QueryRow("SELECT bio FROM users WHERE id = ?", user.ID).Scan(&handlersUser.Bio)
		if err != nil && err != sql.ErrNoRows {
			renderError(w, "Failed to load user data")
			return
		}

		// Get filter and tab parameters from URL
		query := r.URL.Query()
		activeFilter := query.Get("filter")
		activeTab := query.Get("tab")
		if activeTab == "" {
			activeTab = "overview"
		}

		// Get favorite categories based on user interactions
		favoriteCategories := getFavoriteCategories(db, user.ID)

		// Get user posts
		var userPosts []Post
		userPostsQuery := `
			SELECT id, title
			FROM notes
			WHERE user_id = ?
			ORDER BY created_at DESC
		`
		userRows, err := db.Query(userPostsQuery, user.ID)
		if err != nil {
			renderError(w, "Failed to retrieve user posts")
			return
		}
		defer userRows.Close()
		for userRows.Next() {
			var post Post
			if err := userRows.Scan(&post.ID, &post.Title); err != nil {
				continue
			}
			userPosts = append(userPosts, post)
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
			renderError(w, "Failed to retrieve liked posts")
			return
		}
		defer rows.Close()
		for rows.Next() {
			var post Post
			if err := rows.Scan(&post.ID, &post.Title); err != nil {
				continue
			}
			likedPosts = append(likedPosts, post)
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
			renderError(w, "Failed to retrieve disliked posts")
			return
		}
		defer rows.Close()
		for rows.Next() {
			var post Post
			if err := rows.Scan(&post.ID, &post.Title); err != nil {
				continue
			}
			dislikedPosts = append(dislikedPosts, post)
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
			renderError(w, "Failed to retrieve comments")
			return
		}
		defer rows.Close()
		for rows.Next() {
			var comment Comment
			if err := rows.Scan(&comment.PostID, &comment.PostTitle, &comment.Content); err != nil {
				continue
			}
			comments = append(comments, comment)
		}

		// Render profile page
		tmpl := templates.Lookup("profile.html")
		data := map[string]interface{}{
			"user":          &handlersUser,
			"profile_user":  handlersUser,
			"Categories":    favoriteCategories,
			"Posts":         userPosts,
			"LikedPosts":    likedPosts,
			"DislikedPosts": dislikedPosts,
			"Comments":      comments,
			"ActiveFilter":  activeFilter,
			"ActiveTab":     activeTab,
			"CurrentURL":    r.URL.String(),
		}
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

// getFavoriteCategories calculates user's favorite categories based on interactions
func getFavoriteCategories(db *sql.DB, userID int) []FavoriteCategory {
	query := `
        SELECT c.name, c.color, 
               (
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
		return []FavoriteCategory{}
	}
	defer rows.Close()

	var favoriteCategories []FavoriteCategory
	for rows.Next() {
		var category FavoriteCategory
		if err := rows.Scan(&category.Name, &category.Color, &category.InteractionCount); err != nil {
			continue
		}
		favoriteCategories = append(favoriteCategories, category)
	}

	return favoriteCategories
}