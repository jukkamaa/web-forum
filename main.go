package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"strings"

	"literary-lions/cookiejar"
	"literary-lions/handlers"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./notes.db") // use only notes.db
	if err != nil {
		log.Fatal(err)
	}

	// Enable foreign key support
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	if err != nil {
		log.Fatal("Failed to enable foreign key support:", err)
	}

	// Create notes table
	createTableQuery := `CREATE TABLE IF NOT EXISTS notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT '',
		is_public INTEGER NOT NULL DEFAULT 0,
		user_id INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(createTableQuery)
	if err != nil {
		log.Fatal(err)
	}

	// Add category column to existing notes table if it doesn't exist
	_, err = db.Exec("ALTER TABLE notes ADD COLUMN category TEXT DEFAULT ''")
	if err != nil {
		// Column might already exist, that's okay
	}

	// Add user_id column to existing notes table if it doesn't exist
	_, err = db.Exec("ALTER TABLE notes ADD COLUMN user_id INTEGER")
	if err != nil {
		// Column might already exist, that's okay
	}

	// Create users table in the same DB
	usersTableQuery := `CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		profile_picture TEXT DEFAULT '/assets/profiles/default_icon.png',
		bio TEXT
	);`

	_, err = db.Exec(usersTableQuery)
	if err != nil {
		log.Fatal(err)
	}

	// Create sessions table with on delete cascade
	// this is done so that when a user is deleted their sessions are also deleted so there is no orphaned sessions
	sessionsTableQuery := `CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		session_token TEXT NOT NULL UNIQUE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE 
	);`

	_, err = db.Exec(sessionsTableQuery)
	if err != nil {
		log.Fatal(err)
	}

	// Create tags table
	createTagsTable := `
        CREATE TABLE IF NOT EXISTS tags (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT NOT NULL UNIQUE,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP
        );`

	_, err = db.Exec(createTagsTable)
	if err != nil {
		log.Fatal(err)
	}

	// Create note_tags table
	createNoteTagsTable := `
        CREATE TABLE IF NOT EXISTS note_tags (
            note_id INTEGER NOT NULL,
            tag_id INTEGER NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            PRIMARY KEY (note_id, tag_id),
            FOREIGN KEY (note_id) REFERENCES notes(id) ON DELETE CASCADE,
            FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
        );`

	_, err = db.Exec(createNoteTagsTable)
	if err != nil {
		log.Fatal(err)
	}

	// Create categories table
	createCategoriesTable := `
        CREATE TABLE IF NOT EXISTS categories (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT NOT NULL UNIQUE,
            color TEXT NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP
        );`

	_, err = db.Exec(createCategoriesTable)
	if err != nil {
		log.Fatal(err)
	}

	// Insert default categories with colors
	categoriesData := []struct {
		name  string
		color string
	}{
		{"Classic", "#8B4513"},
		{"True Crime", "#DC143C"},
		{"Fantasy", "#9370DB"},
		{"Mystery", "#2F4F4F"},
		{"Romance", "#FF69B4"},
		{"Sci-Fi", "#00CED1"},
		{"Horror", "#8B0000"},
		{"Biography", "#DAA520"},
		{"History", "#B8860B"},
		{"Self-Help", "#32CD32"},
	}

	for _, category := range categoriesData {
		_, err = db.Exec("INSERT OR IGNORE INTO categories (name, color) VALUES (?, ?)", category.name, category.color)
		if err != nil {
			log.Printf("Warning: Could not insert category %s: %v", category.name, err)
		}
	}

	// Create likes table
	createLikesTable := `
        CREATE TABLE IF NOT EXISTS likes (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            post_id INTEGER NOT NULL,
            user_id INTEGER NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            UNIQUE(post_id, user_id),
            FOREIGN KEY (post_id) REFERENCES notes(id) ON DELETE CASCADE,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
        );`

	_, err = db.Exec(createLikesTable)
	if err != nil {
		log.Fatal(err)
	}

	// Create replies table
	createRepliesTable := `
        CREATE TABLE IF NOT EXISTS replies (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            post_id INTEGER NOT NULL,
            user_id INTEGER NOT NULL,
            content TEXT NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY (post_id) REFERENCES notes(id) ON DELETE CASCADE,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
        );`

	_, err = db.Exec(createRepliesTable)
	if err != nil {
		log.Fatal(err)
	}

	// Create reply_likes table
	createReplyLikesTable := `
        CREATE TABLE IF NOT EXISTS reply_likes (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            reply_id INTEGER NOT NULL,
            user_id INTEGER NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            UNIQUE(reply_id, user_id),
            FOREIGN KEY (reply_id) REFERENCES replies(id) ON DELETE CASCADE,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
        );`

	_, err = db.Exec(createReplyLikesTable)
	if err != nil {
		log.Fatal(err)
	}

	// Create notifications table
	createNotificationsTable := `
        CREATE TABLE IF NOT EXISTS notifications (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            user_id INTEGER NOT NULL,
            type TEXT NOT NULL,
            message TEXT NOT NULL,
            post_id INTEGER NOT NULL,
            reply_id INTEGER,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            is_read BOOLEAN DEFAULT FALSE,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
            FOREIGN KEY (post_id) REFERENCES notes(id) ON DELETE CASCADE,
            FOREIGN KEY (reply_id) REFERENCES replies(id) ON DELETE CASCADE
        );`

	_, err = db.Exec(createNotificationsTable)
	if err != nil {
		log.Fatal(err)
	}

	// Create dislikes table
	createDislikesTable := `
        CREATE TABLE IF NOT EXISTS dislikes (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            post_id INTEGER NOT NULL,
            user_id INTEGER NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            UNIQUE(post_id, user_id),
            FOREIGN KEY (post_id) REFERENCES notes(id) ON DELETE CASCADE,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
        );`

	_, err = db.Exec(createDislikesTable)
	if err != nil {
		log.Fatal(err)
	}

	// Create reply_dislikes table
	createReplyDislikesTable := `
        CREATE TABLE IF NOT EXISTS reply_dislikes (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            reply_id INTEGER NOT NULL,
            user_id INTEGER NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            UNIQUE(reply_id, user_id),
            FOREIGN KEY (reply_id) REFERENCES replies(id) ON DELETE CASCADE,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
        );`

	_, err = db.Exec(createReplyDislikesTable)
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	initDB()
	router := gin.Default()

	router.Static("/css", "./Frontend/css")
	router.Static("/assets", "./Frontend/assets")

	// Add custom template functions
	router.SetFuncMap(template.FuncMap{
		"substr": func(s string, start, length int) string {
			if start < 0 || start >= len(s) {
				return ""
			}
			end := start + length
			if end > len(s) {
				end = len(s)
			}
			return s[start:end]
		},
		"upper": strings.ToUpper,
		"add": func(a, b int) int {
			return a + b
		},
	})

	router.LoadHTMLGlob("Frontend/html/*")
	router.Use(cookiejar.CookieJar(db))

	router.GET("/", handlers.ListNotes(db))

	// user profile routes
	router.GET("/register", handlers.ShowRegisterUserPage)
	router.POST("/register", handlers.RegisterUser(db))
	router.GET("/login", handlers.ShowLoginPage)
	router.POST("/login", handlers.LoginUser(db))
	router.GET("/logout", handlers.LogoutUser(db))
	router.GET("/profile", handlers.ShowProfilePage(db))
	router.GET("/profile/edit", handlers.ShowEditProfilePage(db))
	router.POST("/profile/edit", handlers.EditProfile(db))

	//content creation routes
	router.GET("/create", handlers.ShowCreateNotePage(db))
	router.POST("/create", handlers.CreateNote(db))
	router.GET("/filter_search", handlers.ShowFilterSearchPage(db))
	router.GET("/search", handlers.SearchPage(db))
	router.POST("/search", handlers.SearchPage(db))
	router.GET("/post/:id", handlers.ShowPostPage(db))
	router.GET("/categories/:name", func(c *gin.Context) {
		categoryName := c.Param("name")
		c.Redirect(http.StatusFound, "/?category="+categoryName)
	})
	router.POST("/notes/:id/delete", handlers.DeleteNote(db))
	router.GET("/share/:id", handlers.PreviewSharedNote(db))

	// likes, dislikes and replies routes
	router.POST("/post/:id/like", handlers.ToggleLike(db))
	router.POST("/post/:id/dislike", handlers.ToggleDislike(db))
	router.POST("/post/:id/reply", handlers.CreateReply(db))
	router.POST("/reply/:id/like", handlers.ToggleReplyLike(db))
	router.POST("/reply/:id/dislike", handlers.ToggleReplyDislike(db))

	port := ":8080"
	log.Printf("Server is running on http://localhost%s", port)

	if err := router.Run(port); err != nil {
		log.Fatalf("Error starting server: %s", err)
	}
}

/**unc ListNotes(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// ... your existing code ...

		// Get user from session (you'll need to implement this)
		user := getUserFromSession(c) // This function needs to be created

		c.HTML(http.StatusOK, "home.html", gin.H{
			"Notes": notes,
			"user":  user, // Pass user to template
		})
	}
}
**/
