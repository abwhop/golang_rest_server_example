package middleware

import (
	"encoding/base64"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

type RestErrorData struct {
	Code        int    `json:"code"`
	Message     string `json:"message"`
	Description string `json:"description"`
}

type AuthController struct {
	userName string
	password string
}

func NewAuthController(userName, password string) *AuthController {
	return &AuthController{
		userName: userName,
		password: password,
	}
}

func (a *AuthController) BasicAuth(c *gin.Context) {
	authHeader := c.Request.Header.Get("Authorization")
	if authHeader == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "No Authorization header",
		})
		return
	}

	tokenHeader := strings.Replace(authHeader, "Basic ", "", -1)

	decoded, err := base64.StdEncoding.DecodeString(tokenHeader)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Invalid Authorization header format",
		})
		return
	}

	credentials := strings.SplitN(string(decoded), ":", 2)
	if len(credentials) != 2 || !a.validateCredentials(credentials[0], credentials[1]) { // Assuming you have a validateCredentials function
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Invalid credentials",
		})
		return
	}

	c.Set("user", credentials[0])
	c.Next()
}

// validateCredentials is a placeholder for actual credential validation logic
func (a *AuthController) validateCredentials(username, password string) bool {
	return username == a.userName && password == a.password
}
