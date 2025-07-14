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
		is_public INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createTableQuery)
	if err != nil {
		log.Fatal(err)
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

	// likes/dislikes and replies routes
	router.POST("/post/:id/like", handlers.ToggleLike(db))
	router.POST("/post/:id/dislike", handlers.ToggleDisLike(db))
	router.POST("/post/:id/reply", handlers.CreateReply(db))
	router.POST("/reply/:id/like", handlers.ToggleReplyLike(db))
	router.POST("/reply/:id/dislike", handlers.ToggleReplyDisLike(db))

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
