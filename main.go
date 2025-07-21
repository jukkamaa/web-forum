package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"

	"literary-lions/cookiejar"
	"literary-lions/handlers"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB
var templates *template.Template

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./notes.db")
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
	defer db.Close()

	// Initialize templates with custom functions
	tmplFuncMap := template.FuncMap{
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
	}
	var err error
	templates, err = template.New("").Funcs(tmplFuncMap).ParseGlob("Frontend/html/*.html")
	if err != nil {
		log.Fatal("Failed to load templates:", err)
	}
	if templates == nil {
		log.Fatal("Templates is nil after ParseGlob")
	}
	// Log available templates for debugging
	availableTemplates := templates.Templates()
	if len(availableTemplates) == 0 {
		log.Fatal("No templates loaded from Frontend/html/*.html")
	}
	for _, tmpl := range availableTemplates {
		log.Printf("Loaded template: %s", tmpl.Name())
	}

	// Initialize handlers with templates
	handlers.InitTemplates(templates)

	// Create HTTP multiplexer
	mux := http.NewServeMux()

	// Serve static files
	mux.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("./Frontend/css"))))
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("./Frontend/assets"))))

	// Apply CookieJar middleware to all routes
	handler := cookiejar.CookieJar(db)(mux)

	// Define routes
	mux.HandleFunc("/", handlers.ListNotes(db))
	// User profile routes
	mux.HandleFunc("/register", handlers.ShowRegisterUserPage)
	mux.HandleFunc("/login", handlers.ShowLoginPage(db))
	mux.HandleFunc("/logout", handlers.LogoutUser(db))
	mux.HandleFunc("/profile", handlers.ShowProfilePage(db))
	mux.HandleFunc("/profile/edit", handlers.ShowEditProfilePage(db))
	mux.HandleFunc("/notifications", handlers.ShowNotificationsPage(db))
	mux.HandleFunc("/notification/{id}/read", handlers.MarkNotificationRead(db))

	// Content creation routes
	mux.HandleFunc("/create", handlers.ShowCreateNotePage(db))
	mux.HandleFunc("/filter_search", handlers.SearchPage(db)) // Updated to SearchPage
	mux.HandleFunc("/search", handlers.SearchPage(db))
	mux.HandleFunc("/post/{id}", handlers.ShowPostPage(db))
	mux.HandleFunc("/categories/", func(w http.ResponseWriter, r *http.Request) {
		categoryName := strings.TrimPrefix(r.URL.Path, "/categories/")
		http.Redirect(w, r, "/?category="+categoryName, http.StatusFound)
	})
	mux.HandleFunc("/share/", handlers.PreviewSharedNote(db))

	// POST routes (handling form submissions)
	mux.HandleFunc("/register/post", handlers.RegisterUser(db))
	mux.HandleFunc("/login/post", handlers.LoginUser(db))
	mux.HandleFunc("/profile/edit/post", handlers.EditProfile(db))
	mux.HandleFunc("/create/post", handlers.CreateNote(db))
	mux.HandleFunc("/notes/", handlers.DeleteNote(db))
	mux.HandleFunc("/post/{id}/like", handlers.ToggleLike(db))
	mux.HandleFunc("/post/{id}/dislike", handlers.ToggleDislike(db))
	mux.HandleFunc("/post/{id}/reply", handlers.CreateReply(db))
	mux.HandleFunc("/reply/{id}/like", handlers.ToggleReplyLike(db))
	mux.HandleFunc("/reply/{id}/dislike", handlers.ToggleReplyDislike(db))

	// Use environment variable for port
	port := os.Getenv("PORT")
	if port == "" {
		port = ":8080"
	}
	log.Printf("Server is running on http://localhost%s", port)
	if err := http.ListenAndServe(port, handler); err != nil {
		log.Fatalf("Error starting server: %s", err)
	}
}
