package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Login struct {
	HashingPassword string
	SessionToken    string
	CSRFToken       string
}

// Define a struct to hold data for the login page
type LoginPageData struct {
	IsLoggedIn bool
	Username   string
}

func ShowLoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}
