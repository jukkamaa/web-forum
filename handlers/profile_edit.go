package handlers

/*
func EditProfile(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionToken, err := c.Cookie("session_token")
		if err != nil {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}

		// Get user ID from session
		var userID int
		err = db.QueryRow("SELECT user_id FROM sessions WHERE session_token = ?", sessionToken).Scan(&userID)
		if err != nil {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}

		// Get new username from form
		newUsername := c.PostForm("username")
		if newUsername == "" {
			c.String(http.StatusBadRequest, "Username cannot be empty")
			return
		}

		// Update user's username
		_, err = db.Exec("UPDATE users SET username = ? WHERE id = ?", newUsername, userID)
		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to update username")
			return
		}

		c.Redirect(http.StatusSeeOther, "/profile")
	}
}
*/
